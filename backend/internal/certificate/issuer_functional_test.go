//go:build !unit && !integration

package certificate_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/ocppapi/admin"
	command16 "github.com/evcorehq/ocppapi/ocpp16/command"
	command201 "github.com/evcorehq/ocppapi/ocpp201/command"
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"github.com/evcorehq/reference-csms/renewal"
	"google.golang.org/grpc"
)

const (
	stationID    = "CP001"
	serialNumber = "S1"
	organization = "Acme"
	waitLimit    = 10 * time.Second
	// enough is more than what a test sends or stores.
	enough = 10
	day    = 24 * time.Hour
)

// engine is an engine with one station. It tells what it sends to it.
type engine struct {
	admin.UnimplementedAdministrationServiceServer

	sent chan string
}

func (engine) GetStation(
	context.Context, *admin.GetStationRequest,
) (*admin.GetStationResponse, error) {
	station := new(admin.Station)
	station.StationId = stationID
	station.CertificateSubject = new(admin.CertificateSubject)
	station.CertificateSubject.SerialNumber = serialNumber
	station.CertificateSubject.OrganizationName = organization

	return &admin.GetStationResponse{Station: station}, nil
}

type commands16 struct {
	command16.UnimplementedCommandServiceServer

	sent chan string
}

func (c commands16) CertificateSigned(
	_ context.Context, request *command16.CertificateSignedRequest,
) (*command16.CertificateSignedResponse, error) {
	c.sent <- request.GetCertificateChain()

	answer := new(command16.CertificateSignedResponse)
	answer.Status = command16.
		CertificateSignedStatusEnumType_CERTIFICATE_SIGNED_STATUS_ENUM_TYPE_ACCEPTED //nolint:revive // a generated name

	return answer, nil
}

func (c commands16) ExtendedTriggerMessage(
	_ context.Context, request *command16.ExtendedTriggerMessageRequest,
) (*command16.ExtendedTriggerMessageResponse, error) {
	c.sent <- request.GetStationId() + " 1.6 " +
		request.GetRequestedMessage().String()

	return new(command16.ExtendedTriggerMessageResponse), nil
}

type commands201 struct {
	command201.UnimplementedCommandServiceServer

	sent chan string
}

func (c commands201) CertificateSigned(
	_ context.Context, request *command201.CertificateSignedRequest,
) (*command201.CertificateSignedResponse, error) {
	c.sent <- request.GetCertificateChain()

	answer := new(command201.CertificateSignedResponse)
	answer.Status = types.
		CertificateSignedStatusEnumType_CERTIFICATE_SIGNED_STATUS_ENUM_TYPE_REJECTED //nolint:revive // a generated name

	return answer, nil
}

func (c commands201) TriggerMessage(
	_ context.Context, request *command201.TriggerMessageRequest,
) (*command201.TriggerMessageResponse, error) {
	c.sent <- request.GetStationId() + " 2.0.1 " +
		request.GetRequestedMessage().String()

	return new(command201.TriggerMessageResponse), nil
}

// store tells what it stores.
type store struct {
	stored chan certificate.Certificate
	ending []certificate.Certificate
}

func (s store) Set(
	_ context.Context, issued certificate.Certificate,
) error {
	s.stored <- issued

	return nil
}

func (s store) EndingBefore(
	_ context.Context, moment time.Time,
) ([]certificate.Certificate, error) {
	var ending []certificate.Certificate

	for _, last := range s.ending {
		if last.ExpiresAt.Before(moment) {
			ending = append(ending, last)
		}
	}

	return ending, nil
}

// next returns the next value of a channel.
//
//nolint:ireturn // T is a type of the test
func next[T any](t *testing.T, values <-chan T) T {
	t.Helper()

	select {
	case value := <-values:
		return value
	case <-time.After(waitLimit):
		t.Fatal("nothing came")

		return *new(T)
	}
}

