//go:build !unit && !integration

package signin_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	publicURL = "http://evcore.example"
	startPath = "/auth/csms/sign-in"
	callback  = "/auth/csms/callback"
	signOut   = "/auth/csms/sign-out"
	location  = "Location"
	wrongUser = "user = %+v, %v"
	empty     = 0
	// later is after the provider has to confirm a user again.
	later = 2 * tokenLife
	// longLife is the one of a token of some providers.
	longLife = 24 * time.Hour
)

// browser is one browser at a CSMS of its own.
type browser struct {
	t        *testing.T
	provider *provider
	store    *testutil.Logins
	service  *signin.Service
	handler  *http.ServeMux
	cookies  map[string]string
	config   signin.Config
	host     string
	now      time.Time
}

func newBrowser(t *testing.T, address string) *browser {
	t.Helper()

	client := new(browser)
	client.t = t
	client.provider = newProvider(t)
	client.store = testutil.NewLogins()
	client.cookies = map[string]string{}
	client.now = time.Now()
	client.config = signin.Config{
		PublicURL: address, Issuer: client.provider.address,
		ProviderAddress: "",
		ClientID:        clientID, ClientSecret: clientSecret,
		APIAudience: audience, RolesClaim: "", Scopes: "",
	}
	client.restart()

	_, client.host, _ = strings.Cut(address, "://")

	return client
}

// restart starts the service with the settings.
func (b *browser) restart() {
	b.service = signin.New(
		b.config, b.store, func() time.Time { return b.now },
		slog.New(slog.NewTextHandler(b.t.Output(), nil)),
	)
	b.handler = http.NewServeMux()
	b.service.Register(b.handler)
}

// rolesClaim starts the service again, with another claim for the roles.
func (b *browser) rolesClaim(name string) {
	b.config.RolesClaim = name
	b.restart()
}

// signedOut reports whether the CSMS keeps no login.
func (b *browser) signedOut() bool {
	return len(b.store.Kept) == empty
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

	for _, cookie := range recorder.Result().Cookies() {
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode {
			b.t.Errorf("a script or another site can use %v", cookie)
		}

		b.cookies[cookie.Name] = cookie.Value
		if cookie.Value == "" {
			delete(b.cookies, cookie.Name)
		}
	}

	return recorder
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
		Subject: subject, Name: "ana", Roles: roles, Granted: nil,
	})
}

func TestService_SignsIn(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.signIn()

	got, err := client.user()
	if err != nil || !isAna(got, client.provider.roles...) {
		t.Errorf(wrongUser, got, err)
	}

	if len(client.cookies) != len(client.store.Kept) {
		t.Errorf("cookies = %v, want only the login", client.cookies)
	}
}

// The issuer does not exist for this host, which reaches the provider at its
// own address.
func TestService_SignsInAtAProviderOnThisHost(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	_, client.config.ProviderAddress, _ = strings.Cut(
		client.provider.address, "://",
	)
	client.provider.address = "https://evcore.example" + issuerPath
	client.config.Issuer = client.provider.address
	client.restart()
	client.signIn()

	got, err := client.user()
	if err != nil || !isAna(got, client.provider.roles...) {
		t.Errorf(wrongUser, got, err)
	}
}

func TestService_SaysThatThereIsNoProvider(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.config.Issuer = ""
	client.restart()

	answer := client.open(http.MethodGet, startPath)
	if answer.Code != http.StatusServiceUnavailable ||
		!strings.Contains(answer.Body.String(), "evcore-zitadel") {
		t.Errorf("start: %d %s", answer.Code, answer.Body)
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
					answer.Code, test.want, client.store.Kept,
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
			t.Errorf(wrongUser, got, err)
		}
	}
}

// The tokens of some providers are good for a day. That is too long for a role
// that an admin took away.
func TestService_RenewsTheUserBeforeALongTokenEnds(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.provider.tokenLife = longLife
	client.signIn()

	client.provider.roles = []string{user.RoleViewer}
	client.now = client.now.Add(later)

	got, err := client.user()
	if err != nil || !isAna(got, user.RoleViewer) {
		t.Errorf(wrongUser, got, err)
	}
}

// A provider without refresh tokens cannot confirm a user, so the login is as
// good as the token.
func TestService_KeepsALoginWithoutARefreshToken(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	client.provider.tokenLife = time.Hour
	client.provider.noRefreshToken = true
	client.signIn()

	client.now = client.now.Add(later)

	got, err := client.user()
	if err != nil || !isAna(got, client.provider.roles...) {
		t.Errorf(wrongUser, got, err)
	}

	client.now = client.now.Add(time.Hour)

	_, err = client.user()
	if !errors.Is(err, signin.ErrSignedOut) {
		t.Errorf("error = %v, want ErrSignedOut", err)
	}
}

// A user that the provider no longer knows is signed out.
func TestService_EndsALoginThatTheProviderRefuses(t *testing.T) {
	t.Parallel()

	for refusal, ends := range map[string]bool{
		"invalid_grant":   true,
		"invalid_request": true,
		// The settings of the CSMS are wrong, not the user.
		"unauthorized_client": false,
	} {
		client := newBrowser(t, publicURL)
		client.signIn()

		client.provider.refusal = refusal
		client.now = client.now.Add(later)

		_, err := client.user()
		if err == nil || errors.Is(err, signin.ErrSignedOut) != ends ||
			client.signedOut() != ends {
			t.Errorf("%s: error = %v, logins = %v",
				refusal, err, client.store.Kept)
		}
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
		t.Errorf("error = %v, logins = %v", err, client.store.Kept)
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
			client.cookies, client.store.Kept)
	}
}

func TestService_SignsOutTwice(t *testing.T) {
	t.Parallel()

	answer := newBrowser(t, publicURL).open(http.MethodPost, signOut)
	if got := strings.TrimSpace(answer.Body.String()); got != `{"next":"/"}` {
		t.Errorf("answer = %d %s", answer.Code, got)
	}
}
