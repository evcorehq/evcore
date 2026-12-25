package postgres_test

import (
	"os"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/testkit/testdb"
)

// TestMain starts PostgreSQL 19 for the integration tests and migrates their
// template database, as the program does on start.
func TestMain(m *testing.M) { os.Exit(testdb.Run(m, postgres.Migrate)) }
