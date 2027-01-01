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
	"time"

	"github.com/evcorehq/evcore/backend/internal/access"
	"github.com/evcorehq/evcore/backend/internal/api"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/web"
	"google.golang.org/grpc"
)

const (
	defaultWebAddress  = "127.0.0.1:8081"
	defaultWebDir      = "/usr/share/evcore/web"
	defaultPublicURL   = "http://localhost:8081"
	defaultClientID    = "csms"
	defaultAPIAudience = "csms-api"
	// headerTimeout bounds how long a browser gets to send its headers.
	headerTimeout = 10 * time.Second
)

var (
	errRequired  = errors.New("it is required")
	errAudience  = errors.New("it must differ from " + envClientID)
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

	accounts := postgres.NewAccounts(conn)
	stores := signin.Stores{
		Logins: postgres.NewLogins(conn), Accounts: accounts,
		Programs: postgres.NewPrograms(conn),
	}

	managesUsers := config.Issuer == ""
	if !managesUsers {
		accounts = nil
	}

	server := new(http.Server)
	server.ReadHeaderTimeout = headerTimeout
	users := access.New(
		signin.New(config, stores, time.Now, logger),
		postgres.NewRoles(conn),
	)
	server.Handler = web.NewHandler(
		os.DirFS(cmp.Or(getenv(envWebDir), defaultWebDir)), users,
		api.NewHandler(users, accounts, conn, engine, logger), managesUsers,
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

	config := signin.Config{
		PublicURL: public, Issuer: getenv(envIssuer), ClientID: "",
		ClientSecret: "", APIAudience: "",
	}
	if config.Issuer == "" {
		return config, nil
	}

	config.ClientID = cmp.Or(getenv(envClientID), defaultClientID)
	config.ClientSecret = getenv(envClientSecret)
	config.APIAudience = cmp.Or(getenv(envAPIAudience), defaultAPIAudience)

	if config.ClientSecret == "" {
		return signin.Config{}, settingError(envClientSecret, errRequired)
	}

	if config.APIAudience == config.ClientID {
		return signin.Config{}, settingError(envAPIAudience, errAudience)
	}

	return config, nil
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
