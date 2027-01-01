package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// parseUserAdd returns the command "user add".
func parseUserAdd(args []string) (command, error) {
	profile := user.Profile{
		Name: "", Email: "", FirstName: "", LastName: "", Roles: nil,
		Enabled: true,
	}

	flags := flag.NewFlagSet("user add", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Func("role", "", func(name string) error {
		profile.Roles = append(profile.Roles, name)

		return nil
	})

	err := flags.Parse(args)
	if err != nil {
		return nil, fmt.Errorf("%w\n%w", err, errUsage)
	}

	profile.Name, err = onlyName(flags.Args())
	if err != nil {
		return nil, err
	}

	return func(ctx context.Context, conn *sql.DB, out io.Writer) error {
		return addUser(ctx, conn, out, profile)
	}, nil
}

// addUser adds a user, and prints the first password.
func addUser(
	ctx context.Context, conn *sql.DB, out io.Writer, profile user.Profile,
) error {
	for _, name := range profile.Roles {
		_, err := postgres.NewRoles(conn).Get(ctx, name)
		if err != nil {
			return fmt.Errorf("role %s: %w", name, err)
		}
	}

	first := password.New()

	_, err := postgres.NewAccounts(conn).Create(ctx, profile, first)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	return printLine(out, first)
}

// parseUserPassword returns the command "user password".
func parseUserPassword(args []string) (command, error) {
	name, err := onlyName(args)
	if err != nil {
		return nil, err
	}

	return func(ctx context.Context, conn *sql.DB, out io.Writer) error {
		accounts := postgres.NewAccounts(conn)

		accountID, err := accounts.Find(ctx, name)
		if err != nil {
			return err //nolint:wrapcheck // it says enough
		}

		next := password.New()

		err = accounts.SetPassword(
			ctx, accountID, password.Hash(next), true,
		)
		if err != nil {
			return err //nolint:wrapcheck // it says enough
		}

		return printLine(out, next)
	}, nil
}

// onlyName returns the one argument of a command as the name of a user.
func onlyName(args []string) (string, error) {
	const (
		first  = 0
		wanted = 1
	)

	if len(args) != wanted {
		return "", errUsage
	}

	return user.NewName(args[first]) //nolint:wrapcheck // it says enough
}

func printLine(out io.Writer, text string) error {
	_, err := fmt.Fprintln(out, text)

	return err //nolint:wrapcheck // the error of out
}

// listUsers writes the users as a table.
func listUsers(ctx context.Context, conn *sql.DB, out io.Writer) error {
	accounts, err := postgres.NewAccounts(conn).List(
		ctx, "", "", math.MaxInt32,
	)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	rows := make([][]string, len(accounts))

	for index, account := range accounts {
		status := "active"
		if !account.Enabled {
			status = "disabled"
		}

		rows[index] = []string{
			account.Name, status, strings.Join(account.Roles, ","),
		}
	}

	return writeTable(out, "NAME STATUS ROLES", rows)
}
