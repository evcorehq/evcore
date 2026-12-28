package postgres

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/jackc/pgx/v5/pgconn"
)

// Sessions is the table of the charging sessions. Build it with
// [NewSessions]. It is safe for concurrent use.
type Sessions struct {
	conn    *sql.DB
	queries *gen.Queries
}

var _ session.Store = (*Sessions)(nil)

// NewSessions returns the session table of conn. Run [Migrate] first.
func NewSessions(conn *sql.DB) *Sessions {
	return &Sessions{conn: conn, queries: gen.New(conn)}
}

// LastEvent implements [session.Store].
func (s *Sessions) LastEvent(
	ctx context.Context, protocol session.Protocol,
) (string, error) {
	last, err := s.queries.GetLastEvent(ctx, string(protocol))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("postgres: get last event: %w", err)
	}

	return last, nil
}

// Apply implements [session.Store].
func (s *Sessions) Apply(
	ctx context.Context, protocol session.Protocol, event session.Event,
) error {
	transaction, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}
	defer transaction.Rollback() //nolint:errcheck // Commit reports the error

	queries := s.queries.WithTx(transaction)

	if event.Update != nil {
		err = queries.UpdateSession(ctx, toSessionRow(event.Update))
		if err != nil {
			return updateError(err)
		}
	}

	err = queries.SetLastEvent(ctx, gen.SetLastEventParams{
		Protocol: string(protocol), EventID: event.ID,
	})
	if err != nil {
		return fmt.Errorf("postgres: set last event: %w", err)
	}

	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("postgres: commit session: %w", err)
	}

	return nil
}

// List returns the sessions that the filter selects, the newest first.
func (s *Sessions) List(
	ctx context.Context, filter session.Filter,
) ([]session.Session, error) {
	sites, err := toList(filter.Scope.Sites)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListSessions(ctx, gen.ListSessionsParams{
		EverySite: filter.Scope.Every, Sites: sites,
		Before: cmp.Or(filter.Before, math.MaxInt64), Maximum: filter.Maximum,
		StationID: filter.StationID, OnlyOpen: filter.OnlyOpen,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list sessions: %w", err)
	}

	sessions := make([]session.Session, len(rows))
	for index, row := range rows {
		sessions[index] = fromSessionRow(row.CsmsSession, row.SiteID)
	}

	return sessions, nil
}

// updateError returns err, as a [session.ErrRefused] when the values are the
// reason: the classes "data exception" and "integrity constraint violation".
func updateError(err error) error {
	const dataException, constraintViolation = "22", "23"

	refused, ok := errors.AsType[*pgconn.PgError](err)
	if ok && (strings.HasPrefix(refused.Code, dataException) ||
		strings.HasPrefix(refused.Code, constraintViolation)) {
		return fmt.Errorf("%w: %w", session.ErrRefused, err)
	}

	return fmt.Errorf("postgres: update session: %w", err)
}

func toSessionRow(update *session.Update) gen.UpdateSessionParams {
	first, firstAt := toReading(update.First)
	last, lastAt := toReading(update.Last)

	return gen.UpdateSessionParams{
		Protocol:       string(update.Protocol),
		StationID:      update.StationID,
		TransactionID:  update.TransactionID,
		EvseID:         toNullInt(update.EVSEID),
		ConnectorID:    toNullInt(update.ConnectorID),
		Token:          toNullText(update.Token),
		StartedAt:      toNullTime(update.StartedAt),
		EndedAt:        toNullTime(update.EndedAt),
		StopReason:     toNullText(update.StopReason),
		FirstReading:   first,
		FirstReadingAt: firstAt,
		LastReading:    last,
		LastReadingAt:  lastAt,
		OnlyExisting:   update.OnlyExisting,
	}
}

func fromSessionRow(row gen.CsmsSession, siteID int64) session.Session {
	return session.Session{
		ID: row.ID, SiteID: siteID,
		Facts: session.Facts{
			StartedAt:   row.StartedAt.Time,
			EndedAt:     row.EndedAt.Time,
			First:       fromReading(row.FirstReading, row.FirstReadingAt),
			Last:        fromReading(row.LastReading, row.LastReadingAt),
			Token:       row.Token.String,
			StopReason:  row.StopReason.String,
			EVSEID:      row.EvseID.Int32,
			ConnectorID: row.ConnectorID.Int32,
		},
		Key: session.Key{
			Protocol:      session.Protocol(row.Protocol),
			StationID:     row.StationID,
			TransactionID: row.TransactionID,
		},
	}
}

func toReading(reading *session.Reading) (sql.NullInt64, sql.NullTime) {
	var known session.Reading
	if reading != nil {
		known = *reading
	}

	return sql.NullInt64{Int64: known.WattHours, Valid: reading != nil},
		sql.NullTime{Time: known.At, Valid: reading != nil}
}

func fromReading(
	wattHours sql.NullInt64, readAt sql.NullTime,
) *session.Reading {
	if !wattHours.Valid {
		return nil
	}

	return &session.Reading{At: readAt.Time, WattHours: wattHours.Int64}
}

func toNullInt(value int32) sql.NullInt32 {
	const notKnown = 0

	return sql.NullInt32{Int32: value, Valid: value != notKnown}
}

func toNullText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func toNullTime(value time.Time) sql.NullTime {
	return sql.NullTime{Time: value, Valid: !value.IsZero()}
}
