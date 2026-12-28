package main

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/session"
	session16 "github.com/evcorehq/evcore/backend/internal/session/ocpp16"
	session201 "github.com/evcorehq/evcore/backend/internal/session/ocpp201"
	"github.com/evcorehq/evcore/backend/internal/user"
	events16 "github.com/evcorehq/ocppapi/ocpp16/events"
	events201 "github.com/evcorehq/ocppapi/ocpp201/events"
	"github.com/evcorehq/reference-csms/engineapi"
	"google.golang.org/grpc"
)

const (
	defaultEngineAddress = "127.0.0.1:8080"
	// maxSessions is how many sessions "session list" prints.
	maxSessions = 50
	// unknown stands for a value that no event told.
	unknown = "-"
	decimal = 10
)

// dialEngine returns a connection to the engine API. It connects at the first
// call.
func dialEngine(getenv func(string) string) (*grpc.ClientConn, error) {
	if getenv(envAPIToken) == "" {
		return nil, settingError(envAPIToken, errRequired)
	}

	engine, err := engineapi.Dial(engineapi.Config{
		Address: cmp.Or(
			getenv(envEngineAddress), getenv(envAPIAddress),
			defaultEngineAddress,
		),
		Token:  getenv(envAPIToken),
		CAFile: getenv(envEngineCAFile),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to the engine: %w", err)
	}

	return engine, nil
}

// followSessions keeps the sessions up to date until ctx ends. The function
// that it returns waits for the end.
func followSessions(
	ctx context.Context, conn *sql.DB, engine grpc.ClientConnInterface,
	logger *slog.Logger,
) func() {
	store := postgres.NewSessions(conn)

	var group sync.WaitGroup

	for _, source := range []session.Source{
		session16.NewSource(events16.NewEventsServiceClient(engine)),
		session201.NewSource(events201.NewEventsServiceClient(engine)),
	} {
		group.Go(func() {
			session.NewFollower(source, store, logger).Run(ctx)
		})
	}

	return group.Wait
}

// listSessions writes the newest sessions as a table.
func listSessions(ctx context.Context, conn *sql.DB, out io.Writer) error {
	var newest session.Filter

	newest.Scope = user.Everywhere()

	newest.Maximum = maxSessions

	sessions, err := postgres.NewSessions(conn).List(ctx, newest)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	rows := make([][]string, len(sessions))

	for index, found := range sessions {
		energy := unknown
		if wattHours, ok := found.Energy(); ok {
			energy = strconv.FormatInt(wattHours, decimal)
		}

		rows[index] = []string{
			found.StationID, string(found.Protocol), found.TransactionID,
			cmp.Or(found.Token, unknown), timeText(found.StartedAt),
			timeText(found.EndedAt), energy, cmp.Or(found.StopReason, unknown),
		}
	}

	return writeTable(
		out, "STATION PROTOCOL TRANSACTION TOKEN START END WH REASON", rows,
	)
}

func timeText(moment time.Time) string {
	if moment.IsZero() {
		return unknown
	}

	return moment.UTC().Format(time.RFC3339)
}
