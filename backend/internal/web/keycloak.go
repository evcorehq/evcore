package web

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// keycloakConsole is where an administrator of Keycloak manages the programs
// and the sign-in.
const keycloakConsole = "/auth/admin/evcore/console/"

// keycloakPaths are the parts of Keycloak that a browser needs: the pages and
// the administration of the realm evcore. The realm master stays on the host.
func keycloakPaths() []string {
	return []string{
		"/auth/realms/evcore/",
		"/auth/resources/",
		"/auth/admin/evcore/",
		"/auth/admin/realms",
		"/auth/admin/realms/evcore",
		"/auth/admin/realms/evcore/",
		"/auth/admin/serverinfo",
	}
}

// registerKeycloak forwards the pages of Keycloak to its address on this
// host, so the browser needs one address only.
func registerKeycloak(mux *http.ServeMux, address string) {
	proxy := new(httputil.ReverseProxy)
	proxy.Rewrite = func(request *httputil.ProxyRequest) {
		target := new(url.URL)
		target.Scheme = "http"
		target.Host = address
		request.SetURL(target)
		request.SetXForwarded()
	}
	proxy.ErrorHandler = func(
		writer http.ResponseWriter, _ *http.Request, _ error,
	) {
		http.Error(
			writer, "Keycloak does not answer. After a start it needs some "+
				"seconds.\nThe log of evcore-keycloak has the reason.",
			http.StatusBadGateway,
		)
	}

	for _, path := range keycloakPaths() {
		mux.Handle(path, proxy)
	}
}
