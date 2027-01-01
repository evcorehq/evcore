//go:build !unit && !integration

package signin_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	publicURL = "http://evcore.example"
	startPath = "/auth/csms/sign-in"
	callback  = "/auth/csms/callback"
	signOut   = "/auth/csms/sign-out"
	location  = "Location"
	anaName   = "ana"
	empty     = 0
	// later is after the provider has to confirm a user again.
	later = 2 * tokenLife
)

// store keeps the logins in memory.
type store struct {
	logins map[signin.Key]signin.Login
	lock   sync.Mutex
}

func (s *store) Add(
	_ context.Context, key signin.Key, login signin.Login,
) error {
	s.logins[key] = login

	return nil
}

func (s *store) Get(
	_ context.Context, key signin.Key,
) (signin.Login, error) {
	login, ok := s.logins[key]
	if !ok {
		return signin.Login{}, signin.ErrSignedOut
	}

	return login, nil
}

func (s *store) Renew(
	ctx context.Context,
	key signin.Key,
	renew func(signin.Login) (signin.Login, error),
) (signin.Login, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	login, err := s.Get(ctx, key)
	if err != nil {
		return signin.Login{}, err
	}

	login, err = renew(login)
	if errors.Is(err, signin.ErrSignedOut) {
		delete(s.logins, key)
	}

	if err == nil {
		s.logins[key] = login
	}

	return login, err
}

func (s *store) Remove(
	ctx context.Context, key signin.Key,
) (signin.Login, error) {
	login, err := s.Get(ctx, key)
	delete(s.logins, key)

	return login, err
}

// programs has no program.
type programs struct{}

func (programs) User(context.Context, signin.Key) (user.User, error) {
	return user.User{}, signin.ErrSignedOut
}

// browser is one browser at a CSMS of its own.
type browser struct {
	t        *testing.T
	provider *provider
	store    *store
	service  *signin.Service
	handler  *http.ServeMux
	cookies  map[string]string
	host     string
	now      time.Time
}

func newBrowser(t *testing.T, address string) *browser {
	t.Helper()

	client := new(browser)
	client.t = t
	client.provider = newProvider(t)
	client.store = &store{
		logins: map[signin.Key]signin.Login{}, lock: sync.Mutex{},
	}
	client.cookies = map[string]string{}
	client.now = time.Now()
	client.service = signin.New(
		signin.Config{
			PublicURL: address, Issuer: client.provider.address,
			ClientID: clientID, ClientSecret: clientSecret,
			APIAudience: audience,
		},
		signin.Stores{
			Logins: client.store, Accounts: nil, Programs: programs{},
		},
		func() time.Time { return client.now },
		slog.New(slog.NewTextHandler(t.Output(), nil)),
	)
	client.handler = http.NewServeMux()
	client.service.Register(client.handler)

	_, client.host, _ = strings.Cut(address, "://")

	return client
}

// signedOut reports whether the CSMS keeps no login.
func (b *browser) signedOut() bool {
	return len(b.store.logins) == empty
}

// request returns a request with the cookies of the browser.
func (b *browser) request(method, target string) *http.Request {
	request := httptest.NewRequestWithContext(
		b.t.Context(), method, target, http.NoBody,
	)
	request.Host = b.host

	for name, value := range b.cookies {
		cookie := new(http.Cookie) //nolint:gosec // it is of a request
		cookie.Name, cookie.Value = name, value
		request.AddCookie(cookie)
	}

	return request
}

// open sends a request, and keeps the cookies of the answer.
func (b *browser) open(method, target string) *httptest.ResponseRecorder {
	b.t.Helper()

	recorder := httptest.NewRecorder()
	b.handler.ServeHTTP(recorder, b.request(method, target))
	b.keep(recorder)

	return recorder
}

// keep stores the cookies of an answer.
func (b *browser) keep(recorder *httptest.ResponseRecorder) {
	b.t.Helper()

	for _, cookie := range recorder.Result().Cookies() {
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
			b.t.Errorf("a script or another site can use %v", cookie)
		}

		b.cookies[cookie.Name] = cookie.Value
		if cookie.Value == "" {
			delete(b.cookies, cookie.Name)
		}
	}
}

// start opens the sign-in, and returns the state that the provider gets.
func (b *browser) start() string {
	b.t.Helper()

	answer := b.open(http.MethodGet, startPath)

	address, err := url.Parse(answer.Header().Get(location))
	if err != nil || answer.Code != http.StatusSeeOther {
		b.t.Fatalf("start: %d %v: %s", answer.Code, err, answer.Body)
	}

	query := address.Query()
	if query.Get("code_challenge_method") != "S256" {
		b.t.Errorf("the sign-in has no PKCE: %v", address)
	}

	b.provider.nonce = query.Get("nonce")

	return query.Get("state")
}

// finish comes back from the provider with a code.
func (b *browser) finish(state, code string) *httptest.ResponseRecorder {
	b.t.Helper()

	return b.open(http.MethodGet, callback+"?"+url.Values{
		"state": {state}, "code": {code},
	}.Encode())
}

func (b *browser) signIn() {
	b.t.Helper()

	answer := b.finish(b.start(), goodCode)
	if answer.Code != http.StatusSeeOther ||
		answer.Header().Get(location) != "/" {
		b.t.Fatalf("callback: %d %s", answer.Code, answer.Body)
	}
}

