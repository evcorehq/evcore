// Package signin signs users in. A [Service] serves the calls and pages to sign
// in and out, and says who sent a request. It gives the browser only a random
// cookie, and keeps a [Login] for it.
//
// EVCore signs the users in itself, with the passwords of its [Accounts], or
// an OpenID Connect provider does. Either one confirms the user of a login
// again from time to time, so a user that is blocked there loses the access
// here too.
//
// Another program sends a token instead of a cookie: see [NewToken]. With a
// provider, it can also send an access token of the provider.
package signin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// The calls and pages of the sign-in.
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
	// Issuer is the address of the OpenID Connect provider. It is empty when
	// EVCore signs the users in itself: then the other fields are not used.
	Issuer       string
	ClientID     string
	ClientSecret string
	// APIAudience is the audience of the access tokens that other programs
	// send. It must not be ClientID: the ID tokens have that one, and they
	// pass through the browser.
	APIAudience string
}

// Stores keep what the sign-in needs.
type Stores struct {
	Logins   Store
	Accounts Accounts
	Programs Programs
}

// Service signs users in and out. Build it with [New]. It is safe for
// concurrent use.
type Service struct {
	store    Store
	programs Programs
	source   source
	now      func() time.Time
	logger   *slog.Logger
	// publicURL is the one of [Config].
	publicURL string
}

// source is who knows the users: the accounts of EVCore, or a provider.
type source interface {
	// register adds the calls and pages that start a login.
	register(mux *http.ServeMux, service *Service)
	// renew confirms the user of login. It returns [ErrSignedOut] when the
	// user has to sign in again.
	renew(ctx context.Context, login Login) (Login, error)
	// bearer returns the user of an access token, or [ErrSignedOut].
	bearer(ctx context.Context, accessToken string) (user.User, error)
	// signOutURL returns the page that signs the user out there, if any.
	signOutURL(ctx context.Context, login Login) (string, error)
}

// New returns a service that keeps its data in stores.
func New(
	config Config, stores Stores, now func() time.Time, logger *slog.Logger,
) *Service {
	var from source = newLocal(stores.Accounts, now)
	if config.Issuer != "" {
		from = newProvider(config)
	}

	return &Service{
		store: stores.Logins, programs: stores.Programs, source: from,
		now: now, logger: logger, publicURL: config.PublicURL,
	}
}

// Register adds the calls and pages of the sign-in to mux.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST "+signOutPath, s.signOut)
	s.source.register(mux, s)
}

// User returns who sent the request, or [ErrSignedOut]. A browser sends the
// cookie of its login, and another program a token. A request with both counts
// as one of a program.
func (s *Service) User(request *http.Request) (user.User, error) {
	authorization := request.Header.Get("Authorization")
	if authorization == "" {
		return s.browserUser(request)
	}

	scheme, accessToken, _ := strings.Cut(authorization, " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return user.User{}, ErrSignedOut
	}

	found, err := s.programUser(request.Context(), accessToken)
	if errors.Is(err, ErrSignedOut) {
		s.logger.InfoContext(request.Context(), "an access token was refused",
			slog.Any(errorField, err))
	}

	return found, err
}

// programUser returns the program that has the token.
func (s *Service) programUser(
	ctx context.Context, accessToken string,
) (user.User, error) {
	if !strings.HasPrefix(accessToken, tokenPrefix) {
		return s.source.bearer(ctx, accessToken)
	}

	//nolint:wrapcheck // it says enough
	return s.programs.User(ctx, keyOf(accessToken))
}

// browserUser returns the user of the login in the cookie. The source confirms
// the user every few minutes, so a change of a role reaches an open page.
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

		return s.source.renew(ctx, login)
	})
	if err != nil {
		return user.User{}, fmt.Errorf("renew the login: %w", err)
	}

	return login.User, nil
}

// open gives the browser a login.
func (s *Service) open(
	writer http.ResponseWriter, request *http.Request, login Login,
) error {
	value, key := newCookieValue()

	err := s.store.Add(request.Context(), key, login)
	if err != nil {
		return fmt.Errorf("add the login: %w", err)
	}

	// The login ends in the database, not the cookie.
	http.SetCookie(writer, s.newCookie(loginCookie, value, untilTheEnd))

	return nil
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

	next, err := s.source.signOutURL(ctx, login)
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

// fail logs err, and shows the user a page without the details.
func (s *Service) fail(
	writer http.ResponseWriter, request *http.Request, status int, err error,
) {
	s.logger.WarnContext(request.Context(), "a sign-in failed",
		slog.Any(errorField, err))
	writer.Header().Set("Cache-Control", "no-store")
	http.Error(
		writer, "The sign-in failed. Open "+s.publicURL+
			" and try again.\nThe log of evcore-csms has the reason.", status,
	)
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
	return strings.HasPrefix(s.publicURL, secureScheme)
}
