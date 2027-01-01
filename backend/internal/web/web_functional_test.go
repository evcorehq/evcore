//go:build !unit && !integration

package web_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/evcore/backend/internal/web"
)

const (
	root       = "/"
	page       = "<h1>EVCore</h1>"
	sites      = "<h1>Sites</h1>"
	script     = "export {}"
	scriptFile = "_app/immutable/start.js"
)

var errAway = errors.New("the provider is away")

// visitor is who sends the requests.
type visitor struct {
	err  error
	user user.User
}

func newVisitor(err error, roles ...string) visitor {
	return visitor{
		user: user.User{
			Subject: "", Name: "ana", Roles: roles,
			Granted: user.Held(user.BuiltInRoles(), roles),
		},
		err: err,
	}
}

func (v visitor) User(*http.Request) (user.User, error) {
	return v.user, v.err
}

func (visitor) Register(*http.ServeMux) {}

// get returns the answer of the handler on a small site.
func get(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	files := fstest.MapFS{}

	for name, content := range map[string]string{
		"index.html": page, scriptFile: script, "sites.html": sites,
	} {
		file := new(fstest.MapFile)
		file.Data = []byte(content)
		files[name] = file
	}

	recorder := httptest.NewRecorder()
	web.NewHandler(
		files, newVisitor(nil), http.NotFoundHandler(), true,
	).ServeHTTP(
		recorder, httptest.NewRequestWithContext(
			t.Context(), method, path, http.NoBody,
		),
	)

	return recorder
}

func TestNewHandler_ServesTheFiles(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ path, body, cache string }{
		{path: root, body: page, cache: "no-cache"},
		{path: "/sites", body: sites, cache: "no-cache"},
		{
			path: root + scriptFile, body: script,
			cache: "public, max-age=31536000, immutable",
		},
	} {
		answer := get(t, http.MethodGet, test.path)
		if answer.Code != http.StatusOK || answer.Body.String() != test.body {
			t.Errorf("%s: %d %q", test.path, answer.Code, answer.Body)
		}

		if got := answer.Header().Get("Cache-Control"); got != test.cache {
			t.Errorf("%s: cache = %q, want %q", test.path, got, test.cache)
		}
	}
}

func TestNewHandler_SetsTheSecurityHeaders(t *testing.T) {
	t.Parallel()

	header := get(t, http.MethodGet, root).Header()

	for name, want := range map[string]string{
		"Content-Security-Policy": "frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
	} {
		if got := header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

func TestNewHandler_Refuses(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, method, path string
		want               int
	}{
		{"an unknown path", http.MethodGet, "/no", http.StatusNotFound},
		{"the list of a folder", http.MethodGet, "/_app/", http.StatusNotFound},
		{"a page as a folder", http.MethodGet, "/sites/", http.StatusNotFound},
		{"a change", http.MethodPost, root, http.StatusMethodNotAllowed},
	} {
		if got := get(t, test.method, test.path).Code; got != test.want {
			t.Errorf("%s: status = %d, want %d", test.name, got, test.want)
		}
	}
}

func TestNewHandler_SaysWhoIsSignedIn(t *testing.T) {
	t.Parallel()

	const viewer = `{"user":{"name":"ana","grants":[{"permissions":[` +
		`"stations.read","sites.read","tokens.read","sessions.read",` +
		`"audit.read"],"sites":[],"everySite":true}]},"managesUsers":`

	for name, test := range map[string]struct {
		visitor visitor
		body    string
		status  int
		manages bool
	}{
		"a user without a role": {
			visitor: newVisitor(nil, "offline_access"), manages: true,
			status: http.StatusOK,
			body: `{"user":{"name":"ana","grants":[]},` +
				`"managesUsers":true}`,
		},
		"a user of another provider": {
			visitor: newVisitor(nil, user.RoleViewer), manages: false,
			status: http.StatusOK, body: viewer + `false}`,
		},
		"a viewer": {
			visitor: newVisitor(nil, user.RoleViewer), manages: true,
			status: http.StatusOK, body: viewer + `true}`,
		},
		"nobody": {
			visitor: newVisitor(signin.ErrSignedOut), manages: true,
			status: http.StatusOK,
			body:   `{"user":null,"managesUsers":true}`,
		},
		"a failure": {
			visitor: newVisitor(errAway), manages: true,
			status: http.StatusServiceUnavailable, body: "",
		},
	} {
		recorder := httptest.NewRecorder()
		web.NewHandler(
			fstest.MapFS{}, test.visitor, http.NotFoundHandler(),
			test.manages,
		).ServeHTTP(
			recorder, httptest.NewRequestWithContext(
				t.Context(), http.MethodGet, "/api/me", http.NoBody,
			),
		)

		body := strings.TrimSpace(recorder.Body.String())
		if recorder.Code != test.status || body != test.body {
			t.Errorf("%s: %d %s", name, recorder.Code, body)
		}
	}
}

// A page of another site cannot sign a user out.
func TestNewHandler_RefusesAnotherSite(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequestWithContext(
		t.Context(), http.MethodPost, "/auth/csms/sign-out", http.NoBody,
	)
	request.Header.Set("Sec-Fetch-Site", "cross-site")

	recorder := httptest.NewRecorder()
	web.NewHandler(
		fstest.MapFS{}, newVisitor(nil),
		http.NotFoundHandler(), true,
	).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Errorf("status = %d", recorder.Code)
	}
}
