//go:build !unit && !integration

package ocpp16_test

import (
	"encoding/json"
	"net"
	"reflect"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/session/ocpp16"
	"github.com/evcorehq/ocppapi/events"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
)

const (
	stationID = "CP001"
	eventID   = "event-1"
	lastEvent = "event-0"
)

// engine sends one event after lastEvent.
type engine struct {
	events.UnimplementedEventsServiceServer

	event *events.Event
}

func (e *engine) Subscribe(
	request *events.SubscribeRequest,
	stream grpc.ServerStreamingServer[events.SubscribeResponse],
) error {
	if request.GetAfterEventId() != lastEvent {
		return nil
	}

	//nolint:wrapcheck // the test reads the status
	return stream.Send(&events.SubscribeResponse{Event: e.event})
}

// read returns what the source makes of an event of its version, given as JSON.
func read(t *testing.T, text string) session.Event {
	t.Helper()

	return readAny(t, `{"ocpp16": `+text+`}`)
}

// readAny is [read] for an event of any version.
func readAny(t *testing.T, text string) session.Event {
	t.Helper()

	served := new(engine)
	served.event = new(events.Event)

	err := protojson.Unmarshal([]byte(text), served.event)
	if err != nil {
		t.Fatal(err)
	}

	served.event.EventId = eventID
	served.event.StationId = stationID

	listener, err := new(net.ListenConfig).Listen(
		t.Context(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	server := grpc.NewServer()
	events.RegisterEventsServiceServer(server, served)

	go func() { _ = server.Serve(listener) }()

	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	next, err := ocpp16.NewSource(events.NewEventsServiceClient(conn)).
		Subscribe(t.Context(), lastEvent)
	if err != nil {
		t.Fatal(err)
	}

	event, err := next()
	if err != nil {
		t.Fatal(err)
	}

	_, err = next()
	if err == nil {
		t.Error("the end of the stream gives no error")
	}

	return event
}

// newUpdate returns the update in text, as JSON.
func newUpdate(t *testing.T, text string) *session.Update {
	t.Helper()

	update := new(session.Update)

	//nolint:musttag // only this test writes it as JSON
	err := json.Unmarshal([]byte(text), update)
	if err != nil {
		t.Fatal(err)
	}

	update.Protocol = session.OCPP16
	update.StationID = stationID

	return update
}

func TestSource_Start(t *testing.T) {
	t.Parallel()

	want := newUpdate(t, `{"TransactionID": "7", "ConnectorID": 2,
		"Token": "CARD-1", "StartedAt": "2026-12-26T10:00:00Z",
		"First": {"At": "2026-12-26T10:00:00Z", "WattHours": 1000},
		"Last": {"At": "2026-12-26T10:00:00Z", "WattHours": 1000}}`)

	got := read(t, `{"startTransaction": {
		"transactionId": 7, "connectorId": 2, "idTag": "CARD-1",
		"meterStart": 1000, "timestamp": "2026-12-26T10:00:00Z"}}`)
	if got.ID != eventID || !reflect.DeepEqual(got.Update, want) {
		t.Errorf("event = %+v, want %+v", got.Update, want)
	}
}

// Only the energy register of all phases at the outlet counts, in Wh or kWh.
func TestSource_MeterValues(t *testing.T) {
	t.Parallel()

	want := newUpdate(t, `{"TransactionID": "7", "OnlyExisting": true,
		"Last": {"At": "2026-12-26T12:00:00Z", "WattHours": 3500}}`)

	got := read(t, `{"meterValues": {"transactionId": 7, "meterValue": [
		{"timestamp": "2026-12-26T12:00:00Z", "sampledValue": [
			{"value": "3.5", "unit": "UNIT_OF_MEASURE_KWH"},
			{"value": "1", "phase": "PHASE_L1"},
			{"value": "2", "location": "LOCATION_INLET"},
			{"value": "3", "format": "VALUE_FORMAT_SIGNED_DATA"},
			{"value": "4", "unit": "UNIT_OF_MEASURE_W"},
			{"value": "5", "measurand": "MEASURAND_SOC"},
			{"value": "broken"}]},
		{"timestamp": "2026-12-26T11:00:00Z", "sampledValue": [
			{"value": "2000", "unit": "UNIT_OF_MEASURE_WH", "measurand":
				"MEASURAND_ENERGY_ACTIVE_IMPORT_REGISTER"}]}]}}`)
	if !reflect.DeepEqual(got.Update, want) {
		t.Errorf("update = %+v, want %+v", got.Update, want)
	}
}

func TestSource_Stop(t *testing.T) {
	t.Parallel()

	// The spec has the words of the reason in section 7.36.
	for reason, text := range map[string]string{
		"UNSPECIFIED":     "Local",
		"DE_AUTHORIZED":   "DeAuthorized",
		"EMERGENCY_STOP":  "EmergencyStop",
		"EV_DISCONNECTED": "EVDisconnected",
		"HARD_RESET":      "HardReset",
		"LOCAL":           "Local",
		"OTHER":           "Other",
		"POWER_LOSS":      "PowerLoss",
		"REBOOT":          "Reboot",
		"REMOTE":          "Remote",
		"SOFT_RESET":      "SoftReset",
		"UNLOCK_COMMAND":  "UnlockCommand",
	} {
		want := newUpdate(t, `{"TransactionID": "7", "OnlyExisting": true,
			"EndedAt": "2026-12-26T13:00:00Z", "StopReason": "`+text+`",
			"Last": {"At": "2026-12-26T13:00:00Z", "WattHours": 9000}}`)

		got := read(t, `{"stopTransaction": {
			"transactionId": 7, "meterStop": 9000,
			"timestamp": "2026-12-26T13:00:00Z",
			"reason": "REASON_`+reason+`"}}`)
		if !reflect.DeepEqual(got.Update, want) {
			t.Errorf("update = %+v, want %+v", got.Update, want)
		}
	}
}

func TestSource_NoSession(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		`{"connected": {}}`,
		`{"meterValues": {"connectorId": 1}}`,
	} {
		if got := read(t, text); got.Update != nil || got.ID != eventID {
			t.Errorf("%s: event = %+v, want no update", text, got)
		}
	}
}

// The one stream of the engine has the events of every version. The source
// passes on the id of another version, so that a restart goes on after it.
func TestSource_OtherVersion(t *testing.T) {
	t.Parallel()

	got := readAny(t, `{"ocpp201": {"transactionEvent": {"request": {
		"transactionInfo": {"transactionId": "tx-7"}}}}}`)
	if got.Update != nil || got.ID != eventID {
		t.Errorf("event = %+v, want no update", got)
	}
}
