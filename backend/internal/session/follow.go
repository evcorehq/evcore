package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// firstRetry and lastRetry bound the wait before [Follower.Run] opens the
// stream again. Each failure doubles it.
const (
	firstRetry = time.Second
	lastRetry  = 30 * time.Second
	// growth is the factor of the wait after each failure.
	growth = 2
)

// Event is one event of the engine.
type Event struct {
	// Update is nil when the event says nothing about a session.
	Update *Update
	ID     string
}

// Stream returns the next event. It waits for one, until the stream ends.
type Stream func() (Event, error)

// Source is the events of the stations of one OCPP version.
type Source interface {
	Protocol() Protocol
	// Subscribe streams every event after the one with the id. An empty id
	// starts with the oldest event.
	Subscribe(ctx context.Context, after string) (Stream, error)
}

// Store keeps the sessions, and the last event that they hold.
type Store interface {
	// LastEvent returns the id of the last event, or an empty text.
	LastEvent(ctx context.Context, protocol Protocol) (string, error)
	// Apply saves the update and the id of the event together, or neither of
	// them. It returns [ErrRefused] when it can never save the update.
	Apply(ctx context.Context, protocol Protocol, event Event) error
}

// Follower keeps the sessions of one OCPP version up to date. Build it with
// [NewFollower].
type Follower struct {
	source Source
	store  Store
	wait   func(ctx context.Context, pause time.Duration)
	logger *slog.Logger
}

// NewFollower returns a Follower that saves the events of source in store.
func NewFollower(source Source, store Store, logger *slog.Logger) *Follower {
	return &Follower{
		source: source, store: store, wait: wait,
		logger: logger.With(slog.String("protocol", string(source.Protocol()))),
	}
}

// Run saves the events until ctx ends. When the engine or the database fails,
// it tries again after the last event that it saved.
func (f *Follower) Run(ctx context.Context) {
	pause := firstRetry

	for ctx.Err() == nil {
		saved, err := f.follow(ctx)
		if ctx.Err() != nil {
			return
		}

		if saved {
			pause = firstRetry
		}

		f.logger.WarnContext(ctx, "the events of the engine stopped",
			slog.Any("error", err), slog.Duration("retry", pause))
		f.wait(ctx, pause)

		pause = min(pause*growth, lastRetry)
	}
}

// follow saves the events of one stream until it fails, and reports whether
// it saved any.
func (f *Follower) follow(ctx context.Context) (bool, error) {
	// The end of ctx frees the stream when the database fails.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	last, err := f.store.LastEvent(ctx, f.source.Protocol())
	if err != nil {
		return false, fmt.Errorf("read the last event: %w", err)
	}

	next, err := f.source.Subscribe(ctx, last)
	if err != nil {
		return false, fmt.Errorf("subscribe: %w", err)
	}

	for saved := false; ; saved = true {
		event, err := next()
		if err != nil {
			return saved, fmt.Errorf("read an event: %w", err)
		}

		err = f.save(ctx, event)
		if err != nil {
			return saved, fmt.Errorf("save event %s: %w", event.ID, err)
		}
	}
}

// save applies event. It skips an update that the store refuses, because one
// bad event must not stop the sessions of every station.
func (f *Follower) save(ctx context.Context, event Event) error {
	err := f.store.Apply(ctx, f.source.Protocol(), event)
	if !errors.Is(err, ErrRefused) {
		return err //nolint:wrapcheck // the caller names the event
	}

	f.logger.ErrorContext(ctx, "skipped an event",
		slog.String("event", event.ID), slog.Any("error", err))

	//nolint:wrapcheck // the caller names the event
	return f.store.Apply(
		ctx, f.source.Protocol(), Event{Update: nil, ID: event.ID},
	)
}

// wait returns after pause, or when ctx ends.
func wait(ctx context.Context, pause time.Duration) {
	select {
	case <-time.After(pause):
	case <-ctx.Done():
	}
}
