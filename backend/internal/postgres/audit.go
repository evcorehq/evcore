package postgres

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/evcorehq/evcore/backend/internal/audit"
	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// Audit is the record of the changes. Build it with [NewAudit]. It is safe for
// concurrent use.
type Audit struct {
	queries *gen.Queries
}

// NewAudit returns the record of conn. Run [Migrate] first.
func NewAudit(conn *sql.DB) *Audit {
	return &Audit{queries: gen.New(conn)}
}

// Begin records that a change starts, and returns the id of its entry.
func (a *Audit) Begin(
	ctx context.Context, change audit.Change,
) (int64, error) {
	entryID, err := a.queries.AddAudit(ctx, gen.AddAuditParams{
		UserSubject: change.User.Subject, UserName: change.User.Name,
		Operation: change.Operation, Target: change.Target,
	})
	if err != nil {
		return entryID, fmt.Errorf("postgres: begin audit: %w", err)
	}

	return entryID, nil
}

// Finish records the answer to a change. The target of a new thing is known
// only now.
func (a *Audit) Finish(
	ctx context.Context, entryID int64, target string, status int,
) error {
	err := a.queries.FinishAudit(ctx, gen.FinishAuditParams{
		Target: target, ID: entryID,
		Status: toNullInt(int32(status)), //nolint:gosec // three digits
	})
	if err != nil {
		return fmt.Errorf("postgres: finish audit: %w", err)
	}

	return nil
}

// List returns the newest entries, at most maximum of them. With before, it
// returns the ones with a smaller id.
func (a *Audit) List(
	ctx context.Context, before int64, maximum int32,
) ([]audit.Entry, error) {
	rows, err := a.queries.ListAudit(ctx, gen.ListAuditParams{
		Before: cmp.Or(before, math.MaxInt64), Maximum: maximum,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list audit: %w", err)
	}

	entries := make([]audit.Entry, len(rows))
	for index, row := range rows {
		entries[index] = audit.Entry{
			At: row.CreatedAt,
			Change: audit.Change{
				Operation: row.Operation, Target: row.Target,
				User: user.User{
					Subject: row.UserSubject, Name: row.UserName,
					Roles: nil, Permissions: nil,
				},
			},
			ID: row.ID, Status: int(row.Status.Int32),
		}
	}

	return entries, nil
}
