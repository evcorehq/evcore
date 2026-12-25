package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrations embed.FS

const (
	// migrationsDir is the directory of migrations in the embedded files.
	migrationsDir = "migrations"
	// schema holds every table of the CSMS.
	schema = "csms"
	// versionTable holds the version of the last migration applied.
	versionTable = "migration"
	// lockTimeout is how long Migrate waits for another program that
	// migrates. The default of golang-migrate, 15 seconds, is too short
	// for a migration that rewrites a large table.
	lockTimeout = 5 * time.Minute
)

// The names golang-migrate shows in its errors.
const (
	sourceName = "iofs"
	driverName = "pgx5"
)

// createSchema creates the schema that holds the version table. CREATE
// SCHEMA IF NOT EXISTS can fail when two programs run it at once, so an
// advisory lock, held until the statements end, lets one run at a time.
// The key is the ASCII text "evcsms" read as an integer.
const createSchema = `SELECT pg_advisory_xact_lock(111559149055347);
CREATE SCHEMA IF NOT EXISTS ` + schema

// errNotPgx reports a database opened with another driver than pgx.
var errNotPgx = errors.New("the database driver is not pgx")

// Migrate brings the schema csms of db up to date with
// golang-migrate. db must use the pgx driver.
//
// It runs each embedded migration not yet applied, in version order. The
// table csms.migration holds the version of the last one. It is
// safe to call at every start and from several programs at once. When ctx
// ends, Migrate finishes the migration in progress and then stops.
//
// PostgreSQL rolls a failed migration back, but its version stays marked
// as dirty: every later Migrate fails with [migrate.ErrDirty] until an
// operator has checked the database and corrected the version.
func Migrate(ctx context.Context, db *sql.DB) error {
	return migrateFiles(ctx, db, migrations)
}

// migrateFiles runs the migrations in the migrations directory of files.
func migrateFiles(ctx context.Context, conn *sql.DB, files fs.FS) error {
	source, err := iofs.New(files, migrationsDir)
	if err != nil {
		return fmt.Errorf("postgres: read migrations: %w", err)
	}

	own, err := prepare(ctx, conn)
	if err != nil {
		return errors.Join(err, source.Close())
	}

	driver, err := pgx.WithInstance(own, newConfig())
	if err != nil {
		return errors.Join(
			fmt.Errorf("postgres: open version table: %w", err),
			source.Close(), own.Close(),
		)
	}

	runner, err := migrate.NewWithInstance(
		sourceName, source, driverName, driver,
	)
	if err != nil {
		return errors.Join(err, source.Close(), driver.Close())
	}

	err = run(ctx, runner)
	sourceErr, databaseErr := runner.Close()

	return errors.Join(err, sourceErr, databaseErr)
}

// run applies the missing migrations and stops between two of them when
// ctx ends.
func run(ctx context.Context, runner *migrate.Migrate) error {
	runner.LockTimeout = lockTimeout

	// GracefulStop has room for one value, so the send never blocks.
	stop := context.AfterFunc(ctx, func() { runner.GracefulStop <- true })
	defer stop()

	err := runner.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("postgres: apply migrations: %w", err)
	}

	// A run that GracefulStop ended returns no error.
	err = ctx.Err()
	if err != nil {
		return fmt.Errorf("postgres: migrations stopped: %w", err)
	}

	return nil
}

// newConfig returns the settings of the PostgreSQL driver of
// golang-migrate: the version table, and its own defaults for the rest.
func newConfig() *pgx.Config {
	config := new(pgx.Config)
	config.SchemaName = schema
	config.MigrationsTable = versionTable

	return config
}

// prepare creates the schema and opens a second handle with the connection
// settings of db: golang-migrate closes the handle it works on, and db
// belongs to the caller.
func prepare(ctx context.Context, db *sql.DB) (*sql.DB, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: connect: %w", err)
	}
	defer conn.Close() //nolint:errcheck // it only goes back to the pool

	_, err = conn.ExecContext(ctx, createSchema)
	if err != nil {
		return nil, fmt.Errorf("postgres: create schema: %w", err)
	}

	var own *sql.DB

	err = conn.Raw(func(driverConn any) error {
		pgxConn, isPgx := driverConn.(*stdlib.Conn)
		if !isPgx {
			return errNotPgx
		}

		own = stdlib.OpenDB(*pgxConn.Conn().Config())

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: read connection settings: %w", err)
	}

	return own, nil
}
