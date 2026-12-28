//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
)

const (
	protocol    = session.OCPP16
	maxSessions = 10
	eventID     = "event-1"
	connectorID = 2
	noSessions  = 0
	firstID     = 1
)

// at returns a reading that a station took some minutes after the start.
func at(minutes, wattHours int64) *session.Reading {
	const (
		start     = 1_800_000_000 // in January 2027
		perMinute = 60
		noNanos   = 0
	)

	return &session.Reading{
		At:        time.Unix(start+minutes*perMinute, noNanos).UTC(),
		WattHours: wattHours,
	}
}

func newFilter() session.Filter {
	var filter session.Filter

	filter.Scope = user.Everywhere()
	filter.Maximum = maxSessions

	return filter
}

func newUpdate() *session.Update {
	update := new(session.Update)
	update.Protocol = protocol
	update.StationID = "CP001"
	update.TransactionID = "7"

	return update
}

// charge returns the updates of one session, and the session.
func charge() ([]*session.Update, session.Session) {
	const (
		atStart, early, late                  = 0, 1, 2
		startEnergy, energy, more, lastEnergy = 1000, 1100, 1200, 1300
	)

	start := newUpdate()
	start.ConnectorID = connectorID
	start.Token = "CARD-1"
	start.First = at(atStart, startEnergy)
	start.Last = start.First
	start.StartedAt = start.First.At

	middle := newUpdate()
	middle.First = at(early, energy)
	middle.Last = at(late, more)

	// The clock of the station went back before the end.
	end := newUpdate()
	end.StopReason = "Local"
	end.Last = at(early, lastEnergy)
	end.EndedAt = end.Last.At

	want := session.Session{
		Facts:  start.Facts,
		Key:    start.Key,
		ID:     firstID,
		SiteID: user.NoSite,
	}
	want.EndedAt, want.StopReason, want.Last = end.EndedAt, end.StopReason,
		end.Last

	return []*session.Update{start, middle, end}, want
}

// apply saves updates, and returns the sessions with their times in UTC:
// PostgreSQL returns another zone.
func apply(t *testing.T, updates ...*session.Update) []session.Session {
	t.Helper()

	sessions := postgres.NewSessions(testdb.Pool(t))

	for _, update := range updates {
		err := sessions.Apply(
			t.Context(), protocol, session.Event{Update: update, ID: eventID},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	found, err := sessions.List(t.Context(), newFilter())
	if err != nil {
		t.Fatal(err)
	}

	if len(found) == noSessions {
		return nil
	}

	for index := range found {
		charge := &found[index]
		charge.StartedAt = charge.StartedAt.UTC()
		charge.EndedAt = charge.EndedAt.UTC()
		charge.First.At = charge.First.At.UTC()
		charge.Last.At = charge.Last.At.UTC()
	}

	return found
}

// The updates give the same session in any order, and also twice.
func TestSessions_Apply(t *testing.T) {
	t.Parallel()

	updates, charged := charge()
	want := []session.Session{charged}
	reversed := slices.Clone(updates)
	slices.Reverse(reversed)

	for name, order := range map[string][]*session.Update{
		"in order": updates,
		"reversed": reversed,
		"twice":    slices.Concat(updates, updates),
	} {
		got := apply(t, order...)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: List = %+v, want %+v", name, got, want)
		}
	}
}

func TestSessions_OnlyExisting(t *testing.T) {
	t.Parallel()

	update := newUpdate()
	update.OnlyExisting = true

	got := apply(t, update)
	if got != nil {
		t.Errorf("List = %+v, want none", got)
	}
}

// Each protocol has its own last event, and a refused update leaves it as it
// is.
func TestSessions_LastEvent(t *testing.T) {
	t.Parallel()

	sessions := postgres.NewSessions(testdb.Pool(t))

	err := sessions.Apply(
		t.Context(), protocol, session.Event{Update: nil, ID: eventID},
	)
	if err != nil {
		t.Fatal(err)
	}

	refused := newUpdate()
	refused.Token = "\x00"

	err = sessions.Apply(
		t.Context(), protocol, session.Event{Update: refused, ID: "event-2"},
	)
	if !errors.Is(err, session.ErrRefused) {
		t.Errorf("Apply: error = %v, want ErrRefused", err)
	}

	for protocol, want := range map[session.Protocol]string{
		session.OCPP16: eventID, session.OCPP201: "",
	} {
		got, err := sessions.LastEvent(t.Context(), protocol)
		if err != nil || got != want {
			t.Errorf("%s: LastEvent = %q, %v; want %q",
				protocol, got, err, want)
		}
	}
}
