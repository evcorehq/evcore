// Package signin signs users in with OpenID Connect. The program does the
// sign-in, not the page: it keeps the tokens of the provider, and gives the
// browser only a random cookie.
//
// A [Service] serves the pages to sign in and out, and says who sent a
// request. A person has a [Login], which the provider confirms again from time
// to time, so a user that is blocked there loses the access here too. Another
// program sends an access token of the provider instead of a cookie.
//
// The provider is any OpenID Connect provider. [Config] says where its tokens
// have the roles.
package signin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/evcorehq/evcore/backend/internal/user"
	"golang.org/x/oauth2"
)

// The pages of the sign-in.
const (
	startPath     = "/auth/csms/sign-in"
	callbackPath  = "/auth/csms/callback"
	signOutPath   = "/auth/csms/sign-out"
	signedOutPath = "/auth/csms/signed-out"
)

// The names of the cookies.
const (
	loginCookie   = "login"
	attemptCookie = "attempt"
)

const (
	home = "/"
	get  = "GET "
	// errorField is the name of an error in the log and at the provider.
	errorField = "error"
	// attemptTime is how long a user has to sign in at the provider.
	attemptTime = 10 * time.Minute
	// secureScheme is the scheme of an address with TLS.
	secureScheme = "https://"
	// deleteCookie is the MaxAge that makes a browser delete a cookie.
	deleteCookie = -1
	// untilTheEnd is the MaxAge of a cookie that ends with the browser.
	untilTheEnd = 0
)

// Config says who signs the users in.
type Config struct {
	// PublicURL is the address of the CSMS in the browser, without a path.
	PublicURL string
	// Issuer is the address of the provider in its tokens. Without one, nobody
	// can sign in.
	Issuer string
	// ProviderAddress is the host and the port of a provider on this host,
	// without TLS. It is empty for one that this program reaches at Issuer.
	ProviderAddress string
	ClientID        string
	ClientSecret    string
	// APIAudience is the audience of the access tokens that other programs
	// send. It must not be ClientID: the ID tokens have that one, and they
	// pass through the browser.
	APIAudience string
	// RolesClaim is the claim with the roles of a user: a list, or an object
	// with a name for each role. By default that is "roles", and also
	// "realm_access", where Keycloak puts them in an access token.
	RolesClaim string
	// Scopes is what the sign-in asks for, with spaces between. By default
	// that is "openid profile".
	Scopes string
}

// Service signs users in and out. Build it with [New]. It is safe for
// concurrent use.
type Service struct {
	store    Store
	provider *provider
	now      func() time.Time
	logger   *slog.Logger
	config   Config
}

// attempt is a sign-in in progress. The browser keeps it in a cookie.
type attempt struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

// New returns a service that keeps its logins in store.
func New(
	config Config, store Store, now func() time.Time, logger *slog.Logger,
) *Service {
	return &Service{
		store: store, provider: newProvider(config, now), now: now,
		logger: logger, config: config,
	}
}

// Register adds the pages of the sign-in to mux.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc(get+startPath, s.start)
	mux.HandleFunc(get+callbackPath, s.callback)
	mux.HandleFunc("POST "+signOutPath, s.signOut)
	mux.Handle(get+signedOutPath, http.RedirectHandler(
		home, http.StatusSeeOther,
	))
}

// User returns who sent the request, or [ErrSignedOut]. A browser sends the
// cookie of its login, and another program an access token of the provider. A
// request with both counts as one of a program.
func (s *Service) User(request *http.Request) (user.User, error) {
	authorization := request.Header.Get("Authorization")
	if authorization == "" {
		return s.browserUser(request)
	}

	scheme, accessToken, _ := strings.Cut(authorization, " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return user.User{}, ErrSignedOut
	}

	found, err := s.provider.bearer(request.Context(), accessToken)
	if errors.Is(err, ErrSignedOut) {
		s.logger.InfoContext(request.Context(), "an access token was refused",
			slog.Any(errorField, err))
	}

	return found, err
}

