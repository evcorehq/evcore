package main

import (
	"cmp"
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/evcorehq/evcore/backend/internal/access"
	"github.com/evcorehq/evcore/backend/internal/api"
	"github.com/evcorehq/evcore/backend/internal/keycloak"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/web"
	"google.golang.org/grpc"
)

const (
	defaultWebAddress = "127.0.0.1:8081"
	defaultWebDir     = "/usr/share/evcore/web"
	defaultPublicURL  = "http://localhost:8081"
	defaultClientID   = "csms"
	// defaultAPIAudience is a client of the realm that is no program.
	defaultAPIAudience = "csms-api"
	// keycloakAddress is where the Keycloak of the package listens, and
	// keycloakRealm is the path of its realm.
	keycloakAddress = "127.0.0.1:8083"
	keycloakRealm   = "/auth/realms/evcore"
	// headerTimeout bounds how long a browser gets to send its headers.
	headerTimeout = 10 * time.Second
)

var (
	errRequired  = errors.New("it is required")
	errAudience  = errors.New("it must differ from " + envClientID)
	errScopes    = errors.New("it must have " + oidc.ScopeOpenID)
	errPublicURL = errors.New(
		"it must be http:// or https:// and a host, without a path",
	)
)

// newSite returns the server of the web site.
func newSite(
	getenv func(string) string, conn *sql.DB, engine grpc.ClientConnInterface,
	logger *slog.Logger,
) (*http.Server, error) {
	config, err := readSignIn(getenv)
	if err != nil {
		return nil, err
	}

	address := ""

	var directory *keycloak.Directory

	if getenv(envIssuer) == "" {
		address = keycloakAddress
		directory = keycloak.New(
			"http://"+keycloakAddress+"/auth", config.ClientID,
			config.ClientSecret,
		)
	}

	server := new(http.Server)
	server.ReadHeaderTimeout = headerTimeout
	users := access.New(
		signin.New(config, postgres.NewLogins(conn), time.Now, logger),
		postgres.NewRoles(conn),
	)
	server.Handler = web.NewHandler(
		os.DirFS(cmp.Or(getenv(envWebDir), defaultWebDir)), users,
		api.NewHandler(users, directory, conn, engine, logger), address,
	)

	certFile, keyFile := getenv(envWebCertFile), getenv(envWebKeyFile)
	if certFile == "" && keyFile == "" {
		return server, nil
	}

	certificate, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, settingError(envWebCertFile, err)
	}

	server.TLSConfig = new(tls.Config)
	server.TLSConfig.MinVersion = tls.VersionTLS12
	server.TLSConfig.Certificates = []tls.Certificate{certificate}

	return server, nil
}

// readSignIn returns the settings of the sign-in.
func readSignIn(getenv func(string) string) (signin.Config, error) {
	public := cmp.Or(getenv(envPublicURL), defaultPublicURL)

	parsed, err := url.Parse(public)
	if err != nil {
		return signin.Config{}, settingError(envPublicURL, err)
	}

	if public != parsed.Scheme+"://"+parsed.Host || parsed.Host == "" ||
		(parsed.Scheme != "http" && parsed.Scheme != "https") {
		return signin.Config{}, settingError(envPublicURL, errPublicURL)
	}

	secret := getenv(envClientSecret)
	if secret == "" {
		return signin.Config{}, settingError(envClientSecret, errRequired)
	}

	config := signin.Config{
		PublicURL:    public,
		Issuer:       getenv(envIssuer),
		DiscoveryURL: getenv(envIssuer),
		ClientID:     cmp.Or(getenv(envClientID), defaultClientID),
		ClientSecret: secret,
		APIAudience:  cmp.Or(getenv(envAPIAudience), defaultAPIAudience),
		RolesClaim:   getenv(envRolesClaim),
		Scopes:       getenv(envScopes),
	}

	err = checkTokens(config)
	if err != nil {
		return signin.Config{}, err
	}

	if config.Issuer == "" {
		config.Issuer = public + keycloakRealm
		config.DiscoveryURL = "http://" + keycloakAddress + keycloakRealm
	}

	return config, nil
}

// checkTokens refuses settings that give no ID token, or one that opens the
// API.
func checkTokens(config signin.Config) error {
	if config.APIAudience == config.ClientID {
		return settingError(envAPIAudience, errAudience)
	}

	if config.Scopes != "" && !slices.Contains(
		strings.Fields(config.Scopes), oidc.ScopeOpenID,
	) {
		return settingError(envScopes, errScopes)
	}

	return nil
}

// serveWeb answers browsers until ctx ends.
func serveWeb(
	ctx context.Context, listener net.Listener, server *http.Server,
) error {
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		<-ctx.Done()

		// ctx has ended, and the calls in progress still get their time.
		limit, cancel := context.WithTimeout(
			context.WithoutCancel(ctx), shutdownTimeout,
		)
		defer cancel()

		err := server.Shutdown(limit)
		if err != nil {
			_ = server.Close()
		}
	}()

	var err error
	if server.TLSConfig == nil {
		err = server.Serve(listener)
	} else {
		err = server.ServeTLS(listener, "", "")
	}

	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("web: %w", err)
	}

	<-stopped

	return nil
}
