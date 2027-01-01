// Command csms is the Charging Station Management System of EVCore.
//
//	csms                              serve
//	csms token set [flags] ID         add a token, or replace it
//	csms token remove ID              remove a token
//	csms token list                   print every token
//	csms session list                 print the last 50 charging sessions
//	csms authority create FOLDER HOST make a certificate authority
//
// It serves the Decider of the OCPP engine, for OCPP 1.6 and 2.0.1: the engine
// asks it whether a token may charge. It follows the events of the engine, to
// keep the charging sessions. It also serves the web site and the JSON API. It
// reads its settings from the environment:
//
//	OCPP_DATABASE_URL            Required. The database: PostgreSQL 16 or
//	                             later.
//	OCPP_DECIDER_LISTEN_ADDRESS  Where the Decider listens. Default
//	                             127.0.0.1:8082.
//	OCPP_API_TOKEN               Required to serve. The token of the engine
//	                             API.
//	OCPP_ENGINE_API_ADDRESS      The engine API. Default
//	                             OCPP_API_LISTEN_ADDRESS, or 127.0.0.1:8080.
//	OCPP_ENGINE_API_CA_FILE      The CAs that signed the certificate of the
//	                             engine API. Default none: no TLS.
//	EVCORE_WEB_LISTEN_ADDRESS    Where the web site listens. Default
//	                             127.0.0.1:8081.
//	EVCORE_WEB_TLS_CERT_FILE     The certificate and the key of the web
//	EVCORE_WEB_TLS_KEY_FILE      site. Default none: HTTP without TLS.
//	EVCORE_WEB_DIR               The files of the web site. Default
//	                             /usr/share/evcore/web.
//	EVCORE_PUBLIC_URL            The address of the web site in the browser,
//	                             without a path. Default
//	                             http://localhost:8081.
//	EVCORE_OIDC_ISSUER           The OpenID Connect provider that signs the
//	                             users in. Default none: nobody can sign in.
//	EVCORE_OIDC_CLIENT_ID        The name of this program there. Default csms.
//	EVCORE_OIDC_CLIENT_SECRET    Its secret there. Required with a provider.
//	EVCORE_OIDC_API_AUDIENCE     The audience of the access tokens that
//	                             other programs send. Default csms-api.
//	EVCORE_OIDC_ROLES_CLAIM      The claim of a token with the roles: a list,
//	                             or an object with a name for each role.
//	                             Default roles, and the realm_access of
//	                             Keycloak.
//	EVCORE_OIDC_SCOPES           What the sign-in asks for, with spaces
//	                             between. Default "openid profile". Add
//	                             offline_access when the provider gives a
//	                             refresh token only with it.
//	EVCORE_OIDC_USERS_URL        The page of the provider that manages the
//	                             users. The web site has a link to it. Default
//	                             none.
//	EVCORE_OIDC_PROXY_ADDRESS    The host and the port of a provider on this
//	EVCORE_OIDC_PROXY_PATHS      host, and the starts of the paths that the
//	                             web site forwards to it, with spaces between.
//	                             Then the address of the web site is the one
//	                             of the provider too. Default none.
//	EVCORE_STATION_CA_CERT_FILE  The certificate authority that signs the
//	EVCORE_STATION_CA_KEY_FILE   certificates of the stations, and its key.
//	                             Default none: a station that asks for a
//	                             certificate gets none.
//	OCPP_LOG_LEVEL               debug, info (the default), warn or error.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // a host can have no time zones

	"github.com/evcorehq/evcore/backend/internal/postgres"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver "pgx"
)

// The names of the settings.
const (
	envDatabaseURL    = "OCPP_DATABASE_URL"
	envDeciderAddress = "OCPP_DECIDER_LISTEN_ADDRESS"
	envAPIToken       = "OCPP_API_TOKEN" //nolint:gosec // a name
	envAPIAddress     = "OCPP_API_LISTEN_ADDRESS"
	envEngineAddress  = "OCPP_ENGINE_API_ADDRESS"
	envEngineCAFile   = "OCPP_ENGINE_API_CA_FILE"
	envWebAddress     = "EVCORE_WEB_LISTEN_ADDRESS"
	envWebCertFile    = "EVCORE_WEB_TLS_CERT_FILE"
	envWebKeyFile     = "EVCORE_WEB_TLS_KEY_FILE"
	envWebDir         = "EVCORE_WEB_DIR"
	envPublicURL      = "EVCORE_PUBLIC_URL"
	envIssuer         = "EVCORE_OIDC_ISSUER"
	envClientID       = "EVCORE_OIDC_CLIENT_ID"
	envClientSecret   = "EVCORE_OIDC_CLIENT_SECRET" //nolint:gosec // a name
	envAPIAudience    = "EVCORE_OIDC_API_AUDIENCE"
	envRolesClaim     = "EVCORE_OIDC_ROLES_CLAIM"
	envScopes         = "EVCORE_OIDC_SCOPES"
	envUsersURL       = "EVCORE_OIDC_USERS_URL"
	envProxyAddress   = "EVCORE_OIDC_PROXY_ADDRESS"
	envProxyPaths     = "EVCORE_OIDC_PROXY_PATHS"
	envStationCAFile  = "EVCORE_STATION_CA_CERT_FILE"
	envStationCAKey   = "EVCORE_STATION_CA_KEY_FILE"
	envLogLevel       = "OCPP_LOG_LEVEL"
)

const (
	exitFailure = 1
	// firstArgument skips the name of the program in os.Args.
	firstArgument = 1
)

var errNoDatabaseURL = errors.New(envDatabaseURL + " is required")

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)

	err := run(ctx, os.Args[firstArgument:], os.Getenv, os.Stdout, os.Stderr)

	stop()

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "csms:", err)

		os.Exit(exitFailure)
	}
}

// run opens the database, brings its tables up to date, and runs the command
// in args. Only a new authority needs no database.
func run(
	ctx context.Context,
	args []string,
	getenv func(string) string,
	out, logOut io.Writer,
) error {
	if isAuthority(args) {
		return createAuthority(args)
	}

	url := getenv(envDatabaseURL)
	if url == "" {
		return errNoDatabaseURL
	}

	action, err := parse(args)
	if err != nil {
		return err
	}

	conn, err := sql.Open("pgx", url)
	if err != nil {
		return settingError(envDatabaseURL, err)
	}

	defer func() { _ = conn.Close() }()

	err = postgres.Migrate(ctx, conn)
	if err != nil {
		return fmt.Errorf("prepare the database: %w", err)
	}

	if action != nil {
		return action(ctx, conn, out)
	}

	return serve(ctx, conn, getenv, logOut)
}

// settingError returns err with the name of the setting that caused it.
func settingError(name string, err error) error {
	return fmt.Errorf("%s: %w", name, err)
}
