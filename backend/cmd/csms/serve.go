package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/evcorehq/evcore/backend/internal/decider/ocpp16"
	"github.com/evcorehq/evcore/backend/internal/decider/ocpp201"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/web"
	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	"google.golang.org/grpc"
)

const (
	defaultDeciderAddress = "127.0.0.1:8082"
	defaultWebAddress     = "127.0.0.1:8081"
	defaultWebDir         = "/usr/share/evcore/web"
	// headerTimeout bounds how long a browser gets to send its headers.
	headerTimeout = 10 * time.Second
	// shutdownTimeout bounds how long the calls in progress get to finish.
	shutdownTimeout = 10 * time.Second
)

// serve answers the engine and the browsers until ctx ends, or until one of
// the two servers fails.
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

	decider, err := listen(
		ctx, getenv, envDeciderAddress, defaultDeciderAddress,
	)
	if err != nil {
		return err
	}

	site, err := listen(ctx, getenv, envWebAddress, defaultWebAddress)
	if err != nil {
		_ = decider.Close()

		return err
	}

	logger.InfoContext(ctx, "CSMS started",
		slog.String("decider", decider.Addr().String()),
		slog.String("web", site.Addr().String()))

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	siteStopped := make(chan error)

	go func() {
		defer cancel()

		siteStopped <- serveWeb(
			ctx, site, cmp.Or(getenv(envWebDir), defaultWebDir),
		)
	}()

	err = serveDecider(ctx, decider, tokens)

	cancel()

	err = errors.Join(err, <-siteStopped)
	if err != nil {
		return err
	}

	logger.Info("CSMS stopped")

	return nil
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

// serveWeb serves the files in dir to browsers until ctx ends.
func serveWeb(ctx context.Context, listener net.Listener, dir string) error {
	server := new(http.Server)
	server.Handler = web.NewHandler(os.DirFS(dir))
	server.ReadHeaderTimeout = headerTimeout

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

	err := server.Serve(listener)
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("web: %w", err)
	}

	<-stopped

	return nil
}
