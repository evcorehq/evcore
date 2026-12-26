// Command csms is the Charging Station Management System of EVCore.
//
//	csms                              serve
//	csms token set [flags] ID         add a token, or replace it
//	csms token remove ID              remove a token
//	csms token list                   print every token
//
// It serves the Decider of the OCPP engine, for OCPP 1.6 and 2.0.1: the engine
// asks it whether a token may charge. It also serves the web site. It reads its
// settings from the environment:
//
//	OCPP_DATABASE_URL            Required. The PostgreSQL 19 database.
//	OCPP_DECIDER_LISTEN_ADDRESS  Where the Decider listens. Default
//	                             127.0.0.1:8082.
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
//	                             users in. Default the Keycloak on this host.
//	EVCORE_OIDC_CLIENT_ID        The name of this program there. Default csms.
//	EVCORE_OIDC_CLIENT_SECRET    Required to serve. Its secret there.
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

	"github.com/evcorehq/evcore/backend/internal/postgres"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver "pgx"
)

// The names of the settings.
const (
	envDatabaseURL    = "OCPP_DATABASE_URL"
	envDeciderAddress = "OCPP_DECIDER_LISTEN_ADDRESS"
	envWebAddress     = "EVCORE_WEB_LISTEN_ADDRESS"
	envWebCertFile    = "EVCORE_WEB_TLS_CERT_FILE"
	envWebKeyFile     = "EVCORE_WEB_TLS_KEY_FILE"
	envWebDir         = "EVCORE_WEB_DIR"
	envPublicURL      = "EVCORE_PUBLIC_URL"
	envIssuer         = "EVCORE_OIDC_ISSUER"
	envClientID       = "EVCORE_OIDC_CLIENT_ID"
	envClientSecret   = "EVCORE_OIDC_CLIENT_SECRET" //nolint:gosec // a name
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
// in args.
func run(
	ctx context.Context,
	args []string,
	getenv func(string) string,
	out, logOut io.Writer,
) error {
	url := getenv(envDatabaseURL)
	if url == "" {
		return errNoDatabaseURL
	}

	command, err := parse(args)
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

	tokens := postgres.NewTokens(conn)

	if command != nil {
		return command(ctx, tokens, out)
	}

	return serve(ctx, conn, getenv, logOut)
}

// settingError returns err with the name of the setting that caused it.
func settingError(name string, err error) error {
	return fmt.Errorf("%s: %w", name, err)
}
