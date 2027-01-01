//go:build !unit && !functional

package postgres_test

import (
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
)

const (
	accountName = "ana"
	firstOne    = "the-first-password"
	newHash     = "a-new-hash"
	nobody      = "nobody"
	billing     = "billing"
	// maxFailures is how many wrong passwords lock a user out.
	maxFailures = 5
)

func newProfile(name string, roles ...string) user.Profile {
	return user.Profile{
		Name: name, Email: name + "@example.org", FirstName: "Ana",
		LastName: "Ruiz", Roles: append([]string{}, roles...), Enabled: true,
	}
}

// addAccount returns a user that is signed in, and the key of the login.
func addAccount(
	t *testing.T, conn *sql.DB, roles ...string,
) (user.Account, signin.Key) {
	t.Helper()

	added, err := postgres.NewAccounts(conn).Create(
		t.Context(), newProfile(accountName, roles...), firstOne,
	)
	if err != nil {
		t.Fatal(err)
	}

	login, key := newLogin(), newKey(added.ID)
	login.CheckedUntil = time.Now().Add(time.Hour)
	login.User.Subject, login.User.Roles = added.ID, roles

	err = postgres.NewLogins(conn).Add(t.Context(), key, login)
	if err != nil {
		t.Fatal(err)
	}

	return added, key
}

// sameAccount reports whether two users are equal.
func sameAccount(got, want user.Account) bool {
	equalTime := got.CreatedAt.Equal(want.CreatedAt)
	got.CreatedAt, want.CreatedAt = time.Time{}, time.Time{}

	return equalTime && reflect.DeepEqual(got, want)
}

// checkAccount reports an error when the user is not want.
func checkAccount(t *testing.T, conn *sql.DB, want user.Account) {
	t.Helper()

	got, err := postgres.NewAccounts(conn).Get(t.Context(), want.ID)
	if err != nil || !sameAccount(got, want) {
		t.Errorf("Get = %+v, %v; want %+v", got, err, want)
	}
}

// checkDue reports an error when the next request of the browser does not read
// the user again.
func checkDue(t *testing.T, conn *sql.DB, key signin.Key) {
	t.Helper()

	login, err := postgres.NewLogins(conn).Get(t.Context(), key)
	if err != nil || login.CheckedUntil.After(time.Now()) {
		t.Errorf("the login counts until %v, %v", login.CheckedUntil, err)
	}
}

// checkSignedOut reports an error when the login is still there.
func checkSignedOut(t *testing.T, conn *sql.DB, key signin.Key) {
	t.Helper()

	_, err := postgres.NewLogins(conn).Get(t.Context(), key)
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("the login: error = %v, want ErrSignedOut", err)
	}
}

func TestAccounts(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	want, key := addAccount(t, conn, user.RoleViewer)

	checkAccount(t, conn, want)

	want.Email, want.Enabled = "", false
	want.Roles = []string{user.RoleOperator}

	err := accounts.Update(t.Context(), want.ID, want.Profile)
	if err != nil {
		t.Fatal(err)
	}

	checkAccount(t, conn, want)
	checkDue(t, conn, key)

	err = accounts.Delete(t.Context(), want.ID)
	if err != nil {
		t.Fatal(err)
	}

	checkSignedOut(t, conn, key)
}

func TestAccounts_Refuses(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	addAccount(t, conn)

	noEmail := newProfile("ben")
	noEmail.Email = "Ben <ben@example.org>"

	for name, test := range map[string]struct {
		want    error
		profile user.Profile
	}{
		"the same name":   {user.ErrConflict, newProfile("ANA")},
		"no name":         {user.ErrInvalid, newProfile("")},
		"a wrong address": {user.ErrInvalid, noEmail},
	} {
		_, err := accounts.Create(t.Context(), test.profile, firstOne)
		if !errors.Is(err, test.want) {
			t.Errorf("%s: error = %v, want %v", name, err, test.want)
		}
	}

	for name, err := range map[string]error{
		"Update": accounts.Update(t.Context(), nobody, newProfile(nobody)),
		"Delete": accounts.Delete(t.Context(), nobody),
		"SetPassword": accounts.SetPassword(
			t.Context(), nobody, newHash, true,
		),
	} {
		if !errors.Is(err, user.ErrNotFound) {
			t.Errorf("%s: error = %v, want ErrNotFound", name, err)
		}
	}
}

// namesIn returns the names of a page of users.
func namesIn(
	t *testing.T, accounts *postgres.Accounts, search, after string,
) []string {
	t.Helper()

	const maximum = 2

	found, err := accounts.List(t.Context(), search, after, maximum)
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, len(found))
	for index, account := range found {
		names[index] = account.Name
	}

	return names
}

func TestAccounts_List(t *testing.T) {
	t.Parallel()

	const second, third = "ben", "cai"

	accounts := postgres.NewAccounts(testdb.Pool(t))

	for _, name := range []string{third, accountName, second} {
		_, err := accounts.Create(t.Context(), newProfile(name), firstOne)
		if err != nil {
			t.Fatal(err)
		}
	}

	for _, test := range []struct {
		search, after string
		want          []string
	}{
		{search: "", after: "", want: []string{accountName, second}},
		{search: "", after: second, want: []string{third}},
		{search: "BEN@ex", after: "", want: []string{second}},
		{search: "%", after: "", want: nil},
	} {
		got := namesIn(t, accounts, test.search, test.after)
		if !slices.Equal(got, test.want) {
			t.Errorf("%+v: %v", test, got)
		}
	}
}

