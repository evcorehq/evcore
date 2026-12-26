package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/decider"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/reference-csms/renewal"
	"google.golang.org/grpc"
)

// signers have the requests of the stations signed.
type signers struct {
	ocpp16  decider.Signer
	ocpp201 decider.Signer
}

// isAuthority reports whether args is the command "authority create".
func isAuthority(args []string) bool {
	return strings.HasPrefix(strings.Join(args, " "), "authority create")
}

// createAuthority runs the command "authority create FOLDER HOST".
func createAuthority(args []string) error {
	const (
		folder = iota + commandWords
		host
		length
	)

	if len(args) != length {
		return errUsage
	}

	err := certificate.Create(args[folder], args[host], time.Now())
	if err != nil {
		return fmt.Errorf("create the authority: %w", err)
	}

	return nil
}

// startIssuer signs the requests of the stations with the authority in
// the settings, until the caller calls the function that it returns.
func startIssuer(
	ctx context.Context, getenv func(string) string, conn *sql.DB,
	engine grpc.ClientConnInterface, logger *slog.Logger,
) (signers, func(), error) {
	certFile, keyFile := getenv(envStationCAFile), getenv(envStationCAKey)
	if certFile == "" && keyFile == "" {
		none := new(decider.NoSigner)

		return signers{ocpp16: none, ocpp201: none}, func() {}, nil
	}

	authority, err := renewal.LoadAuthority(certFile, keyFile)
	if err != nil {
		return signers{}, nil, settingError(envStationCAFile, err)
	}

	ctx, cancel := context.WithCancel(ctx)
	issuer := certificate.NewIssuer(
		authority, engine, postgres.NewCertificates(conn), logger,
	)
	done := make(chan struct{})

	go func() {
		defer close(done)

		issuer.Run(ctx)
	}()

	return signers{
		ocpp16:  issuer.Signer(certificate.OCPP16),
		ocpp201: issuer.Signer(certificate.OCPP201),
	}, func() {
		cancel()
		<-done
	}, nil
}
