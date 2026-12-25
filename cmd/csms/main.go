// Command csms is the Charging Station Management System of EVCore.
//
//	csms                              serve
//	csms token set [flags] ID         add a token, or replace it
//	csms token remove ID              remove a token
//	csms token list                   print every token
//
// It serves the Decider of the OCPP engine, for OCPP 1.6 and 2.0.1: the engine
// asks it whether a token may charge. It reads its settings from the
// environment:
//
//	OCPP_DATABASE_URL            Required. The PostgreSQL 19 database.
//	OCPP_DECIDER_LISTEN_ADDRESS  Where the Decider listens. Default
//	                             127.0.0.1:8082.
//	OCPP_LOG_LEVEL               debug, info (the default), warn or error.
package main

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/evcorehq/evcore/internal/decider/ocpp16"
	"github.com/evcorehq/evcore/internal/decider/ocpp201"
	"github.com/evcorehq/evcore/internal/postgres"
	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	_ "github.com/jackc/pgx/v5/stdlib" // the driver "pgx"
	"google.golang.org/grpc"
)

// The names of the settings.
const (
	envDatabaseURL    = "OCPP_DATABASE_URL"
	envDeciderAddress = "OCPP_DECIDER_LISTEN_ADDRESS"
	envLogLevel       = "OCPP_LOG_LEVEL"
)

const (
	defaultDeciderAddress = "127.0.0.1:8082"
	exitFailure           = 1
	// firstArgument skips the name of the program in os.Args.
	firstArgument = 1
	// shutdownTimeout bounds how long the calls in progress get to finish.
	shutdownTimeout = 10 * time.Second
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

	return serve(ctx, tokens, getenv, logOut)
}

// serve answers the engine until ctx ends.
func serve(
	ctx context.Context,
	tokens *postgres.Tokens,
	getenv func(string) string,
	logOut io.Writer,
) error {
	var level slog.Level

	err := level.UnmarshalText([]byte(cmp.Or(getenv(envLogLevel), "info")))
	if err != nil {
		return settingError(envLogLevel, err)
	}

	logger := slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{
		AddSource: false, Level: level, ReplaceAttr: nil,
	}))

	listener, err := new(net.ListenConfig).Listen(
		ctx, "tcp", cmp.Or(getenv(envDeciderAddress), defaultDeciderAddress),
	)
	if err != nil {
		return settingError(envDeciderAddress, err)
	}

	server := grpc.NewServer()
	decider16.RegisterDeciderServiceServer(
		server, ocpp16.NewServer(tokens, time.Now),
	)
	decider201.RegisterDeciderServiceServer(
		server, ocpp201.NewServer(tokens, time.Now),
	)

	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		<-ctx.Done()

		force := time.AfterFunc(shutdownTimeout, server.Stop)
		defer force.Stop()

		server.GracefulStop()
	}()

	logger.InfoContext(ctx, "CSMS started",
		slog.String("decider", listener.Addr().String()))

	err = server.Serve(listener)
	if err != nil {
		return fmt.Errorf("decider: %w", err)
	}

	<-stopped
	logger.Info("CSMS stopped")

	return nil
}

// settingError returns err with the name of the setting that caused it.
func settingError(name string, err error) error {
	return fmt.Errorf("%s: %w", name, err)
}
