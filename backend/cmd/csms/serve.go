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
	"time"

	"github.com/evcorehq/evcore/backend/internal/decider/ocpp16"
	"github.com/evcorehq/evcore/backend/internal/decider/ocpp201"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	"google.golang.org/grpc"
)

const (
	defaultDeciderAddress = "127.0.0.1:8082"
	// shutdownTimeout bounds how long the calls in progress get to finish.
	shutdownTimeout = 10 * time.Second
)

// serve answers the engine and the browsers, and follows the sessions, until
// ctx ends or one of the two servers fails.
func serve(
	ctx context.Context,
	conn *sql.DB,
	getenv func(string) string,
	logOut io.Writer,
) error {
	logger, err := newLogger(getenv, logOut)
	if err != nil {
		return err
	}

	site, err := newSite(getenv, postgres.NewLogins(conn), logger)
	if err != nil {
		return err
	}

	engine, err := listen(ctx, getenv, envDeciderAddress, defaultDeciderAddress)
	if err != nil {
		return err
	}

	browsers, err := listen(ctx, getenv, envWebAddress, defaultWebAddress)
	if err != nil {
		_ = engine.Close()

		return err
	}

	logger.InfoContext(ctx, "CSMS started",
		slog.Any("decider", engine.Addr()), slog.Any("web", browsers.Addr()))

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	waitForSessions, err := followSessions(ctx, conn, getenv, logger)
	if err != nil {
		return errors.Join(err, engine.Close(), browsers.Close())
	}
	defer waitForSessions()

	siteStopped := make(chan error)

	go func() {
		defer cancel()

		siteStopped <- serveWeb(ctx, browsers, site)
	}()

	err = serveDecider(ctx, engine, postgres.NewTokens(conn))

	cancel()

	err = errors.Join(err, <-siteStopped)
	if err != nil {
		return err
	}

	logger.Info("CSMS stopped")

	return nil
}

// newLogger returns the log, at the level in the settings.
func newLogger(
	getenv func(string) string, out io.Writer,
) (*slog.Logger, error) {
	var level slog.Level

	err := level.UnmarshalText([]byte(cmp.Or(getenv(envLogLevel), "info")))
	if err != nil {
		return nil, settingError(envLogLevel, err)
	}

	return slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{
		AddSource: false, Level: level, ReplaceAttr: nil,
	})), nil
}

// listen opens the address in the setting name.
func listen(
	ctx context.Context, getenv func(string) string, name, fallback string,
) (net.Listener, error) {
	listener, err := new(net.ListenConfig).Listen(
		ctx, "tcp", cmp.Or(getenv(name), fallback),
	)
	if err != nil {
		return nil, settingError(name, err)
	}

	return listener, nil
}

// serveDecider answers the engine until ctx ends.
func serveDecider(
	ctx context.Context, listener net.Listener, tokens *postgres.Tokens,
) error {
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

	err := server.Serve(listener)
	if err != nil {
		return fmt.Errorf("decider: %w", err)
	}

	<-stopped

	return nil
}
