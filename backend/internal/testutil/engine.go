package testutil

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/command"
	"github.com/evcorehq/ocppapi/data"
	"github.com/evcorehq/ocppapi/ocpp21/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// What the engine knows, as JSON.
const (
	listed = `{"nextPageToken": "more", "stations": [
		{"stationId": "CP001", "subprotocol": "ocpp1.6", "connected": true},
		{"stationId": "CS001", "subprotocol": "ocpp2.0.1",
			"securityProfile": 1, "certificateSubject": {
				"serialNumber": "S2", "organizationName": "Acme"}},
		{"stationId": "CS002", "subprotocol": "ocpp2.0.1"},
		{"stationId": "NEW"}]}`
	reported16 = `{"ocpp16": {
		"bootNotification": {"chargePointVendor": "Acme",
			"chargePointModel": "One", "chargeBoxSerialNumber": "S1"},
		"connectors": [
			{"connectorId": 1, "statusReceivedAt": "2026-12-26T10:00:00Z",
				"statusNotification": {"connectorId": 1,
					"status": "CHARGE_POINT_STATUS_SUSPENDED_EV"}},
			{"connectorId": 2}]}}`
	reported201 = `{"ocpp201": {
		"bootNotification": {"chargingStation": {"vendorName": "Acme",
			"model": "Two", "firmwareVersion": "1.2"}},
		"connectors": [{"receivedAt": "2026-12-26T10:00:00Z",
			"statusNotification": {"evseId": 1, "connectorId": 2,
				"connectorStatus": "CONNECTOR_STATUS_ENUM_TYPE_OCCUPIED"}}]}}`
)

// The password that the engine of the tests makes for each new station with
// security profile 1: the hexadecimal digits for OCPP 1.6, and the same bytes
// as a text for OCPP 2.0.1 and 2.1.
const (
	MadeAuthorizationKey  = "7468652d6d6164652d70617373776f7264"
	MadeBasicAuthPassword = "the-made-password"
)

// The security profiles of a station with a password, and of one with a
// certificate.
const (
	passwordProfile    = 1
	certificateProfile = 3
)

// connected is the station in listed with an open connection.
const connected = "CP001"

var errNoStation = status.Error(codes.NotFound, "no such station")

// decode reads the JSON text into message.
func decode(text string, message proto.Message) error {
	err := protojson.Unmarshal([]byte(text), message)
	if err != nil {
		return fmt.Errorf("read the example: %w", err)
	}

	return nil
}

// administration is the Administration API of an engine.
type administration struct {
	admin.UnimplementedAdministrationServiceServer
}

func (administration) ListStations(
	context.Context, *admin.ListStationsRequest,
) (*admin.ListStationsResponse, error) {
	answer := new(admin.ListStationsResponse)

	return answer, decode(listed, answer)
}

func (administration) GetStation(
	_ context.Context, request *admin.GetStationRequest,
) (*admin.GetStationResponse, error) {
	known := new(admin.ListStationsResponse)

	err := decode(listed, known)
	if err != nil {
		return nil, err
	}

	for _, station := range known.GetStations() {
		if strings.EqualFold(station.GetStationId(), request.GetStationId()) {
			return &admin.GetStationResponse{Station: station}, nil
		}
	}

	return nil, errNoStation
}

func (a administration) CreateStation(
	ctx context.Context, request *admin.CreateStationRequest,
) (*admin.CreateStationResponse, error) {
	_, err := a.GetStation(
		ctx, &admin.GetStationRequest{StationId: request.GetStationId()},
	)
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "the station exists")
	}

	answer := new(admin.CreateStationResponse)
	answer.Station = new(admin.Station)
	answer.Station.StationId = request.GetStationId()
	answer.Station.SecurityProfile = request.GetSecurityProfile()
	answer.Station.CertificateSubject = request.GetCertificateSubject()

	if request.GetSecurityProfile() == passwordProfile {
		answer.AuthorizationKey = new(MadeAuthorizationKey)
		answer.BasicAuthPassword = new(MadeBasicAuthPassword)
	}

	return answer, nil
}

