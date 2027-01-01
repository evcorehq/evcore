//go:build !unit && !integration

package signin_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	oldPassword = "correct horse battery"
	newPassword = "staple correct horse"
	oneTry      = 1
	// pause is longer than a login counts without a look at the account.
	pause = 10 * time.Minute
	// tooLarge is the size of a body that nobody needs.
	tooLarge = 9 << 10
)

// accounts has one user, Ana.
type accounts struct {
	store *store
	err   error
	hash  string
	roles []string
	// failures counts the tries since the last good one.
	failures   int
	mustChange bool
	disabled   bool
}

func (a *accounts) StartAttempt(
	_ context.Context, name string,
) (signin.Attempt, error) {
	if name != anaName || a.disabled {
		return signin.Attempt{}, user.ErrNotFound
	}

	a.failures++

	return signin.Attempt{
		Hash: a.hash, MustChange: a.mustChange, User: user.User{
			Subject: subject, Name: name, Roles: a.roles, Granted: nil,
		},
	}, a.err
}

func (a *accounts) EndAttempt(context.Context, string) error {
	a.failures = empty

	return nil
}

func (a *accounts) SetPassword(
	_ context.Context, _, hash string, mustChange bool,
) error {
	a.hash, a.mustChange, a.failures = hash, mustChange, empty
	clear(a.store.logins)

	return nil
}

func (a *accounts) Get(context.Context, string) (user.Account, error) {
	var found user.Account

	found.Name, found.Roles, found.Enabled = anaName, a.roles, !a.disabled

	return found, a.err
}

// newLocal returns a browser at a CSMS that signs the users in itself.
func newLocal(t *testing.T) (*browser, *accounts) {
	t.Helper()

	client := newBrowser(t, publicURL)
	known := &accounts{
		store: client.store, hash: password.Hash(oldPassword),
		roles: []string{user.RoleViewer}, err: nil, failures: empty,
		mustChange: false, disabled: false,
	}
	client.service = signin.New(
		signin.Config{
			PublicURL: publicURL, Issuer: "", ClientID: "", ClientSecret: "",
			APIAudience: "",
		},
		signin.Stores{
			Logins: client.store, Accounts: known, Programs: programs{},
		},
		func() time.Time { return client.now },
		slog.New(slog.NewTextHandler(t.Output(), nil)),
	)
	client.handler = http.NewServeMux()
	client.service.Register(client.handler)

	return client, known
}

// refusal is the answer when there is no login.
type refusal struct {
	Error          string `json:"error"`
	ChoosePassword bool   `json:"choosePassword"`
}

// entry is what a user enters to sign in.
type entry struct{ name, old, chosen string }

// enter sends an entry, and returns the status and the refusal.
func (b *browser) enter(given entry) (int, refusal) {
	b.t.Helper()

	body, err := json.Marshal(map[string]string{
		"name": given.name, "password": given.old,
		"newPassword": given.chosen,
	})
	if err != nil {
		b.t.Fatal(err)
	}

	return b.post(string(body))
}

func (b *browser) post(body string) (int, refusal) {
	b.t.Helper()

	request := httptest.NewRequestWithContext(
		b.t.Context(), http.MethodPost, startPath, strings.NewReader(body),
	)
	request.Host = b.host

	recorder := httptest.NewRecorder()
	b.handler.ServeHTTP(recorder, request)
	b.keep(recorder)

	var refused refusal

	if recorder.Code != http.StatusNoContent {
		err := json.NewDecoder(recorder.Body).Decode(&refused)
		if err != nil || refused.Error == "" {
			b.t.Errorf("%d without a reason: %v", recorder.Code, err)
		}
	}

	return recorder.Code, refused
}

func TestLocal_SignsIn(t *testing.T) {
	t.Parallel()

	client, known := newLocal(t)
	known.failures = oneTry

	status, _ := client.enter(entry{"Ana", oldPassword, ""})
	if status != http.StatusNoContent || known.failures != empty {
		t.Fatalf("status = %d, failures = %d", status, known.failures)
	}

	got, err := client.user()
	if err != nil || !isAna(got, user.RoleViewer) {
		t.Errorf("user = %+v, %v", got, err)
	}

	answer := client.open(http.MethodPost, signOut)
	if strings.TrimSpace(answer.Body.String()) != `{"next":"/"}` ||
		!client.signedOut() {
		t.Errorf("sign-out: %d %s", answer.Code, answer.Body)
	}
}

// refusedTry is a try to sign in that fails.
type refusedTry struct {
	// prepare changes what is there before. Nil changes nothing.
	prepare func(*browser, *accounts)
	given   entry
	status  int
	choose  bool
}

