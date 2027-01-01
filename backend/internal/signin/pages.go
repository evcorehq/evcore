package signin

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// attempt is a sign-in in progress. The browser keeps it in a cookie.
type attempt struct {
	State    string `json:"state"`
	Nonce    string `json:"nonce"`
	Verifier string `json:"verifier"`
}

// pages are what the browser opens to sign in at the provider.
type pages struct {
	service  *Service
	provider *provider
}

// register adds the pages to mux.
func (p *provider) register(mux *http.ServeMux, service *Service) {
	served := &pages{service: service, provider: p}

	mux.HandleFunc(get+startPath, served.start)
	mux.HandleFunc(get+callbackPath, served.callback)
	mux.Handle(get+signedOutPath, http.RedirectHandler(
		home, http.StatusSeeOther,
	))
}

var (
	errUnknownAttempt = errors.New("no sign-in with this state is in progress")
	errRefused        = errors.New("the provider refused the sign-in")
)

// start sends the browser to the provider.
func (p *pages) start(writer http.ResponseWriter, request *http.Request) {
	// The browser keeps the cookies of each host name apart, and the provider
	// sends it back to the public one.
	_, host, _ := strings.Cut(p.service.publicURL, "://")
	if request.Host != host {
		http.Redirect(
			writer, request, p.service.publicURL+startPath, http.StatusSeeOther,
		)

		return
	}

	found, err := p.provider.endpoints(request.Context())
	if err != nil {
		p.service.fail(writer, request, http.StatusBadGateway, err)

		return
	}

	state, _ := newCookieValue()
	nonce, _ := newCookieValue()
	started := attempt{
		State: state, Nonce: nonce, Verifier: oauth2.GenerateVerifier(),
	}

	value, err := json.Marshal(started)
	if err != nil {
		p.service.fail(writer, request, http.StatusInternalServerError, err)

		return
	}

	http.SetCookie(writer, p.service.newCookie(
		attemptCookie, url.QueryEscape(string(value)),
		int(attemptTime.Seconds()),
	))
	http.Redirect(writer, request, found.oauth.AuthCodeURL(
		started.State, oidc.Nonce(started.Nonce),
		oauth2.S256ChallengeOption(started.Verifier),
	), http.StatusSeeOther)
}

// callback receives the browser from the provider, and signs the user in.
func (p *pages) callback(writer http.ResponseWriter, request *http.Request) {
	started, ok := p.attemptOf(request)
	if !ok || request.FormValue("state") != started.State {
		p.service.fail(
			writer, request, http.StatusBadRequest, errUnknownAttempt,
		)

		return
	}

	http.SetCookie(writer, p.service.newCookie(attemptCookie, "", deleteCookie))

	if refusal := request.FormValue(errorField); refusal != "" {
		p.service.fail(writer, request, http.StatusForbidden, fmt.Errorf(
			"%w: %q", errRefused, refusal,
		))

		return
	}

	login, err := p.provider.exchange(
		request.Context(), request.FormValue("code"), started,
	)
	if err != nil {
		p.service.fail(writer, request, http.StatusBadGateway, err)

		return
	}

	err = p.service.open(writer, request, login)
	if err != nil {
		p.service.fail(writer, request, http.StatusInternalServerError, err)

		return
	}

	http.Redirect(writer, request, home, http.StatusSeeOther)
}

// attemptOf returns the sign-in that the browser started.
func (p *pages) attemptOf(request *http.Request) (attempt, bool) {
	var started attempt

	cookie, err := request.Cookie(p.service.cookieName(attemptCookie))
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
