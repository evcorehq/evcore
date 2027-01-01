//go:build !unit && !functional

package signin_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/testcontainers/testcontainers-go"
)

// What every provider of these tests has: a person with the role operator, a
// program with the same role, and the CSMS as a client.
const (
	person         = "ana"
	personPassword = "Long-Passw0rd-1"
	program        = "billing"
	homePage       = "/"
	// confirmed is longer than a login is good without the provider.
	confirmed = 6 * time.Minute
	// startLimit bounds the start of a container.
	startLimit = 3 * time.Minute
	noHits     = 0
)

// realProvider is an OpenID Connect provider, in a container or as a service.
type realProvider interface {
	// config returns the settings of a CSMS at address. It adds the CSMS to
	// the provider.
	config(t *testing.T, address string) signin.Config
	// setRole replaces the role of the person.
	setRole(t *testing.T, role string)
	// block disables the person.
	block(t *testing.T)
	// programToken returns an access token of the program for the API.
	programToken(t *testing.T) string
}

func TestService_WithZitadel(t *testing.T) {
	t.Parallel()
	testProvider(t, startZitadel(t))
}

func TestService_WithKeycloak(t *testing.T) {
	t.Parallel()
	testProvider(t, startKeycloak(t))
}

// testProvider proves that an operator can use the provider for EVCore. The
// steps are in the order of a day of one user.
func testProvider(t *testing.T, provider realProvider) {
	t.Helper()

	client := newVisitor(t, provider)

	client.signIn()
	client.wantRole(user.RoleOperator)

	client.signOut()
	client.wantSignedOut()

	// The provider asks for the password again, so it knows of the sign-out.
	client.signIn()

	provider.setRole(t, user.RoleViewer)
	client.wait()
	client.wantRole(user.RoleViewer)

	client.wantProgram(provider.programToken(t))

	// The browser sees the ID token at a sign-out.
	for _, login := range client.store.Kept {
		_, err := client.bearer(login.IDToken)
		if !errors.Is(err, signin.ErrSignedOut) {
			t.Errorf("with an ID token: error = %v, want ErrSignedOut", err)
		}
	}

	provider.block(t)
	client.wait()
	client.wantSignedOut()
}

// visitor is a person with a browser, at a CSMS of their own.
type visitor struct {
	t       *testing.T
	store   *testutil.Logins
	service *signin.Service
	client  *http.Client
	jar     cookieJar
	address string
	// later is how far the clock of the CSMS is ahead.
	later atomic.Int64
}

func newVisitor(t *testing.T, provider realProvider) *visitor {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(http.ResponseWriter, *http.Request) {})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	guest := new(visitor)
	guest.t = t
	guest.address = server.URL
	guest.store = testutil.NewLogins()
	guest.jar = cookieJar{}
	guest.client = server.Client()
	guest.client.Jar = guest.jar
	guest.service = signin.New(
		provider.config(t, server.URL), guest.store,
		func() time.Time {
			return time.Now().Add(time.Duration(guest.later.Load()))
		},
		slog.New(slog.NewTextHandler(t.Output(), nil)),
	)
	guest.service.Register(mux)

	return guest
}

// wait lets the time pass until the provider has to confirm the login.
func (v *visitor) wait() { v.later.Add(int64(confirmed)) }

// signIn fills in the pages of the provider until the CSMS is back.
func (v *visitor) signIn() {
	v.t.Helper()

	const mostPages = 5

	where, page := v.open(
		http.MethodGet, v.address+"/auth/csms/sign-in", nil,
	)
	if v.isHome(where) {
		v.t.Fatal("the provider did not ask who it is")
	}

	for range mostPages {
		action, form := readForm(v.t, page)

		next, err := where.Parse(action)
		if err != nil {
			v.t.Fatal(err)
		}

		where, page = v.open(http.MethodPost, next.String(), form)
		if v.isHome(where) {
			return
		}
	}

	v.t.Fatalf("the sign-in does not end: %v: %s", where, page)
}

// signOut follows the page to the provider and back.
func (v *visitor) signOut() {
	v.t.Helper()

	_, page := v.open(
		http.MethodPost, v.address+"/auth/csms/sign-out", url.Values{},
	)

	var answer struct {
		Next string `json:"next"`
	}

	err := json.Unmarshal([]byte(page), &answer)
	if err != nil {
		v.t.Fatal(err)
	}

	where, page := v.open(http.MethodGet, answer.Next, nil)
	if !v.isHome(where) {
		v.t.Fatalf("the sign-out ends at %v: %s", where, page)
	}
}

func (v *visitor) isHome(where *url.URL) bool {
	return "http://"+where.Host == v.address && where.Path == homePage
}