// start returns an issuer with a new authority, and what it sends.
func start(t *testing.T, kept store) (*certificate.Issuer, <-chan string) {
	t.Helper()

	folder := t.TempDir()

	err := certificate.Create(folder, "localhost", time.Now())
	if err != nil {
		t.Fatal(err)
	}

	authority, err := renewal.LoadAuthority(
		filepath.Join(folder, certificate.AuthorityFile),
		filepath.Join(folder, certificate.AuthorityKeyFile),
	)
	if err != nil {
		t.Fatal(err)
	}

	listener, err := new(net.ListenConfig).Listen(
		t.Context(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	sent := make(chan string, enough)
	server := grpc.NewServer()

	served := new(engine)
	served.sent = sent
	admin.RegisterAdministrationServiceServer(server, served)

	points := new(commands16)
	points.sent = sent
	command16.RegisterCommandServiceServer(server, points)

	stations := new(commands201)
	stations.sent = sent
	command201.RegisterCommandServiceServer(server, stations)

	go func() { _ = server.Serve(listener) }()

	t.Cleanup(server.Stop)

	return certificate.NewIssuer(
		authority, testutil.Dial(t, listener.Addr().String()), kept,
		slog.New(slog.NewTextHandler(t.Output(), nil)),
	), sent
}

// newRequest returns what a station sends to get a certificate.
func newRequest(t *testing.T, commonName string) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := new(x509.CertificateRequest)
	template.Subject.CommonName = commonName
	template.Subject.Organization = []string{organization}

	der, err := x509.CreateCertificateRequest(rand.Reader, template, key)
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{
		Type: "CERTIFICATE REQUEST", Headers: nil, Bytes: der,
	}))
}

// run lets the issuer work until the test ends.
func run(t *testing.T, issuer *certificate.Issuer) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})

	go func() {
		defer close(done)

		issuer.Run(ctx)
	}()

	t.Cleanup(func() {
		cancel()
		<-done
	})
}

func TestIssuer_SignsAndKeeps(t *testing.T) {
	t.Parallel()

	kept := store{
		stored: make(chan certificate.Certificate, enough), ending: nil,
	}
	issuer, sent := start(t, kept)
	run(t, issuer)

	err := issuer.Signer(certificate.OCPP16).SignCertificate(
		t.Context(), stationID, newRequest(t, serialNumber),
	)
	if err != nil {
		t.Fatal(err)
	}

	block, _ := pem.Decode([]byte(next(t, sent)))

	signed, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	want := certificate.Certificate{
		ExpiresAt: signed.NotAfter, StationID: stationID,
		Protocol: certificate.OCPP16,
	}
	if got := next(t, kept.stored); got != want {
		t.Errorf("stored %v, want %v", got, want)
	}
}

// The station with OCPP 2.0.1 rejects its certificate, so it keeps the old
// one.
func TestIssuer_KeepsNoRejectedCertificate(t *testing.T) {
	t.Parallel()

	kept := store{
		stored: make(chan certificate.Certificate, enough), ending: nil,
	}
	issuer, sent := start(t, kept)
	run(t, issuer)

	const twice = 2

	signer := issuer.Signer(certificate.OCPP201)
	for range twice {
		err := signer.SignCertificate(
			t.Context(), stationID, newRequest(t, serialNumber),
		)
		if err != nil {
			t.Fatal(err)
		}

		// The second one comes after the end of the first one.
		next(t, sent)
	}

	select {
	case got := <-kept.stored:
		t.Errorf("stored %v", got)
	default:
	}
}

func TestIssuer_RefusesAnotherStation(t *testing.T) {
	t.Parallel()

	issuer, _ := start(t, store{stored: nil, ending: nil})

	err := issuer.Signer(certificate.OCPP16).SignCertificate(
		t.Context(), stationID, newRequest(t, "S2"),
	)
	if err == nil {
		t.Error("a request for another serial number is accepted")
	}
}

func TestIssuer_RenewsWhatEndsSoon(t *testing.T) {
	t.Parallel()

	const soon, late = 29 * day, 31 * day

	now := testutil.Now()
	issuer, sent := start(t, store{stored: nil, ending: []certificate.
		Certificate{
		{
			ExpiresAt: now.Add(soon), StationID: "a",
			Protocol: certificate.OCPP16,
		},
		{
			ExpiresAt: now.Add(late), StationID: "b",
			Protocol: certificate.OCPP16,
		},
		{
			ExpiresAt: now.Add(-day), StationID: "c",
			Protocol: certificate.OCPP201,
		},
	}})

	issuer.RenewEnding(t.Context(), now)

	for _, want := range []string{
		"a 1.6 MESSAGE_TRIGGER_ENUM_TYPE_SIGN_CHARGE_POINT_CERTIFICATE",
		"c 2.0.1 MESSAGE_TRIGGER_ENUM_TYPE_SIGN_CHARGING_STATION_CERTIFICATE",
	} {
		if got := next(t, sent); got != want {
			t.Errorf("sent %q, want %q", got, want)
		}
	}
}
