//go:build !unit && !integration

package station_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/station"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	nobody   = "nobody"
	vendor   = "Acme"
	pageSize = 10

	withoutPassword, withPassword   = 0, 1
	noEVSE, firstEVSE               = 0, 1
	firstConnector, secondConnector = 1, 2
)

func TestDirectory_List(t *testing.T) {
	t.Parallel()

	moment, err := time.Parse(time.RFC3339, "2026-12-26T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}

	got, err := station.NewDirectory(testutil.DialEngine(t)).
		List(t.Context(), "", pageSize)
	if err != nil {
		t.Fatal(err)
	}

	first := station.Station{
		ID: "CP001", Protocol: "ocpp1.6", Connected: true,
		SecurityProfile: withoutPassword, Boot: &station.Boot{
			Vendor: vendor, Model: "One", SerialNumber: "S1", Firmware: "",
		},
		Subject: nil,
		Connectors: []station.Connector{{
			ReportedAt: moment, Status: "SuspendedEV", EVSEID: noEVSE,
			ConnectorID: firstConnector,
		}},
	}
	// Another version has the same form.
	second := station.Station{
		ID: "CS001", Protocol: "ocpp2.0.1", Connected: false,
		SecurityProfile: withPassword, Boot: &station.Boot{
			Vendor: vendor, Model: "Two", SerialNumber: "", Firmware: "1.2",
		},
		Subject: &station.Subject{SerialNumber: "S2", Organization: vendor},
		Connectors: []station.Connector{{
			ReportedAt: moment, Status: "Occupied", EVSEID: firstEVSE,
			ConnectorID: secondConnector,
		}},
	}

	var booting, unseen station.Station

	booting.ID, booting.Protocol = "CS002", "ocpp2.0.1"
	unseen.ID = "NEW"

	want := station.Page{Next: "more", Stations: []station.Station{
		first, second, booting, unseen,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("List = %+v, want %+v", got, want)
	}
}

func TestDirectory_Create(t *testing.T) {
	t.Parallel()

	request := new(admin.CreateStationRequest)
	request.StationId = "CP002"
	request.SecurityProfile = withPassword

	got, key, err := station.NewDirectory(testutil.DialEngine(t)).
		Create(t.Context(), request)
	if err != nil || got.ID != "CP002" || key != testutil.MadePassword {
		t.Errorf("Create = %+v, %q, %v", got, key, err)
	}
}

// The caller can read the gRPC code of each error.
func TestDirectory_KeepsTheCode(t *testing.T) {
	t.Parallel()

	stations := station.NewDirectory(testutil.DialEngine(t))

	_, err := stations.Get(t.Context(), nobody)
	if status.Code(err) != codes.NotFound {
		t.Errorf("Get: %v", err)
	}

	err = stations.Delete(t.Context(), nobody)
	if status.Code(err) != codes.NotFound {
		t.Errorf("Delete: %v", err)
	}

	existing := new(admin.CreateStationRequest)
	existing.StationId = "CP001"

	_, _, err = stations.Create(t.Context(), existing)
	if status.Code(err) != codes.AlreadyExists {
		t.Errorf("Create: %v", err)
	}

	away := station.NewDirectory(testutil.Dial(t, "127.0.0.1:1"))

	_, err = away.List(t.Context(), "", pageSize)
	if status.Code(err) != codes.Unavailable {
		t.Errorf("List: %v", err)
	}
}