// open returns a page and its address, after every redirect.
func (v *visitor) open(
	method, address string, form url.Values,
) (*url.URL, string) {
	v.t.Helper()

	request, err := http.NewRequestWithContext(
		v.t.Context(), method, address, strings.NewReader(form.Encode()),
	)
	if err != nil {
		v.t.Fatal(err)
	}

	request.Header.Set(contentType, formType)

	return send(v.t, v.client, request)
}

// whoami returns who the CSMS thinks that the browser is.
func (v *visitor) whoami(authorization string) (user.User, error) {
	request := httptest.NewRequestWithContext(
		v.t.Context(), http.MethodGet, v.address+"/api/me", http.NoBody,
	)
	for _, cookie := range v.jar.Cookies(nil) {
		request.AddCookie(cookie)
	}

	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	return v.service.User(request) //nolint:wrapcheck // the test reads it
}

func (v *visitor) bearer(token string) (user.User, error) {
	return v.whoami("Bearer " + token)
}

// wantRole checks that the user has this role of EVCore, and no other. The
// provider can have roles of its own.
func (v *visitor) wantRole(role string) {
	v.t.Helper()

	got, err := v.whoami("")
	if err != nil || got.Name != person || !slices.Contains(got.Roles, role) {
		v.t.Errorf("user = %+v, %v; want the role %s", got, err, role)
	}

	for _, other := range []string{
		user.RoleAdmin, user.RoleOperator, user.RoleViewer,
	} {
		if other != role && slices.Contains(got.Roles, other) {
			v.t.Errorf("user = %+v; do not want the role %s", got, other)
		}
	}
}

func (v *visitor) wantSignedOut() {
	v.t.Helper()

	got, err := v.whoami("")
	if !errors.Is(err, signin.ErrSignedOut) {
		v.t.Errorf("user = %+v, %v; want ErrSignedOut", got, err)
	}
}

func (v *visitor) wantProgram(token string) {
	v.t.Helper()

	got, err := v.bearer(token)
	if err != nil || !slices.Contains(got.Roles, user.RoleOperator) {
		v.t.Errorf("program = %+v, %v; want the role operator", got, err)
	}
}

// cookieJar sends every cookie back. The one of the standard library keeps the
// Secure cookies of Keycloak for https, also on localhost, where a browser
// does not.
type cookieJar map[string]*http.Cookie

// SetCookies implements [http.CookieJar].
func (j cookieJar) SetCookies(_ *url.URL, cookies []*http.Cookie) {
	for _, cookie := range cookies {
		j[cookie.Name] = cookie
		if cookie.Value == "" || cookie.MaxAge < noHits {
			delete(j, cookie.Name)
		}
	}
}

// Cookies implements [http.CookieJar].
func (j cookieJar) Cookies(*url.URL) []*http.Cookie {
	cookies := make([]*http.Cookie, noHits, len(j))
	for _, cookie := range j {
		cookies = append(cookies, cookie)
	}

	return cookies
}

var (
	formTag    = regexp.MustCompile(`(?s)<form[^>]*>`)
	actionText = regexp.MustCompile(`\saction="([^"]*)"`)
	inputTag   = regexp.MustCompile(`(?s)<input[^>]*>`)
	// chosenTag is the first user in the list that Zitadel shows after a
	// sign-out.
	chosenTag = regexp.MustCompile(
		`(?s)<button[^>]* name="userID" value="([^"]*)"`,
	)
	// buttonTag is the first button that Auth0 wants to know of.
	buttonTag = regexp.MustCompile(`(?s)<button[^>]*\sname="action"[^>]*>`)
	nameText  = regexp.MustCompile(`\sname="([^"]*)"`)
	valueText = regexp.MustCompile(`\svalue="([^"]*)"`)
)

// readForm returns where the first form of a page goes, and its fields with the
// name and the password of the person.
func readForm(t *testing.T, page string) (string, url.Values) {
	t.Helper()

	// A form without an action goes to the address of its page.
	formText := formTag.FindString(page)
	if formText == "" {
		t.Fatalf("no form in the page: %s", page)
	}

	// Auth0 has one more form for each other way to sign in, such as Google.
	_, page, _ = strings.Cut(page, formText)
	page, _, _ = strings.Cut(page, "</form>")

	const every = -1

	form := url.Values{}
	if chosen := attribute(chosenTag, page); chosen != "" {
		form.Set("userID", chosen)
	}

	if button := buttonTag.FindString(page); button != "" {
		form.Set("action", attribute(valueText, button))
	}

	for _, input := range inputTag.FindAllString(page, every) {
		name, value := attribute(nameText, input), attribute(valueText, input)

		switch name {
		case "":
			continue
		case usernameField, "loginName":
			value = person
		case passwordField:
			value = personPassword
		default:
		}

		form.Set(name, value)
	}

	return attribute(actionText, formText), form
}

