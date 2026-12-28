package certificate

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/evcorehq/ocppapi/admin"
	command16 "github.com/evcorehq/ocppapi/ocpp16/command"
	command201 "github.com/evcorehq/ocppapi/ocpp201/command"
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"github.com/evcorehq/reference-csms/renewal"
	"google.golang.org/grpc"
)

const (
	// renewBefore is how long before its end a certificate is renewed.
	renewBefore = 30 * 24 * time.Hour
	// checkInterval is how often the Issuer looks for them. A station that is
	// away gets asked again at the next look.
	checkInterval = 6 * time.Hour

	stationField = "station"
	errorField   = "error"
)

// errNoCertificate reports a signed chain that nobody can read.
var errNoCertificate = errors.New("the chain has no certificate")

// The messages that make a station send a request.
const (
	renew16 = command16.
		MessageTriggerEnumType_MESSAGE_TRIGGER_ENUM_TYPE_SIGN_CHARGE_POINT_CERTIFICATE //nolint:revive // a generated name
	renew201 = types.
			MessageTriggerEnumType_MESSAGE_TRIGGER_ENUM_TYPE_SIGN_CHARGING_STATION_CERTIFICATE //nolint:lll,revive // a generated name
)

// Issuer gives the stations their certificates. Build it with [NewIssuer].
type Issuer struct {
	store       Store
	commands16  command16.CommandServiceClient
	commands201 command201.CommandServiceClient
	renewers    map[Protocol]*renewal.Renewer
	logger      *slog.Logger
}

// NewIssuer returns an Issuer that signs with authority, and reaches the
// stations through engine.
func NewIssuer(
	authority *renewal.Authority, engine grpc.ClientConnInterface,
	store Store, logger *slog.Logger,
) *Issuer {
	issuer := &Issuer{
		store:       store,
		commands16:  command16.NewCommandServiceClient(engine),
		commands201: command201.NewCommandServiceClient(engine),
		renewers:    nil,
		logger:      logger,
	}
	stations := admin.NewAdministrationServiceClient(engine)
	issuer.renewers = map[Protocol]*renewal.Renewer{
		OCPP16: renewal.New(authority, stations, issuer.keep(
			OCPP16, renewal.OCPP16(issuer.commands16),
		)),
		OCPP201: renewal.New(authority, stations, issuer.keep(
			OCPP201, renewal.OCPP201(issuer.commands201),
		)),
	}

	return issuer
}

// Signer answers the requests of the stations of one OCPP version.
func (i *Issuer) Signer(protocol Protocol) *renewal.Renewer {
	return i.renewers[protocol]
}

// Run signs the requests, and renews the certificates that end soon, until ctx
// ends.
func (i *Issuer) Run(ctx context.Context) {
	var group sync.WaitGroup

	for _, renewer := range i.renewers {
		group.Go(func() {
			renewer.Run(ctx, func(stationID string, err error) {
				i.report(ctx, stationID, err)
			})
		})
	}

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for ctx.Err() == nil {
		i.RenewEnding(ctx, time.Now())

		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}

	group.Wait()
}

// RenewEnding asks each station with a certificate that ends soon to request
// the next one.
func (i *Issuer) RenewEnding(ctx context.Context, now time.Time) {
	ending, err := i.store.EndingBefore(ctx, now.Add(renewBefore))
	if err != nil {
		i.logger.ErrorContext(ctx, "cannot look for certificates to renew",
			slog.Any(errorField, err))

		return
	}

	for _, last := range ending {
		err = i.ask(ctx, last)
		if err != nil {
			i.logger.WarnContext(ctx, "certificate ends soon",
				slog.String(stationField, last.StationID),
				slog.Time("expires", last.ExpiresAt),
				slog.Any(errorField, err))
		}
	}
}

// ask has the station send a request for its next certificate.
func (i *Issuer) ask(ctx context.Context, last Certificate) error {
	var err error

	if last.Protocol == OCPP16 {
		request := new(command16.ExtendedTriggerMessageRequest)
		request.StationId = last.StationID
		request.RequestedMessage = renew16
		_, err = i.commands16.ExtendedTriggerMessage(ctx, request)
	} else {
		request := new(command201.TriggerMessageRequest)
		request.StationId = last.StationID
		request.RequestedMessage = renew201
		_, err = i.commands201.TriggerMessage(ctx, request)
	}

	if err != nil {
		return fmt.Errorf("ask for a certificate request: %w", err)
	}

	return nil
}

// keep returns a Sender that also stores each certificate that a station
// accepts.
func (i *Issuer) keep(
	protocol Protocol, send renewal.Sender,
) renewal.Sender {
	return func(
		ctx context.Context, stationID, chain string, requestID *int32,
	) (bool, error) {
		accepted, err := send(ctx, stationID, chain, requestID)
		if err != nil || !accepted {
			return accepted, err
		}

		expiresAt, err := endOf(chain)
		if err != nil {
			return accepted, err
		}

		err = i.store.Set(ctx, Certificate{
			ExpiresAt: expiresAt, StationID: stationID, Protocol: protocol,
		})
		if err != nil {
			return accepted, fmt.Errorf("keep the new certificate: %w", err)
		}

		return accepted, nil
	}
}

// endOf returns when the first certificate of a chain ends.
func endOf(chain string) (time.Time, error) {
	block, _ := pem.Decode([]byte(chain))
	if block == nil {
		return time.Time{}, errNoCertificate
	}

	first, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return time.Time{}, fmt.Errorf("read the new certificate: %w", err)
	}

	return first.NotAfter, nil
}

// report logs the end of a request.
func (i *Issuer) report(ctx context.Context, stationID string, err error) {
	station := slog.String(stationField, stationID)

	if err != nil {
		i.logger.WarnContext(ctx, "no new certificate", station,
			slog.Any(errorField, err))

		return
	}

	i.logger.InfoContext(ctx, "new certificate", station)
}
