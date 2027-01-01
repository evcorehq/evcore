package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/token"
)

const usage = `usage:
  csms                          serve the engine and the browsers
  csms token set [flags] ID     add a token, or replace it
      -group ID                 tokens of a group can stop each other's charge
      -holder NAME              who has the token
      -expires DATE             the first day (UTC) without it: 2027-01-31
      -blocked                  the token may not charge
  csms token remove ID          remove a token
  csms token list               print every token
  csms session list             print the last 50 charging sessions
  csms user add [flags] NAME    add a user, and print the first password
      -role ROLE                admin, operator, viewer or one of your own;
                                repeat it for more than one
  csms user password NAME       give a user a new password, and end a lock
  csms user list                print every user
  csms authority create FOLDER HOST
                                make a certificate authority for the stations,
                                and certificates for the gateway at HOST`

// commandWords is the number of words in the name of a command.
const commandWords = 2

var errUsage = errors.New(usage)

// command is a command on the database.
type command func(context.Context, *sql.DB, io.Writer) error

// parse returns the command in args, or nil for no command.
func parse(args []string) (command, error) {
	name := strings.Join(args[:min(len(args), commandWords)], " ")

	switch name {
	case "":
		return nil, nil //nolint:nilnil // no command means serve
	case "token set":
		return parseSet(args[commandWords:])
	case "token remove":
		return parseRemove(args[commandWords:])
	case "token list":
		return withoutArguments(listTokens, args[commandWords:])
	case "session list":
		return withoutArguments(listSessions, args[commandWords:])
	case "user add":
		return parseUserAdd(args[commandWords:])
	case "user password":
		return parseUserPassword(args[commandWords:])
	case "user list":
		return withoutArguments(listUsers, args[commandWords:])
	default:
		return nil, errUsage
	}
}

// withoutArguments returns run, which takes no arguments.
func withoutArguments(run command, args []string) (command, error) {
	const none = 0

	if len(args) > none {
		return nil, errUsage
	}

	return run, nil
}

// parseSet returns the command "token set".
func parseSet(args []string) (command, error) {
	tok := new(token.Token)

	flags := flag.NewFlagSet("token set", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&tok.Holder, "holder", "", "")
	flags.BoolVar(&tok.Blocked, "blocked", false, "")
	flags.Func("group", "", func(text string) error {
		group, err := token.NewID(text)
		tok.GroupID = group

		return err //nolint:wrapcheck // the flag package names the flag
	})
	flags.Func("expires", "", func(text string) error {
		day, err := time.Parse(time.DateOnly, text)
		tok.ExpiresAt = day

		return err //nolint:wrapcheck // the flag package names the flag
	})

	err := flags.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("%w\n%w", err, errUsage)
	}

	tok.ID, err = onlyID(flags.Args())
	if err != nil {
		return nil, err
	}

	return func(ctx context.Context, conn *sql.DB, _ io.Writer) error {
		return postgres.NewTokens(conn).Set(ctx, *tok)
	}, nil
}

// parseRemove returns the command "token remove".
func parseRemove(args []string) (command, error) {
	tokenID, err := onlyID(args)
	if err != nil {
		return nil, err
	}

	return func(ctx context.Context, conn *sql.DB, _ io.Writer) error {
		return postgres.NewTokens(conn).Remove(ctx, tokenID)
	}, nil
}

// onlyID returns the one argument of a command as an ID.
func onlyID(args []string) (token.ID, error) {
	const (
		first  = 0
		wanted = 1
	)

	if len(args) != wanted {
		return "", errUsage
	}

	return token.NewID(args[first]) //nolint:wrapcheck // it says enough
}

// listTokens writes the tokens as a table.
func listTokens(ctx context.Context, conn *sql.DB, out io.Writer) error {
	tokens, err := postgres.NewTokens(conn).List(ctx, "", math.MaxInt32)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	rows := make([][]string, len(tokens))

	for index, tok := range tokens {
		expires := "never"
		if !tok.ExpiresAt.IsZero() {
			expires = tok.ExpiresAt.UTC().Format(time.DateOnly)
		}

		rows[index] = []string{
			string(tok.ID), string(tok.Status(time.Now())), expires,
			string(tok.GroupID), tok.Holder,
		}
	}

	return writeTable(out, "ID STATUS EXPIRES GROUP HOLDER", rows)
}

// writeTable writes the words of heading, and the rows below them.
func writeTable(out io.Writer, heading string, rows [][]string) error {
	const (
		minWidth, tabWidth = 0, 0
		gap                = 2
		noFlags            = 0
	)

	table := tabwriter.NewWriter(out, minWidth, tabWidth, gap, ' ', noFlags)

	for _, row := range append([][]string{strings.Fields(heading)}, rows...) {
		_, _ = fmt.Fprintln(table, strings.Join(row, "\t"))
	}

	return table.Flush() //nolint:wrapcheck // the error of out
}
