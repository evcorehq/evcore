//go:build !unit && !functional

package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/ocppapi/events"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
)

// The events of one charge in OCPP 1.6, as JSON.
const (
	startEvent = `{"eventId": "event-1", "stationId": "CP001",
		"ocpp16": {"startTransaction": {"transactionId": 7,
			"idTag": "CARD-1", "meterStart": 1000,
			"timestamp": "2026-12-26T10:00:00Z"}}}`
	stopEvent = `{"eventId": "event-2", "stationId": "CP001",
		"ocpp16": {"stopTransaction": {"transactionId": 7,
			"meterStop": 2500, "timestamp": "2026-12-26T11:00:00Z"}}}`
)

// engine is an Events API.
type engine struct {
	events.UnimplementedEventsServiceServer

	// asked gets the token and the last event of each subscription.
	asked chan string
}

// Subscribe sends one event and then none, as in the middle of a charge.
func (e *engine) Subscribe(
	request *events.SubscribeRequest,
	stream grpc.ServerStreamingServer[events.SubscribeResponse],
) error {
	text := startEvent
	if request.GetAfterEventId() != "" {
		text = stopEvent
	}

	event := new(events.Event)

	err := protojson.Unmarshal([]byte(text), event)
	if err != nil {
		return err //nolint:wrapcheck // the program reads the status
	}

	err = stream.Send(&events.SubscribeResponse{Event: event})
	if err != nil {
		return err //nolint:wrapcheck // the program reads the status
	}

	authorization := metadata.ValueFromIncomingContext(
		stream.Context(), "authorization",
	)
	e.asked <- fmt.Sprint(authorization, request.GetAfterEventId())

	<-stream.Context().Done()

	return nil
}

// serveEngine starts an engine and returns it with its address.
func serveEngine(t *testing.T) (*engine, string) {
	t.Helper()

	served := new(engine)
	served.asked = make(chan string)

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

	return served, listener.Addr().String()
}

// listsSession waits until "session list" prints a line with the words of
// want.
func listsSession(t *testing.T, getenv func(string) string, want string) {
	t.Helper()

	const pause = 20 * time.Millisecond

	var out string

	for deadline := time.Now().Add(stopTimeout); time.Now().Before(deadline); {
		var err error

		out, err = runCommand(t, getenv, "session list")
		if err != nil {
			t.Fatal(err)
		}

		if strings.Contains(strings.Join(strings.Fields(out), " "), want) {
			return
		}

		time.Sleep(pause)
	}

	t.Errorf("sessions = %q, want %q", out, want)
}

// savesEvent waits until the followers of both versions saved the event with
// the id of want as their last one.
func savesEvent(t *testing.T, getenv func(string) string, want string) {
	t.Helper()

	conn, err := sql.Open("pgx", getenv(envDatabaseURL))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	store := postgres.NewSessions(conn)
	waitForEvent(t, store, session.OCPP16, want)
	waitForEvent(t, store, session.OCPP201, want)
}

// waitForEvent waits until want is the last event of the protocol.
func waitForEvent(
	t *testing.T, store *postgres.Sessions, protocol session.Protocol,
	want string,
) {
	t.Helper()

	const pause = 20 * time.Millisecond

	var last string

	for deadline := time.Now().Add(stopTimeout); time.Now().Before(deadline); {
		var err error

		last, err = store.LastEvent(t.Context(), protocol)
		if err != nil {
			t.Fatal(err)
		}

		if last == want {
			return
		}

		time.Sleep(pause)
	}

	t.Errorf("last event of %s = %q, want %q", protocol, last, want)
}

// followOnce runs the program until it lists the session and saved the event
// for both versions. It returns what the two followers asked the engine.
func followOnce(
	t *testing.T, served *engine, getenv func(string) string,
	want, event string,
) []string {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error)

	go func() { done <- run(ctx, nil, getenv, io.Discard, io.Discard) }()

	asked := []string{<-served.asked, <-served.asked}

	listsSession(t, getenv, want)
	savesEvent(t, getenv, event)
	cancel()

	err := <-done
	if err != nil {
		t.Error(err)
	}

	return asked
}

// A restart in the middle of a charge loses nothing.
func TestRun_FollowsTheSessions(t *testing.T) {
	t.Parallel()

	served, address := serveEngine(t)
	settings := newEnvironment(t)
	getenv := func(name string) string {
		if name == envEngineAddress {
			return address
		}

		return settings(name)
	}

	const (
		started = "CP001 ocpp1.6 7 CARD-1 2026-12-26T10:00:00Z "
		bearer  = "[Bearer " + apiToken + "]"
	)

	asked := followOnce(t, served, getenv, started+"- 0 -", "event-1")
	if want := []string{bearer, bearer}; !slices.Equal(asked, want) {
		t.Errorf("the program asked %q, want %q", asked, want)
	}

	asked = followOnce(
		t, served, getenv, started+"2026-12-26T11:00:00Z 1500 Local",
		"event-2",
	)

	resumed := bearer + "event-1"
	if want := []string{resumed, resumed}; !slices.Equal(asked, want) {
		t.Errorf("after a restart, the program asked %q, want %q", asked, want)
	}
}
