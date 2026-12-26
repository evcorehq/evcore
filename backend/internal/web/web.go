// Package web serves the static files of the frontend.
package web

import (
	"io/fs"
	"net/http"
	"strings"
)

// immutableFolder holds the files that have a hash of their content in the
// name.
const immutableFolder = "/_app/immutable/"

// NewHandler serves files, with index.html as the first page.
func NewHandler(files fs.FS) http.Handler {
	mux := http.NewServeMux()
	server := http.FileServerFS(files)

	mux.HandleFunc("GET /{$}", func(
		writer http.ResponseWriter, request *http.Request,
	) {
		setHeaders(writer.Header(), "no-cache")
		http.ServeFileFS(writer, request, files, "index.html")
	})

	mux.HandleFunc("GET /", func(
		writer http.ResponseWriter, request *http.Request,
	) {
		// The file server lists the files of a folder.
		if strings.HasSuffix(request.URL.Path, "/") {
			http.NotFound(writer, request)

			return
		}

		cache := "no-cache"
		if strings.HasPrefix(request.URL.Path, immutableFolder) {
			cache = "public, max-age=31536000, immutable"
		}

		setHeaders(writer.Header(), cache)
		server.ServeHTTP(writer, request)
	})

	return mux
}

// setHeaders sets what the browser may do with a file. The policy for scripts
// is in the page itself, because the build knows their hashes. A page cannot
// say there who may frame it.
func setHeaders(header http.Header, cache string) {
	header.Set("Cache-Control", cache)
	header.Set("Content-Security-Policy", "frame-ancestors 'none'")
	header.Set("Referrer-Policy", "same-origin")
	header.Set("X-Content-Type-Options", "nosniff")
}