// browserUser returns the user of the login in the cookie. The provider
// confirms the user every few minutes, so a change of a role reaches an open
// page.
func (s *Service) browserUser(request *http.Request) (user.User, error) {
	cookie, err := request.Cookie(s.cookieName(loginCookie))
	if err != nil {
		return user.User{}, ErrSignedOut
	}

	ctx, key := request.Context(), keyOf(cookie.Value)

	login, err := s.store.Get(ctx, key)
	if err != nil {
		return user.User{}, fmt.Errorf("get the login: %w", err)
	}

	if s.now().Before(login.CheckedUntil) {
		return login.User, nil
	}

	login, err = s.store.Renew(ctx, key, func(login Login) (Login, error) {
		// Another request of the same browser can be first.
		if s.now().Before(login.CheckedUntil) {
			return login, nil
		}

		return s.provider.renew(ctx, login)
	})
	if err != nil {
		return user.User{}, fmt.Errorf("renew the login: %w", err)
	}

	return login.User, nil
}

// start sends the browser to the provider.
func (s *Service) start(writer http.ResponseWriter, request *http.Request) {
	// The browser keeps the cookies of each host name apart, and the provider
	// sends it back to the public one.
	_, host, _ := strings.Cut(s.config.PublicURL, "://")
	if request.Host != host {
		http.Redirect(
			writer, request, s.config.PublicURL+startPath, http.StatusSeeOther,
		)

		return
	}

	found, err := s.provider.endpoints(request.Context())
	if errors.Is(err, errNoProvider) {
		http.Error(writer, noProviderPage, http.StatusServiceUnavailable)

		return
	}

	if err != nil {
		s.fail(writer, request, http.StatusBadGateway, err)

		return
	}

	state, _ := newCookieValue()
	nonce, _ := newCookieValue()
	started := attempt{
		State: state, Nonce: nonce, Verifier: oauth2.GenerateVerifier(),
	}

	value, err := json.Marshal(started)
	if err != nil {
		s.fail(writer, request, http.StatusInternalServerError, err)

		return
	}

	http.SetCookie(writer, s.newCookie(
		attemptCookie, url.QueryEscape(string(value)),
		int(attemptTime.Seconds()),
	))
	http.Redirect(writer, request, found.oauth.AuthCodeURL(
		started.State, oidc.Nonce(started.Nonce),
		oauth2.S256ChallengeOption(started.Verifier),
	), http.StatusSeeOther)
}

// callback receives the browser from the provider, and signs the user in.
func (s *Service) callback(writer http.ResponseWriter, request *http.Request) {
	started, ok := s.attemptOf(request)
	if !ok || request.FormValue("state") != started.State {
		s.fail(writer, request, http.StatusBadRequest, errUnknownAttempt)

		return
	}

	http.SetCookie(writer, s.newCookie(attemptCookie, "", deleteCookie))

	if refusal := request.FormValue(errorField); refusal != "" {
		s.fail(writer, request, http.StatusForbidden, fmt.Errorf(
			"%w: %q", errRefused, refusal,
		))

		return
	}

	login, err := s.provider.exchange(
		request.Context(), request.FormValue("code"), started,
	)
	if err != nil {
		s.fail(writer, request, http.StatusBadGateway, err)

		return
	}

	value, key := newCookieValue()

	err = s.store.Add(request.Context(), key, login)
	if err != nil {
		s.fail(writer, request, http.StatusInternalServerError, err)

		return
	}

	// The provider ends the login, not the cookie.
	http.SetCookie(writer, s.newCookie(loginCookie, value, untilTheEnd))
	http.Redirect(writer, request, home, http.StatusSeeOther)
}

