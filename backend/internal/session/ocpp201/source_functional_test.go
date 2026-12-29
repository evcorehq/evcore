//go:build !unit && !integration

package ocpp201_test

import (
	"encoding/json"
	"net"
	"reflect"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/session/ocpp201"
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

	return readAny(t, `{"ocpp201": `+text+`}`)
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

	next, err := ocpp201.NewSource(events.NewEventsServiceClient(conn)).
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

	update.Protocol = session.OCPP201
	update.StationID = stationID

	return update
}

// transactionEvent returns an event with fields of a TransactionEventRequest.
func transactionEvent(fields string) string {
	return `{"transactionEvent": {"request": {` + fields + `}}}`
}

func TestSource_Started(t *testing.T) {
	t.Parallel()

	want := newUpdate(t, `{"TransactionID": "tx-7", "EVSEID": 1,
		"ConnectorID": 2, "Token": "CARD-1",
		"StartedAt": "2026-12-26T10:00:00Z",
		"First": {"At": "2026-12-26T10:00:00Z", "WattHours": 1000},
		"Last": {"At": "2026-12-26T10:00:00Z", "WattHours": 1000}}`)

	got := read(t, transactionEvent(`
		"eventType": "TRANSACTION_EVENT_ENUM_TYPE_STARTED",
		"timestamp": "2026-12-26T10:00:00Z",
		"transactionInfo": {"transactionId": "tx-7"},
		"evse": {"id": 1, "connectorId": 2},
		"idToken": {"idToken": "CARD-1"},
		"meterValue": [{"timestamp": "2026-12-26T10:00:00Z",
			"sampledValue": [{"value": "1000"}]}]`))
	if got.ID != eventID || !reflect.DeepEqual(got.Update, want) {
		t.Errorf("event = %+v, want %+v", got.Update, want)
	}
}

// Only the energy register of all phases at the outlet counts, in Wh or kWh.
func TestSource_Updated(t *testing.T) {
	t.Parallel()

	want := newUpdate(t, `{"TransactionID": "tx-7",
		"First": {"At": "2026-12-26T11:00:00Z", "WattHours": 2000},
		"Last": {"At": "2026-12-26T12:00:00Z", "WattHours": 3500}}`)

	got := read(t, transactionEvent(`
		"eventType": "TRANSACTION_EVENT_ENUM_TYPE_UPDATED",
		"timestamp": "2026-12-26T12:00:00Z",
		"transactionInfo": {"transactionId": "tx-7"},
		"meterValue": [
			{"timestamp": "2026-12-26T12:00:00Z", "sampledValue": [
				{"value": "3.5", "unitOfMeasure": {"unit": "kWh"}},
				{"value": "1", "phase": "PHASE_ENUM_TYPE_L1"},
				{"value": "2", "location": "LOCATION_ENUM_TYPE_INLET"},
				{"value": "3", "unitOfMeasure": {"unit": "W"}},
				{"value": "4", "measurand": "MEASURAND_ENUM_TYPE_SOC"}]},
			{"timestamp": "2026-12-26T11:00:00Z", "sampledValue": [
				{"value": "20", "unitOfMeasure": {"multiplier": 2}}]}]`))
	if !reflect.DeepEqual(got.Update, want) {
		t.Errorf("update = %+v, want %+v", got.Update, want)
	}
}

// The token that stops the charge is not the one that charged.
func TestSource_Ended(t *testing.T) {
	t.Parallel()

	for reason, text := range map[string]string{
		"": "Local",
		`, "stoppedReason": "REASON_ENUM_TYPE_EV_DISCONNECTED"`: "" +
			"EVDisconnected",
		`, "stoppedReason": 99`: "Other",
	} {
		want := newUpdate(t, `{"TransactionID": "tx-7",
			"EndedAt": "2026-12-26T13:00:00Z", "StopReason": "`+text+`"}`)

		got := read(t, transactionEvent(`
			"eventType": "TRANSACTION_EVENT_ENUM_TYPE_ENDED",
			"triggerReason": "TRIGGER_REASON_ENUM_TYPE_STOP_AUTHORIZED",
			"timestamp": "2026-12-26T13:00:00Z",
			"idToken": {"idToken": "CARD-2"},
			"transactionInfo": {"transactionId": "tx-7"`+reason+`}`))
		if !reflect.DeepEqual(got.Update, want) {
			t.Errorf("update = %+v, want %+v", got.Update, want)
		}
	}
}

func TestSource_NoSession(t *testing.T) {
	t.Parallel()

	got := read(t, `{"connected": {}}`)
	if got.Update != nil || got.ID != eventID {
		t.Errorf("event = %+v, want no update", got)
	}
}

// The one stream of the engine has the events of every version. The source
// passes on the id of another version, so that a restart goes on after it.
func TestSource_OtherVersion(t *testing.T) {
	t.Parallel()

	got := readAny(t, `{"ocpp16": {"startTransaction": {"transactionId": 7}}}`)
	if got.Update != nil || got.ID != eventID {
		t.Errorf("event = %+v, want no update", got)
	}
}
