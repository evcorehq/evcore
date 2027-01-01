//go:build !unit && !integration

package main

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/signin"
)

const (
	secret   = "secret"
	provider = "https://id.example"
	certName = "CERTIFICATE"
	keyName  = "PRIVATE KEY"
)

// environment returns a function that reads values.
func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestReadSignIn(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		values map[string]string
		want   signin.Config
	}{
		"the Keycloak of the package": {
			values: map[string]string{
				envPublicURL: "https://csms.example", envClientSecret: secret,
			},
			want: signin.Config{
				PublicURL:    "https://csms.example",
				Issuer:       "https://csms.example/auth/realms/evcore",
				DiscoveryURL: "http://127.0.0.1:8083/auth/realms/evcore",
				ClientID:     defaultClientID, ClientSecret: secret,
				APIAudience: defaultAPIAudience, RolesClaim: "", Scopes: "",
			},
		},
		"another provider": {
			values: map[string]string{
				envIssuer: provider, envClientID: "evcore",
				envClientSecret: secret, envAPIAudience: "evcore-api",
				envRolesClaim: "groups", envScopes: "openid offline_access",
			},
			want: signin.Config{
				PublicURL: defaultPublicURL, Issuer: provider,
				DiscoveryURL: provider, ClientID: "evcore",
				ClientSecret: secret, APIAudience: "evcore-api",
				RolesClaim: "groups", Scopes: "openid offline_access",
			},
		},
	} {
		got, err := readSignIn(environment(test.values))
		if err != nil || got != test.want {
			t.Errorf("%s: %+v, %v; want %+v", name, got, err, test.want)
		}
	}
}

func TestReadSignIn_Refuses(t *testing.T) {
	t.Parallel()

	for _, public := range []string{
		"csms.example", "ftp://csms.example", "https://", "https://a.example/",
		"https://a.example/csms", "https://ana@a.example", "://",
	} {
		_, err := readSignIn(environment(map[string]string{
			envPublicURL: public, envClientSecret: secret,
		}))
		if err == nil || !strings.Contains(err.Error(), envPublicURL) {
			t.Errorf("%q: error = %v", public, err)
		}
	}

	_, err := readSignIn(environment(nil))
	if !errors.Is(err, errRequired) {
		t.Errorf("without a secret: error = %v", err)
	}

	// An ID token must not open the API.
	_, err = readSignIn(environment(map[string]string{
		envClientSecret: secret, envAPIAudience: defaultClientID,
	}))
	if !errors.Is(err, errAudience) {
		t.Errorf("with the audience of ID tokens: error = %v", err)
	}

	_, err = readSignIn(environment(map[string]string{
		envClientSecret: secret, envScopes: "profile",
	}))
	if !errors.Is(err, errScopes) {
		t.Errorf("without the scope of OpenID Connect: error = %v", err)
	}
}

// writeCertificate writes the certificate of server and its key as the files
// certName and keyName of a folder, and returns the folder.
func writeCertificate(t *testing.T, server *httptest.Server) string {
	t.Helper()

	const ownerOnly = 0o600

	var private any
	for _, certificate := range server.TLS.Certificates {
		private = certificate.PrivateKey
	}

	key, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()

	for kind, content := range map[string][]byte{
		certName: server.Certificate().Raw, keyName: key,
	} {
		block := new(pem.Block)
		block.Type, block.Bytes = kind, content

		err = os.WriteFile(
			filepath.Join(dir, kind), pem.EncodeToMemory(block), ownerOnly,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

func TestServeWeb_WithTLS(t *testing.T) {
	t.Parallel()

	example := httptest.NewTLSServer(http.NotFoundHandler())
	defer example.Close()

	dir := writeCertificate(t, example)
	values := map[string]string{
		envClientSecret: secret,
		envWebCertFile:  filepath.Join(dir, certName),
		envWebKeyFile:   filepath.Join(dir, keyName),
	}

	server, err := newSite(environment(values), nil, nil, slog.Default())
	if err != nil {
		t.Fatal(err)
	}

	listener, err := new(net.ListenConfig).Listen(
		t.Context(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error)

	go func() { stopped <- serveWeb(ctx, listener, server) }()

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodGet,
		"https://"+listener.Addr().String()+"/api/me", http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	response, err := example.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}

	_ = response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Errorf("status = %d", response.StatusCode)
	}

	cancel()

	err = <-stopped
	if err != nil {
		t.Errorf("serveWeb = %v", err)
	}
}

func TestNewSite_NeedsTheKeyOfACertificate(t *testing.T) {
	t.Parallel()

	_, err := newSite(environment(map[string]string{
		envClientSecret: secret, envWebCertFile: certName,
	}), nil, nil, slog.Default())
	if err == nil || !strings.Contains(err.Error(), envWebCertFile) {
		t.Errorf("error = %v", err)
	}
}
