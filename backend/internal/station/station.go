// Package station reads and changes the charging stations, which the OCPP
// engine keeps. A station has the same form for every OCPP version.
//
// Nothing about a station is in the database of the CSMS, except its site and
// its certificate. A [Directory] asks the engine each time. The engine tells
// the password of a station only once, when it makes it, so [Directory.Create]
// and [Directory.Secure] return it.
package station

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/evcorehq/ocppapi/admin"
	data16 "github.com/evcorehq/ocppapi/ocpp16/data"
	data201 "github.com/evcorehq/ocppapi/ocpp201/data"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// The subprotocols of the versions that the engine has data of.
const (
	protocol16  = "ocpp1.6"
	protocol201 = "ocpp2.0.1"
)

// Station is a charging station.
type Station struct {
	// Boot is nil until the station sends its first BootNotification.
	Boot *Boot
	// Subject is nil for a station that needs no certificate.
	Subject *Subject
	ID      string
	// Protocol is the subprotocol of the last connection, such as ocpp1.6.
	// It is empty until the station connects.
	Protocol        string
	Connectors      []Connector
	SecurityProfile int32
	Connected       bool
}

// Boot is what a station says about itself when it starts.
type Boot struct {
	Vendor       string
	Model        string
	SerialNumber string
	Firmware     string
}

// Connector is a connector with the last status that the station reported.
type Connector struct {
	ReportedAt time.Time
	// Status is in the words of the OCPP version.
	Status string
	// EVSEID is 0 in OCPP 1.6, which has connectors only.
	EVSEID int32
	// ConnectorID 0 is the whole station in OCPP 1.6.
	ConnectorID int32
}

// Page is a part of the stations.
type Page struct {
	// Next is the token of the next page, or empty for the last one.
	Next     string
	Stations []Station
}

// Directory is the stations of an engine. Build it with [NewDirectory]. It is
// safe for concurrent use. Its errors have the gRPC status of the engine.
type Directory struct {
	stations admin.AdministrationServiceClient
	points16 data16.DataServiceClient
	points   data201.DataServiceClient
}

// NewDirectory returns the stations of the engine that conn reaches.
func NewDirectory(conn grpc.ClientConnInterface) *Directory {
	return &Directory{
		stations: admin.NewAdministrationServiceClient(conn),
		points16: data16.NewDataServiceClient(conn),
		points:   data201.NewDataServiceClient(conn),
	}
}

// Get returns one station.
func (d *Directory) Get(ctx context.Context, id string) (Station, error) {
	answer, err := d.stations.GetStation(
		ctx, &admin.GetStationRequest{StationId: id},
	)
	if err != nil {
		return Station{}, fmt.Errorf("get station: %w", err)
	}

	return d.complete(ctx, answer.GetStation())
}

// List returns at most size stations, ordered by their ids. token is the one
// of the page before, or empty.
func (d *Directory) List(
	ctx context.Context, token string, size int32,
) (Page, error) {
	answer, err := d.stations.ListStations(
		ctx, &admin.ListStationsRequest{PageSize: size, PageToken: token},
	)
	if err != nil {
		return Page{}, fmt.Errorf("list stations: %w", err)
	}

	page := Page{
		Next:     answer.GetNextPageToken(),
		Stations: make([]Station, len(answer.GetStations())),
	}

	for index, found := range answer.GetStations() {
		page.Stations[index], err = d.complete(ctx, found)
		if err != nil {
			return Page{}, err
		}
	}

	return page, nil
}

// Create adds a station, and returns it with the password that the engine
// made, if any. The engine tells the password only here.
func (d *Directory) Create(
	ctx context.Context, request *admin.CreateStationRequest,
) (Station, string, error) {
	answer, err := d.stations.CreateStation(ctx, request)
	if err != nil {
		return Station{}, "", fmt.Errorf("create station: %w", err)
	}

	return fromEngine(answer.GetStation()), answer.GetAuthorizationKey(), nil
}

// Delete removes a station and closes its connection.
func (d *Directory) Delete(ctx context.Context, id string) error {
	_, err := d.stations.DeleteStation(
		ctx, &admin.DeleteStationRequest{StationId: id},
	)
	if err != nil {
		return fmt.Errorf("delete station: %w", err)
	}

	return nil
}

// complete returns the station with what it reported.
func (d *Directory) complete(
	ctx context.Context, found *admin.Station,
) (Station, error) {
	var (
		station = fromEngine(found)
		err     error
	)

	switch {
	case strings.HasPrefix(station.Protocol, protocol16):
		err = d.add16(ctx, &station)
	case station.Protocol == protocol201:
		err = d.add201(ctx, &station)
	default:
	}

	// A station that connected but did not boot yet has no data.
	if err != nil && status.Code(err) != codes.NotFound {
		return Station{}, fmt.Errorf("get what a station reported: %w", err)
	}

	return station, nil
}

func fromEngine(found *admin.Station) Station {
	return Station{
		Boot: nil, Subject: subjectOf(found.GetCertificateSubject()),
		ID: found.GetStationId(), Protocol: found.GetSubprotocol(),
		Connectors: nil, SecurityProfile: found.GetSecurityProfile(),
		Connected: found.GetConnected(),
	}
}
