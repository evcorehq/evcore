// Package web answers the browser: the files of the frontend, the JSON API,
// the sign-in and the Keycloak of the package.
//
// Everything has one address, so the browser needs no other host and the site
// needs no Node. The files of the frontend are static: the program serves them
// from its own folder, and the site gets its data from the API.
package web

import (
	"io/fs"
	"net/http"
	"strings"
)

const (
	// immutableFolder holds the files that have a hash of their content in
	// the name.
	immutableFolder = "/_app/immutable/"
	cacheControl    = "Cache-Control"
	alwaysAsk       = "no-cache"
	root            = "/"
	// pageType ends the name of the file of a page.
	pageType = ".html"
)

// SignIn says who sends a request, and has the pages to sign in and out.
type SignIn interface {
	Users
	Register(mux *http.ServeMux)
}

// NewHandler answers the browser. files has index.html as the first page.
// api answers the paths under /api/v1. keycloak is the address of the Keycloak
// of the package, or empty when another provider signs the users in.
func NewHandler(
	files fs.FS, signIn SignIn, api http.Handler, keycloak string,
) http.Handler {
	own := http.NewServeMux()
	own.Handle(root, newFiles(files))
	own.Handle("/api/v1/", api)
	signIn.Register(own)

	mux := http.NewServeMux()

	if keycloak != "" {
		registerKeycloak(mux, keycloak)
	}

	own.Handle("GET /api/me", newMe(signIn, keycloak))
	// A page of another site cannot make a change with the login of the user.
	mux.Handle(root, http.NewCrossOriginProtection().Handler(own))

	return mux
}

// newFiles serves the files of the frontend.
func newFiles(files fs.FS) http.Handler {
	server := http.FileServerFS(files)

	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		if request.Method != http.MethodGet &&
			request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			writer.WriteHeader(http.StatusMethodNotAllowed)

			return
		}

		path := request.URL.Path

		switch {
		case path == root:
			setHeaders(writer.Header(), alwaysAsk)
			http.ServeFileFS(writer, request, files, "index.html")
		// The file server lists the files of a folder.
		case strings.HasSuffix(path, root):
			http.NotFound(writer, request)
		case strings.HasPrefix(path, immutableFolder):
			setHeaders(writer.Header(), "public, max-age=31536000, immutable")
			server.ServeHTTP(writer, request)
		case hasPage(files, path):
			setHeaders(writer.Header(), alwaysAsk)

			page := request.Clone(request.Context())
			page.URL.Path += pageType
			server.ServeHTTP(writer, page)
		default:
			setHeaders(writer.Header(), alwaysAsk)
			server.ServeHTTP(writer, request)
		}
	})
}

// hasPage reports whether path is a page without the end of its file name, such
// as /sites for sites.html.
func hasPage(files fs.FS, path string) bool {
	_, err := fs.Stat(files, strings.TrimPrefix(path, root)+pageType)

	return err == nil
}

// setHeaders sets what the browser may do with a file. The policy for scripts
// is in the page itself, because the build knows their hashes. A page cannot
// say there who may frame it.
func setHeaders(header http.Header, cache string) {
	header.Set(cacheControl, cache)
	header.Set("Content-Security-Policy", "frame-ancestors 'none'")
	header.Set("Referrer-Policy", "same-origin")
	header.Set("X-Content-Type-Options", "nosniff")
}