func refusedTries() map[string]refusedTry {
	right := entry{anaName, oldPassword, ""}

	return map[string]refusedTry{
		"a wrong password": {
			nil,
			entry{anaName, newPassword, ""},
			http.StatusForbidden,
			false,
		},
		"a wrong password with a new one": {
			nil,
			entry{anaName, newPassword, oldPassword},
			http.StatusForbidden, false,
		},
		"an unknown user": {
			nil,
			entry{"ben", oldPassword, ""},
			http.StatusForbidden,
			false,
		},
		"a name that cannot be": {
			nil,
			entry{"Zoë", oldPassword, ""},
			http.StatusForbidden,
			false,
		},
		"a password that somebody else knows": {
			func(_ *browser, known *accounts) { known.mustChange = true },
			right, http.StatusForbidden, true,
		},
		"a short new password": {
			nil,
			entry{anaName, oldPassword, "short"},
			http.StatusBadRequest, true,
		},
		"the same password again": {
			nil,
			entry{anaName, oldPassword, oldPassword},
			http.StatusBadRequest, true,
		},
		"another address": {
			func(client *browser, _ *accounts) {
				client.host = "127.0.0.1:8081"
			}, right, http.StatusMisdirectedRequest, false,
		},
		"a database that is away": {
			func(_ *browser, known *accounts) {
				known.err = errors.ErrUnsupported
			}, right, http.StatusServiceUnavailable, false,
		},
	}
}

func TestLocal_Refuses(t *testing.T) {
	t.Parallel()

	for name, test := range refusedTries() {
		client, known := newLocal(t)
		if test.prepare != nil {
			test.prepare(client, known)
		}

		status, refused := client.enter(test.given)
		if status != test.status || refused.ChoosePassword != test.choose ||
			!client.signedOut() {
			t.Errorf("%s: %d %+v, logins = %v",
				name, status, refused, client.store.logins)
		}
	}
}

func TestLocal_RefusesAWrongBody(t *testing.T) {
	t.Parallel()

	client, _ := newLocal(t)

	for _, body := range []string{"", "[]", strings.Repeat(" ", tooLarge)} {
		status, _ := client.post(body)
		if status != http.StatusBadRequest {
			t.Errorf("%.10q: status = %d", body, status)
		}
	}
}

// A new password ends the other logins of the user.
func TestLocal_ChangesThePassword(t *testing.T) {
	t.Parallel()

	client, known := newLocal(t)
	known.mustChange = true

	var other signin.Login

	client.store.logins[signin.Key{}] = other

	status, _ := client.enter(entry{anaName, oldPassword, newPassword})
	if status != http.StatusNoContent || known.mustChange ||
		!password.Matches(known.hash, newPassword) {
		t.Fatalf("status = %d, accounts = %+v", status, known)
	}

	_, err := client.user()
	if err != nil || len(client.store.logins) != len(client.cookies) {
		t.Errorf("error = %v, logins = %v", err, client.store.logins)
	}
}

func TestLocal_ReadsTheUserAgain(t *testing.T) {
	t.Parallel()

	client, known := newLocal(t)
	client.enter(entry{anaName, oldPassword, ""})

	known.roles = []string{user.RoleAdmin}
	client.now = client.now.Add(pause)

	got, err := client.user()
	if err != nil || !isAna(got, user.RoleAdmin) {
		t.Errorf("user = %+v, %v", got, err)
	}

	known.disabled = true
	client.now = client.now.Add(pause)

	_, err = client.user()
	if !errors.Is(err, signin.ErrSignedOut) || !client.signedOut() {
		t.Errorf("a disabled user: error = %v", err)
	}
}

// A login ends when nobody uses it, and also after ten hours of use.
func TestLocal_LoginsEnd(t *testing.T) {
	t.Parallel()

	const (
		short = 20 * time.Minute
		long  = 40 * time.Minute
		shift = 10 * time.Hour
	)

	for name, test := range map[string]struct {
		step  time.Duration
		total time.Duration
		ended bool
	}{
		"a break":      {step: short, total: short, ended: false},
		"a long one":   {step: long, total: long, ended: true},
		"a long shift": {step: short, total: shift - short, ended: false},
		"a day":        {step: short, total: shift + short, ended: true},
	} {
		client, _ := newLocal(t)
		client.enter(entry{anaName, oldPassword, ""})

		var err error

		for range int(test.total / test.step) {
			client.now = client.now.Add(test.step)
			_, err = client.user()
		}

		if errors.Is(err, signin.ErrSignedOut) != test.ended {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

func TestLocal_RefusesAnotherToken(t *testing.T) {
	t.Parallel()

	client, _ := newLocal(t)

	_, err := client.authorized(bearer + client.provider.idToken())
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("error = %v, want ErrSignedOut", err)
	}
}
