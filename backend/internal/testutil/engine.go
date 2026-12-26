package testutil

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/ocppapi/ocpp16/command"
	data16 "github.com/evcorehq/ocppapi/ocpp16/data"
	data201 "github.com/evcorehq/ocppapi/ocpp201/data"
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
	reported16 = `{"chargePoint": {
		"bootNotification": {"chargePointVendor": "Acme",
			"chargePointModel": "One", "chargeBoxSerialNumber": "S1"},
		"connectors": [
			{"connectorId": 1, "statusReceivedAt": "2026-12-26T10:00:00Z",
				"statusNotification": {"connectorId": 1,
					"status": "CHARGE_POINT_STATUS_SUSPENDED_EV"}},
			{"connectorId": 2}]}}`
	reported201 = `{"chargingStation": {
		"bootNotification": {"chargingStation": {"vendorName": "Acme",
			"model": "Two", "firmwareVersion": "1.2"}},
		"connectors": [{"receivedAt": "2026-12-26T10:00:00Z",
			"statusNotification": {"evseId": 1, "connectorId": 2,
				"connectorStatus": "CONNECTOR_STATUS_ENUM_TYPE_OCCUPIED"}}]}}`
)

// MadePassword is the password that the engine of the tests makes for each new
// station with security profile 1.
const MadePassword = "0123456789abcdef0123456789abcdef"

// The security profiles of a station with a password, and of one with a
// certificate.
const (
	passwordProfile    = 1
	certificateProfile = 3
)

// withoutBoot is the station in listed that connected but did not boot.
const withoutBoot = "CS002"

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
		answer.AuthorizationKey = new(MadePassword)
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
		AuthorizationKey: new(MadePassword),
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

// reports16 is the Data API of OCPP 1.6.
type reports16 struct {
	data16.UnimplementedDataServiceServer
}

func (reports16) GetChargePoint(
	context.Context, *data16.GetChargePointRequest,
) (*data16.GetChargePointResponse, error) {
	answer := new(data16.GetChargePointResponse)

	return answer, decode(reported16, answer)
}

// reports201 is the Data API of OCPP 2.0.1.
type reports201 struct {
	data201.UnimplementedDataServiceServer
}

func (reports201) GetChargingStation(
	_ context.Context, request *data201.GetChargingStationRequest,
) (*data201.GetChargingStationResponse, error) {
	if request.GetStationId() == withoutBoot {
		return nil, errNoStation
	}

	answer := new(data201.GetChargingStationResponse)

	return answer, decode(reported201, answer)
}

// commands is the Command API of OCPP 1.6.
type commands struct {
	command.UnimplementedCommandServiceServer
}

func (commands) Reset(
	context.Context, *command.ResetRequest,
) (*command.ResetResponse, error) {
	return &command.ResetResponse{
		Status: command.ResetStatus_RESET_STATUS_ACCEPTED,
	}, nil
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
	data16.RegisterDataServiceServer(server, new(reports16))
	data201.RegisterDataServiceServer(server, new(reports201))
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
