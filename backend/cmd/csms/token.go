package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/token"
)

const usage = `usage:
  csms                          serve the Decider of the engine
  csms token set [flags] ID     add a token, or replace it
      -group ID                 tokens of a group can stop each other's charge
      -holder NAME              who has the token
      -expires DATE             the first day (UTC) without it: 2027-01-31
      -blocked                  the token may not charge
  csms token remove ID          remove a token
  csms token list               print every token`

// commandWords is the number of words in the name of a command.
const commandWords = 2

var errUsage = errors.New(usage)

// tokenCommand is a command on the token table.
type tokenCommand func(context.Context, *postgres.Tokens, io.Writer) error

// parse returns the command in args, or nil for no command.
func parse(args []string) (tokenCommand, error) {
	name := strings.Join(args[:min(len(args), commandWords)], " ")

	switch name {
	case "":
		return nil, nil //nolint:nilnil // no command means serve
	case "token set":
		return parseSet(args[commandWords:])
	case "token remove":
		return parseRemove(args[commandWords:])
	case "token list":
		if len(args) > commandWords {
			return nil, errUsage
		}

		return list, nil
	default:
		return nil, errUsage
	}
}

// parseSet returns the command "token set".
func parseSet(args []string) (tokenCommand, error) {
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

	return func(
		ctx context.Context, tokens *postgres.Tokens, _ io.Writer,
	) error {
		return tokens.Set(ctx, *tok)
	}, nil
}

// parseRemove returns the command "token remove".
func parseRemove(args []string) (tokenCommand, error) {
	tokenID, err := onlyID(args)
	if err != nil {
		return nil, err
	}

	return func(
		ctx context.Context, tokens *postgres.Tokens, _ io.Writer,
	) error {
		return tokens.Remove(ctx, tokenID)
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

// list writes the tokens as a table.
func list(ctx context.Context, tokens *postgres.Tokens, out io.Writer) error {
	const (
		minWidth, tabWidth = 0, 0
		gap                = 2
		noFlags            = 0
	)

	all, err := tokens.List(ctx)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	table := tabwriter.NewWriter(out, minWidth, tabWidth, gap, ' ', noFlags)
	_, _ = fmt.Fprintln(table, "ID\tSTATUS\tEXPIRES\tGROUP\tHOLDER")

	for _, tok := range all {
		expires := "never"
		if !tok.ExpiresAt.IsZero() {
			expires = tok.ExpiresAt.UTC().Format(time.DateOnly)
		}

		_, _ = fmt.Fprintln(table, strings.Join([]string{
			string(tok.ID), string(tok.Status(time.Now())), expires,
			string(tok.GroupID), tok.Holder,
		}, "\t"))
	}

	return table.Flush() //nolint:wrapcheck // the error of out
}