func (a administration) SetCertificateSubject(
	ctx context.Context, request *admin.SetCertificateSubjectRequest,
) (*admin.SetCertificateSubjectResponse, error) {
	_, err := a.GetStation(
		ctx, &admin.GetStationRequest{StationId: request.GetStationId()},
	)

	return new(admin.SetCertificateSubjectResponse), err
}

// SetSecurityProfile refuses the profile with certificates for a station
// without a subject.
func (a administration) SetSecurityProfile(
	ctx context.Context, request *admin.SetSecurityProfileRequest,
) (*admin.SetSecurityProfileResponse, error) {
	found, err := a.GetStation(
		ctx, &admin.GetStationRequest{StationId: request.GetStationId()},
	)
	if err != nil {
		return nil, err
	}

	station := found.GetStation()
	if request.GetSecurityProfile() == certificateProfile &&
		station.GetCertificateSubject() == nil {
		return nil, status.Error(codes.FailedPrecondition, "no subject")
	}

	station.SecurityProfile = request.GetSecurityProfile()

	return &admin.SetSecurityProfileResponse{Station: station}, nil
}

func (administration) SetAuthorizationKey(
	context.Context, *admin.SetAuthorizationKeyRequest,
) (*admin.SetAuthorizationKeyResponse, error) {
	return &admin.SetAuthorizationKeyResponse{
		AuthorizationKey:  new(MadeAuthorizationKey),
		BasicAuthPassword: new(MadeBasicAuthPassword),
	}, nil
}

func (a administration) DeleteStation(
	ctx context.Context, request *admin.DeleteStationRequest,
) (*admin.DeleteStationResponse, error) {
	_, err := a.GetStation(
		ctx, &admin.GetStationRequest{StationId: request.GetStationId()},
	)

	return new(admin.DeleteStationResponse), err
}

// reports is the Data API.
type reports struct {
	data.UnimplementedDataServiceServer
}

func (reports) GetState(
	_ context.Context, request *data.GetStateRequest,
) (*data.GetStateResponse, error) {
	reported, found := map[string]string{
		connected: reported16, "CS001": reported201,
	}[request.GetStationId()]
	if !found {
		return nil, errNoStation
	}

	answer := new(data.GetStateResponse)

	return answer, decode(reported, answer)
}

// commands is the Command API.
type commands struct {
	command.UnimplementedCommandServiceServer
}

// Reset answers for the one station in listed that is connected. The engine
// does not say whether another one exists.
func (commands) Reset(
	_ context.Context, request *command.ResetRequest,
) (*command.ResetResponse, error) {
	if request.GetStationId() != connected {
		return nil, status.Error(codes.Unavailable, "not connected")
	}

	answer := new(command.ResetResponse)
	answer.Status = types.ResetStatusEnumType_RESET_STATUS_ENUM_TYPE_ACCEPTED

	return answer, nil
}

// DialEngine starts an engine with four stations, and returns a connection to
// it: CP001 of OCPP 1.6, CS001 and CS002 of OCPP 2.0.1, and NEW, which never
// connected.
func DialEngine(t *testing.T) *grpc.ClientConn {
	t.Helper()

	listener, err := new(net.ListenConfig).Listen(
		t.Context(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer()
	admin.RegisterAdministrationServiceServer(server, new(administration))
	data.RegisterDataServiceServer(server, new(reports))
	command.RegisterCommandServiceServer(server, new(commands))

	go func() { _ = server.Serve(listener) }()

	t.Cleanup(server.Stop)

	return Dial(t, listener.Addr().String())
}

// Dial returns a connection to address that closes when the test ends.
func Dial(t *testing.T, address string) *grpc.ClientConn {
	t.Helper()

	conn, err := grpc.NewClient(
		address, grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}