// Five wrong passwords lock a user out.
func TestAccounts_LocksOut(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	added, _ := addAccount(t, conn)

	for range maxFailures {
		attempt, err := accounts.StartAttempt(t.Context(), accountName)
		if err != nil || !attempt.MustChange ||
			attempt.User.Subject != added.ID ||
			!password.Matches(attempt.Hash, firstOne) {
			t.Fatalf("StartAttempt = %+v, %v", attempt, err)
		}
	}

	_, err := accounts.StartAttempt(t.Context(), accountName)
	if !errors.Is(err, user.ErrNotFound) {
		t.Errorf("the sixth try: error = %v, want ErrNotFound", err)
	}
}

// A new password ends a lock, and the logins.
func TestAccounts_SetPassword(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	added, key := addAccount(t, conn)

	for range maxFailures {
		_, err := accounts.StartAttempt(t.Context(), accountName)
		if err != nil {
			t.Fatal(err)
		}
	}

	err := accounts.SetPassword(t.Context(), added.ID, newHash, false)
	if err != nil {
		t.Fatal(err)
	}

	attempt, err := accounts.StartAttempt(t.Context(), accountName)
	if err != nil || attempt.MustChange || attempt.Hash != newHash {
		t.Errorf("with the new password: %+v, %v", attempt, err)
	}

	checkSignedOut(t, conn, key)
}

func TestAccounts_EndAttemptForgetsTheTries(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	added, _ := addAccount(t, conn)

	for range maxFailures + maxFailures {
		_, err := accounts.StartAttempt(t.Context(), accountName)
		if err != nil {
			t.Fatal(err)
		}

		err = accounts.EndAttempt(t.Context(), added.ID)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestAccounts_RefusesADisabledUser(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	accounts := postgres.NewAccounts(conn)
	added, _ := addAccount(t, conn)
	added.Enabled = false

	err := accounts.Update(t.Context(), added.ID, added.Profile)
	if err != nil {
		t.Fatal(err)
	}

	_, err = accounts.StartAttempt(t.Context(), accountName)
	if !errors.Is(err, user.ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func newProgram(name string) user.Program {
	return user.Program{
		CreatedAt: time.Time{}, ExpiresAt: time.Time{}, ID: "", Name: name,
		Roles: []string{user.RoleViewer, roleName},
	}
}

// addProgram returns a program, and its token.
func addProgram(
	t *testing.T, programs *postgres.Programs, program user.Program,
) (user.Program, string) {
	t.Helper()

	token, key := signin.NewToken()

	added, err := programs.Create(t.Context(), program, key)
	if err != nil {
		t.Fatal(err)
	}

	return added, token
}

func TestPrograms(t *testing.T) {
	t.Parallel()

	programs := postgres.NewPrograms(testdb.Pool(t))
	want, token := addProgram(t, programs, newProgram("Billing"))

	got, err := programs.User(t.Context(), newKey(token))
	if err != nil || !reflect.DeepEqual(got, user.User{
		Subject: want.ID, Name: billing, Roles: want.Roles, Granted: nil,
	}) {
		t.Errorf("User = %+v, %v", got, err)
	}

	_, err = programs.Create(t.Context(), newProgram(billing), newKey(""))
	if !errors.Is(err, user.ErrConflict) {
		t.Errorf("the same name: error = %v, want ErrConflict", err)
	}

	err = programs.Delete(t.Context(), want.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = programs.User(t.Context(), newKey(token))
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("after Delete: error = %v, want ErrSignedOut", err)
	}
}

func TestPrograms_TokensExpire(t *testing.T) {
	t.Parallel()

	programs := postgres.NewPrograms(testdb.Pool(t))

	for name, test := range map[string]struct {
		want error
		left time.Duration
	}{
		"old": {signin.ErrSignedOut, -time.Minute}, "new": {nil, time.Hour},
	} {
		program := newProgram(name)
		program.ExpiresAt = time.Now().Add(test.left)
		_, token := addProgram(t, programs, program)

		_, err := programs.User(t.Context(), newKey(token))
		if !errors.Is(err, test.want) {
			t.Errorf("%s: error = %v, want %v", name, err, test.want)
		}
	}
}

// A new role with the name of an old one starts without users.
func TestRoles_RemoveTakesItFromEverybody(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)
	roles, programs := postgres.NewRoles(conn), postgres.NewPrograms(conn)
	account, key := addAccount(t, conn, user.RoleViewer, roleName)
	program, _ := addProgram(t, programs, newProgram(billing))

	err := errors.Join(
		roles.Set(t.Context(), newRole(user.Everywhere())),
		roles.Remove(t.Context(), roleName),
	)
	if err != nil {
		t.Fatal(err)
	}

	account.Roles = []string{user.RoleViewer}

	checkAccount(t, conn, account)
	checkDue(t, conn, key)

	program, err = programs.Get(t.Context(), program.ID)
	if err != nil || !slices.Equal(program.Roles, account.Roles) {
		t.Errorf("the program has %v, %v", program.Roles, err)
	}
}
