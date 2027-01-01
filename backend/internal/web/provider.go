package web

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"slices"
	"strings"
)

// Provider is what the web site has to do for the sign-in provider.
type Provider struct {
	// UsersURL is the page of the provider that manages the users. It is
	// empty when nobody told EVCore.
	UsersURL string
	// Address is the host and the port of a provider on this host. EVCore
	// forwards its pages, so the browser needs one address only. It is empty
	// for a provider that the browser reaches on its own.
	Address string
	// Paths are the starts of the paths that go to Address.
	Paths []string
}

// forward sends the requests for the provider to its address, and the other
// ones to next.
func (p Provider) forward(next http.Handler) http.Handler {
	if p.Address == "" {
		return next
	}

	proxy := new(httputil.ReverseProxy)
	proxy.Rewrite = func(request *httputil.ProxyRequest) {
		target := new(url.URL)
		target.Scheme = "http"
		target.Host = p.Address
		request.SetURL(target)
		request.SetXForwarded()
		// The provider knows itself by the address in the browser.
		request.Out.Host = request.In.Host
	}
	proxy.ErrorHandler = func(
		writer http.ResponseWriter, _ *http.Request, _ error,
	) {
		http.Error(
			writer, "The sign-in service does not answer. After a start it "+
				"needs some seconds.\nIts log has the reason.",
			http.StatusBadGateway,
		)
	}

	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		if p.has(request.URL.Path) {
			proxy.ServeHTTP(writer, request)

			return
		}

		next.ServeHTTP(writer, request)
	})
}

// has reports whether the provider answers a path. It does not for one with
// dots, which could lead to another page.
func (p Provider) has(asked string) bool {
	return strings.TrimSuffix(asked, root) == path.Clean(asked) &&
		slices.ContainsFunc(p.Paths, func(start string) bool {
			return strings.HasPrefix(asked, start)
		})
}
