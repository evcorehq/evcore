//go:build !unit && !integration

package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/evcorehq/evcore/backend/internal/web"
)

const (
	root       = "/"
	page       = "<h1>EVCore</h1>"
	script     = "export {}"
	scriptFile = "_app/immutable/start.js"
)

// get returns the answer of the handler on a small site.
func get(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	files := fstest.MapFS{}

	for name, content := range map[string]string{
		"index.html": page, scriptFile: script,
	} {
		file := new(fstest.MapFile)
		file.Data = []byte(content)
		files[name] = file
	}

	recorder := httptest.NewRecorder()
	web.NewHandler(files).ServeHTTP(recorder, httptest.NewRequestWithContext(
		t.Context(), method, path, http.NoBody,
	))

	return recorder
}

func TestNewHandler_ServesTheFiles(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ path, body, cache string }{
		{path: root, body: page, cache: "no-cache"},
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
		{"a change", http.MethodPost, root, http.StatusMethodNotAllowed},
	} {
		if got := get(t, test.method, test.path).Code; got != test.want {
			t.Errorf("%s: status = %d, want %d", test.name, got, test.want)
		}
	}
}
