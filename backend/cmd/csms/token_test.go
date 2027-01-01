//go:build !functional && !integration

package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/token"
	"github.com/evcorehq/evcore/backend/internal/user"
)

func TestParse_NoCommandServes(t *testing.T) {
	t.Parallel()

	command, err := parse(nil)
	if command != nil || err != nil {
		t.Errorf("parse(nil): command = %t, error = %v; want none",
			command != nil, err)
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	for _, line := range []string{
		"token list",
		"session list",
		"token remove CARD-1",
		"token set CARD-1",
		"token set -group FLEET -holder Ana -blocked CARD-1",
		"token set -expires 2027-01-31 CARD-1",
		"user list",
		"user add -role admin -role night-shift Ana",
		"user password ana",
	} {
		command, err := parse(strings.Fields(line))
		if command == nil || err != nil {
			t.Errorf("parse(%q): error = %v, want a command", line, err)
		}
	}
}

func TestParse_Refuses(t *testing.T) {
	t.Parallel()

	for line, want := range map[string]error{
		"serve ":                                errUsage,
		"token":                                 errUsage,
		"tokens list":                           errUsage,
		"token add CARD-1":                      errUsage,
		"token list CARD-1":                     errUsage,
		"session":                               errUsage,
		"session list CP001":                    errUsage,
		"token remove":                          errUsage,
		"token remove CARD-1 CARD-2":            errUsage,
		"token remove Zoë":                      token.ErrInvalidID,
		"token set":                             errUsage,
		"token set CARD-1 -blocked":             errUsage,
		"token set -unknown CARD-1":             errUsage,
		"token set -expires 31-01-2027 CARD-1":  errUsage,
		"token set -group Zoë CARD-1":           errUsage,
		"token set -group FLEET -blocked  Zoë ": token.ErrInvalidID,
		"user add":                              errUsage,
		"user add -admin ana":                   errUsage,
		"user add Zoë":                          user.ErrInvalid,
		"user password":                         errUsage,
	} {
		_, err := parse(strings.Fields(line))
		if !errors.Is(err, want) {
			t.Errorf("parse(%q): error = %v, want %v", line, err, want)
		}
	}
}
