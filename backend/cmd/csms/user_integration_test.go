//go:build !unit && !functional

package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// runAll runs commands that print one thing each.
func runAll(
	t *testing.T, getenv func(string) string, lines ...string,
) []string {
	t.Helper()

	printed := make([]string, len(lines))

	for index, line := range lines {
		out, err := runCommand(t, getenv, line)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}

		printed[index] = strings.Join(strings.Fields(out), " ")
	}

	return printed
}

func TestRun_UserCommands(t *testing.T) {
	t.Parallel()

	const first, second, list = 0, 1, 2

	getenv := newEnvironment(t)
	printed := runAll(
		t, getenv, "user add -role admin Ana", "user password ANA",
		"user list",
	)

	if printed[first] == "" || printed[second] == "" ||
		printed[first] == printed[second] {
		t.Errorf("the passwords are %q", printed)
	}

	if printed[list] != "NAME STATUS ROLES ana active admin" {
		t.Errorf("user list = %q", printed[list])
	}

	for line, want := range map[string]error{
		"user add ana":             user.ErrConflict,
		"user add -role clerk eva": user.ErrNotFound,
		"user password eva":        user.ErrNotFound,
	} {
		_, err := runCommand(t, getenv, line)
		if !errors.Is(err, want) {
			t.Errorf("%s: error = %v, want %v", line, err, want)
		}
	}
}