// signOut ends the login here, and returns the page that ends it at the
// provider too. The page goes there itself: a form could not, because the
// content security policy keeps forms on this host.
func (s *Service) signOut(writer http.ResponseWriter, request *http.Request) {
	next := home

	cookie, err := request.Cookie(s.cookieName(loginCookie))
	if err == nil {
		next, err = s.end(request.Context(), keyOf(cookie.Value))
	}

	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		s.fail(writer, request, http.StatusInternalServerError, err)

		return
	}

	http.SetCookie(writer, s.newCookie(loginCookie, "", deleteCookie))
	writer.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(writer).Encode(map[string]string{"next": next})
	if err != nil {
		s.logger.WarnContext(request.Context(), "the browser went away",
			slog.Any(errorField, err))
	}
}

// end deletes the login, and returns where the browser goes next.
func (s *Service) end(ctx context.Context, key Key) (string, error) {
	login, err := s.store.Remove(ctx, key)
	if errors.Is(err, ErrSignedOut) {
		return home, nil
	}

	if err != nil {
		return "", fmt.Errorf("delete the login: %w", err)
	}

	next, err := s.provider.signOutURL(ctx, login)
	if err != nil {
		// The user is signed out here, which is what they asked for.
		s.logger.WarnContext(ctx, "the provider did not sign the user out",
			slog.Any(errorField, err))
	}

	if next == "" {
		next = home
	}

	return next, nil
}

// noProviderPage is for the operator, who sees it after the install.
const noProviderPage = "EVCore has no sign-in provider yet. Install the " +
	"package evcore-zitadel,\nor set EVCORE_OIDC_ISSUER in " +
	"/etc/evcore/evcore.env for a provider of your own."

var (
	errUnknownAttempt = errors.New("no sign-in with this state is in progress")
	errRefused        = errors.New("the provider refused the sign-in")
)

// fail logs err, and shows the user a page without the details.
func (s *Service) fail(
	writer http.ResponseWriter, request *http.Request, status int, err error,
) {
	s.logger.WarnContext(request.Context(), "a sign-in failed",
		slog.Any(errorField, err))
	writer.Header().Set("Cache-Control", "no-store")
	http.Error(
		writer, "The sign-in failed. Open "+s.config.PublicURL+
			" and try again.\nThe log of evcore-csms has the reason.", status,
	)
}

// attemptOf returns the sign-in that the browser started.
func (s *Service) attemptOf(request *http.Request) (attempt, bool) {
	var started attempt

	cookie, err := request.Cookie(s.cookieName(attemptCookie))
	if err != nil {
		return started, false
	}

	value, err := url.QueryUnescape(cookie.Value)
	if err != nil {
		return started, false
	}

	err = json.Unmarshal([]byte(value), &started)

	return started, err == nil && started.State != ""
}

// newCookie returns a cookie that no script and no other site can use.
func (s *Service) newCookie(name, value string, maxAge int) *http.Cookie {
	cookie := new(http.Cookie) //nolint:gosec // it is Secure when there is TLS
	cookie.Name = s.cookieName(name)
	cookie.Value = value
	cookie.Path = home
	cookie.MaxAge = maxAge
	cookie.HttpOnly = true
	// The provider sends the browser back from another site.
	cookie.SameSite = http.SameSiteLaxMode
	cookie.Secure = s.secure()

	return cookie
}

// cookieName returns the full name of a cookie. With the prefix __Host-, a
// browser takes the cookie only from this host and over TLS.
func (s *Service) cookieName(name string) string {
	if s.secure() {
		return "__Host-evcore_" + name
	}

	return "evcore_" + name
}

func (s *Service) secure() bool {
	return strings.HasPrefix(s.config.PublicURL, secureScheme)
}

// addQuery returns address with more query parameters.
func addQuery(address string, more map[string]string) (string, error) {
	parsed, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("read the address of the provider: %w", err)
	}

	query := parsed.Query()
	for name, value := range more {
		query.Set(name, value)
	}

	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}
