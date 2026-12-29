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
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/tcsms/renewal"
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

// renewStation is the message that makes a station send a request. The engine
// writes it in the OCPP version of the station.
const renewStation = command.
	MessageTriggerEnumType_MESSAGE_TRIGGER_ENUM_TYPE_SIGN_CHARGING_STATION_CERTIFICATE //nolint:lll,revive // a generated name

// Issuer gives the stations their certificates. Build it with [NewIssuer].
type Issuer struct {
	store    Store
	commands command.CommandServiceClient
	renewers map[Protocol]*renewal.Renewer
	logger   *slog.Logger
}

// NewIssuer returns an Issuer that signs with authority, and reaches the
// stations through engine.
func NewIssuer(
	authority *renewal.Authority, engine grpc.ClientConnInterface,
	store Store, logger *slog.Logger,
) *Issuer {
	issuer := &Issuer{
		store:    store,
		commands: command.NewCommandServiceClient(engine),
		renewers: make(map[Protocol]*renewal.Renewer),
		logger:   logger,
	}
	stations := admin.NewAdministrationServiceClient(engine)
	send := renewal.Station(issuer.commands)

	for _, protocol := range []Protocol{OCPP16, OCPP201} {
		issuer.renewers[protocol] = renewal.New(
			authority, stations, issuer.keep(protocol, send),
		)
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
	request := new(command.TriggerMessageRequest)
	request.StationId = last.StationID
	request.RequestedMessage = renewStation

	_, err := i.commands.TriggerMessage(ctx, request)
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
