//go:build !unit && !integration

package session_test

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/evcorehq/evcore/backend/internal/session"
)

var errAway = errors.New("away")

// The ids of the events. The store refuses the update of the second one.
const (
	firstID  = "1"
	secondID = "2"
	thirdID  = "3"
)

// engine ends each stream after one event.
type engine struct {
	opened time.Time
	// pauses are the seconds between the streams.
	pauses string
}

func (*engine) Protocol() session.Protocol { return session.OCPP16 }

func (e *engine) Subscribe(
	_ context.Context, after string,
) (session.Stream, error) {
	if !e.opened.IsZero() {
		e.pauses += time.Since(e.opened).String() + " "
	}

	e.opened = time.Now()

	next, ok := map[string]string{
		"": firstID, firstID: secondID, secondID: thirdID,
	}[after]
	if !ok {
		return nil, errAway
	}

	sent := false

	return func() (session.Event, error) {
		if sent {
			return session.Event{}, errAway
		}

		sent = true

		return session.Event{Update: new(session.Update), ID: next}, nil
	}, nil
}

// table keeps the ids of the events.
type table struct {
	last    string
	updated []string
}

func (s *table) LastEvent(
	context.Context, session.Protocol,
) (string, error) {
	return s.last, nil
}

func (s *table) Apply(
	_ context.Context, _ session.Protocol, event session.Event,
) error {
	if event.Update != nil && event.ID == secondID {
		return session.ErrRefused
	}

	if event.Update != nil {
		s.updated = append(s.updated, event.ID)
	}

	s.last = event.ID

	return nil
}

// A new stream continues after the last event, a refused event does not stop
// the next ones, and the pause grows while nothing arrives.
func TestFollower_Run(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const (
			testTime = 2 * time.Minute
			pauses   = "1s 1s 1s 2s 4s 8s 16s 30s 30s "
		)

		source, store := new(engine), new(table)

		ctx, cancel := context.WithTimeout(t.Context(), testTime)
		defer cancel()

		session.NewFollower(source, store, slog.New(slog.DiscardHandler)).
			Run(ctx)

		want := []string{firstID, thirdID}
		if !slices.Equal(store.updated, want) || store.last != thirdID {
			t.Errorf("updated = %q, last = %q; want %q and %q",
				store.updated, store.last, want, thirdID)
		}

		if source.pauses != pauses {
			t.Errorf("pauses = %q, want %q", source.pauses, pauses)
		}
	})
}