func (b *browser) user() (user.User, error) {
	found, err := b.service.User(b.request(http.MethodGet, "/api/me"))
	if err != nil {
		return found, fmt.Errorf("who is signed in: %w", err)
	}

	return found, nil
}

// isAna reports whether got is Ana with the roles.
func isAna(got user.User, roles ...string) bool {
	return reflect.DeepEqual(got, user.User{
		Subject: subject, Name: anaName, Roles: roles, Granted: nil,
	})
}

func TestService_SignsIn(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	got, err := client.user()
	if err != nil || !isAna(got, client.provider.roles...) {
		t.Errorf("user = %+v, %v", got, err)
	}

	if len(client.cookies) != len(client.store.logins) {
		t.Errorf("cookies = %v, want only the login", client.cookies)
	}
}

// With TLS a browser refuses a login cookie that came without it.
func TestService_LocksTheCookiesWithTLS(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, "https://evcore.example")
	client.signIn()

	if _, ok := client.cookies["__Host-evcore_login"]; !ok {
		t.Errorf("cookies = %v, want __Host-evcore_login", client.cookies)
	}
}

// A browser keeps the cookies of 127.0.0.1 and localhost apart.
func TestService_StartsAtThePublicAddress(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.host = "127.0.0.1:8081"

	got := client.open(http.MethodGet, startPath).Header().Get(location)
	if got != publicURL+startPath {
		t.Errorf("Location = %q", got)
	}
}

func TestService_RefusesTheCallback(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		open func(*browser) *httptest.ResponseRecorder
		want int
	}{
		"without a start": {
			want: http.StatusBadRequest,
			open: func(client *browser) *httptest.ResponseRecorder {
				return client.finish("", goodCode)
			},
		},
		"of another sign-in": {
			want: http.StatusBadRequest,
			open: func(client *browser) *httptest.ResponseRecorder {
				return client.finish(client.start()+"x", goodCode)
			},
		},
		"with a wrong code": {
			want: http.StatusBadGateway,
			open: func(client *browser) *httptest.ResponseRecorder {
				return client.finish(client.start(), "bad")
			},
		},
		"with an ID token of another sign-in": {
			want: http.StatusBadGateway,
			open: func(client *browser) *httptest.ResponseRecorder {
				state := client.start()
				client.provider.nonce = "other"

				return client.finish(state, goodCode)
			},
		},
		"that the provider refused": {
			want: http.StatusForbidden,
			open: func(client *browser) *httptest.ResponseRecorder {
				return client.open(
					http.MethodGet,
					callback+"?error=access_denied&state="+client.start(),
				)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client := newBrowser(t, publicURL)

			answer := test.open(client)
			if answer.Code != test.want || !client.signedOut() {
				t.Errorf(
					"status = %d, want %d; logins = %v",
					answer.Code, test.want, client.store.logins,
				)
			}
		})
	}
}

// A new role reaches a user that is signed in.
func TestService_RenewsTheUser(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	client.provider.roles = []string{user.RoleViewer}

	for _, noIDToken := range []bool{false, true} {
		client.provider.noIDToken = noIDToken
		client.now = client.now.Add(later)

		got, err := client.user()
		if err != nil || !isAna(got, user.RoleViewer) {
			t.Errorf("user = %+v, %v", got, err)
		}
	}
}

// A user that the provider no longer knows is signed out.
func TestService_EndsALoginThatTheProviderRefuses(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	client.provider.refuses = true
	client.now = client.now.Add(later)

	_, err := client.user()
	if !errors.Is(err, signin.ErrSignedOut) || !client.signedOut() {
		t.Errorf("error = %v, logins = %v", err, client.store.logins)
	}
}

// An answer that is wrong or missing says nothing about the user: the request
// fails, and the login stays.
func TestService_KeepsALoginAfterAFailure(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	client.provider.subject = "another"
	client.now = client.now.Add(later)

	_, err := client.user()
	if err == nil || errors.Is(err, signin.ErrSignedOut) ||
		client.signedOut() {
		t.Errorf("error = %v, logins = %v", err, client.store.logins)
	}
}

func TestService_SignsOut(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	var answer struct {
		Next string `json:"next"`
	}

	err := json.NewDecoder(client.open(http.MethodPost, signOut).Body).
		Decode(&answer)
	if err != nil {
		t.Fatal(err)
	}

	next, err := url.Parse(answer.Next)
	if err != nil {
		t.Fatal(err)
	}

	query := next.Query()
	if next.Path != "/logout" || query.Get("id_token_hint") == "" ||
		query.Get("post_logout_redirect_uri") !=
			publicURL+"/auth/csms/signed-out" {
		t.Errorf("next = %v", next)
	}

	if len(client.cookies) != empty || !client.signedOut() {
		t.Errorf("cookies = %v, logins = %v",
			client.cookies, client.store.logins)
	}
}

func TestService_SignsOutTwice(t *testing.T) {
	t.Parallel()

	answer := newBrowser(t, publicURL).open(http.MethodPost, signOut)
	if got := strings.TrimSpace(answer.Body.String()); got != `{"next":"/"}` {
		t.Errorf("answer = %d %s", answer.Code, got)
	}
}
