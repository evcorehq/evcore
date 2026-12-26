//go:build !unit && !functional

package postgres_test

import (
	"crypto/sha256"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
)

const cookie = "cookie"

var errProvider = errors.New("the provider is away")

// newKey returns the key of a cookie.
func newKey(value string) signin.Key {
	return sha256.Sum256([]byte(value))
}

// newLogin returns a login with every field set.
func newLogin() signin.Login {
	return signin.Login{
		CheckedUntil: time.Now().Truncate(time.Second),
		User: user.User{
			Subject: "7f3a", Name: "ana", Permissions: nil,
			Roles: []string{user.RoleOperator, "offline_access"},
		},
		RefreshToken: "refresh", IDToken: "id",
	}
}

// sameLogin reports whether two logins are equal. PostgreSQL returns a time in
// the zone of the session.
func sameLogin(got, want signin.Login) bool {
	equalTime := got.CheckedUntil.Equal(want.CheckedUntil)
	got.CheckedUntil, want.CheckedUntil = time.Time{}, time.Time{}

	return equalTime && reflect.DeepEqual(got, want)
}

// addLogin returns a login table with one login, and its key.
func addLogin(t *testing.T) (*postgres.Logins, signin.Key) {
	t.Helper()

	logins, key := postgres.NewLogins(testdb.Pool(t)), newKey(cookie)

	err := logins.Add(t.Context(), key, newLogin())
	if err != nil {
		t.Fatal(err)
	}

	return logins, key
}

func TestLogins_GetAndRemove(t *testing.T) {
	t.Parallel()

	logins, key := postgres.NewLogins(testdb.Pool(t)), newKey(cookie)
	want := newLogin()

	err := logins.Add(t.Context(), key, want)
	if err != nil {
		t.Fatal(err)
	}

	got, err := logins.Get(t.Context(), key)
	if err != nil || !sameLogin(got, want) {
		t.Errorf("Get = %+v, %v", got, err)
	}

	got, err = logins.Remove(t.Context(), key)
	if err != nil || !sameLogin(got, want) {
		t.Errorf("Remove = %+v, %v", got, err)
	}

	_, err = logins.Get(t.Context(), key)
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("Get after Remove: error = %v", err)
	}
}

func TestLogins_AddRemovesTheUnusedOnes(t *testing.T) {
	t.Parallel()

	const twoDays = 48 * time.Hour

	old, recent := newKey("old"), newKey("recent")
	logins := postgres.NewLogins(testdb.Pool(t))
	unused := newLogin()
	unused.CheckedUntil = unused.CheckedUntil.Add(-twoDays)

	for _, entry := range []struct {
		login signin.Login
		key   signin.Key
	}{{unused, old}, {newLogin(), recent}} {
		err := logins.Add(t.Context(), entry.key, entry.login)
		if err != nil {
			t.Fatal(err)
		}
	}

	_, err := logins.Get(t.Context(), old)
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("the unused login is still there: %v", err)
	}
}

func TestLogins_Renew(t *testing.T) {
	t.Parallel()

	want := newLogin()
	want.User.Roles = []string{user.RoleViewer}
	logins, key := addLogin(t)

	// A provider that is away changes nothing.
	for _, answer := range []error{nil, errProvider} {
		_, err := logins.Renew(t.Context(), key,
			func(signin.Login) (signin.Login, error) { return want, answer })
		if !errors.Is(err, answer) {
			t.Errorf("Renew: error = %v, want %v", err, answer)
		}
	}

	got, err := logins.Get(t.Context(), key)
	if err != nil || !sameLogin(got, want) {
		t.Errorf("Get = %+v, %v; want %+v", got, err, want)
	}
}

// After a change of a user, the provider has to say again who they are.
func TestLogins_Recheck(t *testing.T) {
	t.Parallel()

	logins, key := postgres.NewLogins(testdb.Pool(t)), newKey(cookie)
	login := newLogin()
	login.CheckedUntil = login.CheckedUntil.Add(time.Hour)

	err := logins.Add(t.Context(), key, login)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		subject string
		due     bool
	}{{"another", false}, {login.User.Subject, true}} {
		err := logins.Recheck(t.Context(), test.subject)
		if err != nil {
			t.Fatal(err)
		}

		got, err := logins.Get(t.Context(), key)
		if err != nil || got.CheckedUntil.Before(time.Now()) != test.due {
			t.Errorf("after %s: %v, %v", test.subject, got.CheckedUntil, err)
		}
	}
}

func TestLogins_RenewEndsALogin(t *testing.T) {
	t.Parallel()

	logins, key := addLogin(t)

	_, err := logins.Renew(t.Context(), key,
		func(login signin.Login) (signin.Login, error) {
			return login, signin.ErrSignedOut
		})
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("Renew: error = %v", err)
	}

	_, err = logins.Get(t.Context(), key)
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("Get: error = %v", err)
	}
}

// The requests of one browser renew one after the other, because a provider
// can accept a refresh token only once.
func TestLogins_RenewIsSerialized(t *testing.T) {
	t.Parallel()

	const requests = 8

	logins, key := addLogin(t)

	// count has no lock, so the race detector finds two renewals at once.
	var (
		group sync.WaitGroup
		count int
	)

	//nolint:unparam // Renew sets the type
	renew := func(login signin.Login) (signin.Login, error) {
		count++
		login.RefreshToken += "+"

		return login, nil
	}

	for range requests {
		group.Go(func() { _, _ = logins.Renew(t.Context(), key, renew) })
	}

	group.Wait()

	got, err := logins.Get(t.Context(), key)
	want := newLogin().RefreshToken + strings.Repeat("+", requests)

	if err != nil || got.RefreshToken != want || count != requests {
		t.Errorf("RefreshToken = %q, %v; want %q", got.RefreshToken, err, want)
	}
}