// attribute returns what the group of pattern finds in text, or nothing.
func attribute(pattern *regexp.Regexp, text string) string {
	const (
		group         = 1
		wholeAndGroup = 2
	)

	found := pattern.FindStringSubmatch(text)
	if len(found) != wholeAndGroup {
		return ""
	}

	return html.UnescapeString(found[group])
}

const (
	formType = "application/x-www-form-urlencoded"
	jsonType = "application/json"

	contentType       = "Content-Type"
	nameField         = "name"
	clientField       = "client_id"
	usernameField     = "username"
	passwordField     = "password"
	grantType         = "grant_type"
	clientCredentials = "client_credentials"
)

// send returns the page that answers request, and its address.
func send(
	t *testing.T, client *http.Client, request *http.Request,
) (*url.URL, string) {
	t.Helper()

	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}

	defer response.Body.Close() //nolint:errcheck // it was only read

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	if response.StatusCode >= http.StatusBadRequest {
		t.Fatalf(
			"%s %s: %s: %s", request.Method, request.URL, response.Status, body,
		)
	}

	return response.Request.URL, string(body)
}

// console is the administration of a provider, as JSON over HTTP.
type console struct {
	address string
	token   string
}

// call sends body, and reads the answer into answer.
func (c console) call(
	t *testing.T, method, path, body string, answer any,
) {
	t.Helper()

	request, err := http.NewRequestWithContext(
		t.Context(), method, c.address+path, strings.NewReader(body),
	)
	if err != nil {
		t.Fatal(err)
	}

	request.Header.Set(contentType, jsonType)
	request.Header.Set("Authorization", "Bearer "+c.token)

	_, page := send(t, http.DefaultClient, request)

	if answer == nil {
		return
	}

	err = json.Unmarshal([]byte(page), answer)
	if err != nil {
		t.Fatal(err)
	}
}

// grant returns an access token for a form.
func grant(
	t *testing.T, address, clientName, clientSecret string, form url.Values,
) string {
	t.Helper()

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, address, strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}

	request.Header.Set(contentType, formType)

	if clientSecret != "" {
		request.SetBasicAuth(clientName, clientSecret)
	}

	_, page := send(t, http.DefaultClient, request)

	//nolint:tagliatelle // the name in the standard
	var answer struct {
		AccessToken string `json:"access_token"`
	}

	err = json.Unmarshal([]byte(page), &answer)
	if err != nil {
		t.Fatal(err)
	}

	return answer.AccessToken
}

// gate has an address before its container runs, because a provider has to know
// its own.
type gate struct {
	server *httptest.Server
	target atomic.Pointer[url.URL]
}

func newGate(t *testing.T) *gate {
	t.Helper()

	opened := new(gate)
	proxy := new(httputil.ReverseProxy)
	proxy.Rewrite = func(request *httputil.ProxyRequest) {
		request.SetURL(opened.target.Load())
		request.Out.Host = request.In.Host
	}
	opened.server = httptest.NewServer(proxy)
	t.Cleanup(opened.server.Close)

	return opened
}

// port returns the port of the gate.
func (g *gate) port() string {
	address, err := url.Parse(g.server.URL)
	if err != nil {
		panic(err)
	}

	return address.Port()
}

// address returns the gate with a name, because Zitadel has no number as its
// domain.
func (g *gate) address() string {
	return "http://localhost:" + g.port()
}

// open sends the calls to the first port of a container.
func (g *gate) open(t *testing.T, container *testcontainers.DockerContainer) {
	t.Helper()

	endpoint, err := container.Endpoint(t.Context(), "http")
	if err != nil {
		t.Fatal(err)
	}

	target, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}

	g.target.Store(target)
}

// needDocker skips the test without Docker, unless TESTDB_REQUIRE_DOCKER is 1,
// as testdb does.
func needDocker(t *testing.T) {
	t.Helper()

	if os.Getenv("TESTDB_REQUIRE_DOCKER") != "1" {
		testcontainers.SkipIfProviderIsNotHealthy(t)
	}
}

// start runs a container until the test ends.
func start(
	t *testing.T, image string, options ...testcontainers.ContainerCustomizer,
) *testcontainers.DockerContainer {
	t.Helper()
	needDocker(t)

	container, err := testcontainers.Run(t.Context(), image, options...)
	testcontainers.CleanupContainer(t, container)

	if err != nil {
		t.Fatal(fmt.Errorf("start %s: %w", image, err))
	}

	return container
}
