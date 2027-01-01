//go:build !functional && !integration

package password_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/password"
)

const (
	good = "correct horse battery"
	// tooLong is a length that no password has.
	tooLong = 129
)

func TestHash(t *testing.T) {
	t.Parallel()

	first, second := password.Hash(good), password.Hash(good)
	if first == second {
		t.Error("two hashes have the same salt")
	}

	if !password.Matches(first, good) || !password.Matches(second, good) {
		t.Errorf("%s is not the hash of its password", first)
	}

	if password.Matches(first, good+" ") {
		t.Error("another password matches")
	}
}

// A hash that the program did not make matches nothing.
func TestMatches_RefusesAnotherFormat(t *testing.T) {
	t.Parallel()

	hash := password.Hash(good)
	last := strings.LastIndex(hash, "$")

	for name, wrong := range map[string]string{
		"nothing":         "",
		"the password":    good,
		"another version": strings.ReplaceAll(hash, "v=19", "v=16"),
		"no key":          hash[:last],
		"an empty key":    hash[:last] + "$",
		"a wrong salt":    strings.ReplaceAll(hash, "p=1$", "p=1$!"),
	} {
		if password.Matches(wrong, good) {
			t.Errorf("%s matches", name)
		}
	}
}

func TestValidate(t *testing.T) {
	t.Parallel()

	const name = "ana@example.org"

	err := password.Validate(good, name)
	if err != nil {
		t.Errorf("a good password: %v", err)
	}

	err = password.Validate(password.New(), name)
	if err != nil {
		t.Errorf("a random password: %v", err)
	}

	for _, weak := range []string{
		"", "elevenchars", "ñññññññññññ", "ANA@example.org",
		strings.Repeat("a", tooLong), good + "\xff",
	} {
		err = password.Validate(weak, name)
		if !errors.Is(err, password.ErrWeak) {
			t.Errorf("%q: error = %v, want ErrWeak", weak, err)
		}
	}
}
