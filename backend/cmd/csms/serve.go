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

	engine, err := dialEngine(getenv)
	if err != nil {
		return err
	}

	defer func() { _ = engine.Close() }()

	//nolint:contextcheck // the site lives as long as the program
	site, err := newSite(getenv, conn, engine, logger)
	if err != nil {
		return err
	}

	open, err := listenAll(ctx, getenv)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "CSMS started",
		slog.Any("decider", open.deciders.Addr()),
		slog.Any("web", open.browsers.Addr()))

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	waitForSessions := followSessions(ctx, conn, engine, logger)
	defer waitForSessions()

	siteStopped := make(chan error)

	go func() {
		defer cancel()

		siteStopped <- serveWeb(ctx, open.browsers, site)
	}()

	err = answerEngine(ctx, open.deciders, conn, engine, getenv, logger)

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

// listeners are where the program listens.
type listeners struct {
	deciders net.Listener
	browsers net.Listener
}

// listenAll opens the addresses for the engine and for the browsers.
func listenAll(
	ctx context.Context, getenv func(string) string,
) (listeners, error) {
	deciders, err := listen(
		ctx, getenv, envDeciderAddress, defaultDeciderAddress,
	)
	if err != nil {
		return listeners{}, err
	}

	browsers, err := listen(ctx, getenv, envWebAddress, defaultWebAddress)
	if err != nil {
		_ = deciders.Close()

		return listeners{}, err
	}

	return listeners{deciders: deciders, browsers: browsers}, nil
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

// answerEngine answers the engine, and gives the stations their certificates,
// until ctx ends.
func answerEngine(
	ctx context.Context, listener net.Listener, conn *sql.DB,
	engine grpc.ClientConnInterface, getenv func(string) string,
	logger *slog.Logger,
) error {
	sign, stopIssuer, err := startIssuer(ctx, getenv, conn, engine, logger)
	if err != nil {
		_ = listener.Close()

		return err
	}

	defer stopIssuer()

	return serveDecider(ctx, listener, postgres.NewTokens(conn), sign)
}

// serveDecider answers the engine until ctx ends.
func serveDecider(
	ctx context.Context, listener net.Listener, tokens *postgres.Tokens,
	sign signers,
) error {
	server := grpc.NewServer()
	decider16.RegisterDeciderServiceServer(
		server, ocpp16.NewServer(tokens, sign.ocpp16, time.Now),
	)
	decider201.RegisterDeciderServiceServer(
		server, ocpp201.NewServer(tokens, sign.ocpp201, time.Now),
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
