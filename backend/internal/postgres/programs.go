package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// Programs is the table of the programs that call the API. Build it with
// [NewPrograms]. It is safe for concurrent use.
type Programs struct {
	queries *gen.Queries
}

// NewPrograms returns the programs of conn. Run [Migrate] first.
func NewPrograms(conn *sql.DB) *Programs {
	return &Programs{queries: gen.New(conn)}
}

// List returns at most maximum programs after the one with the name, which may
// be empty, ordered by their names.
func (p *Programs) List(
	ctx context.Context, after string, maximum int32,
) ([]user.Program, error) {
	rows, err := p.queries.ListPrograms(
		ctx, gen.ListProgramsParams{After: after, Maximum: maximum},
	)
	if err != nil {
		return nil, fmt.Errorf("postgres: list programs: %w", err)
	}

	programs := make([]user.Program, len(rows))

	for index, row := range rows {
		programs[index], err = fromProgramRow(gen.GetProgramRow(row))
		if err != nil {
			return nil, err
		}
	}

	return programs, nil
}

// Get returns the program with the ID, or [user.ErrNotFound].
func (p *Programs) Get(
	ctx context.Context, programID string,
) (user.Program, error) {
	row, err := p.queries.GetProgram(ctx, programID)
	if err != nil {
		return user.Program{}, orNotFound("get program", err)
	}

	return fromProgramRow(row)
}

// User returns the program whose token has the key, or [signin.ErrSignedOut].
func (p *Programs) User(
	ctx context.Context, key signin.Key,
) (user.User, error) {
	row, err := p.queries.FindProgram(ctx, key[:])
	if errors.Is(err, sql.ErrNoRows) {
		return user.User{}, signin.ErrSignedOut
	}

	if err != nil {
		return user.User{}, fmt.Errorf("postgres: find program: %w", err)
	}

	roles, err := fromList[string](row.Roles)

	return user.User{
		Subject: row.ID, Name: row.Name, Roles: roles, Granted: nil,
	}, err
}

// Create adds a program whose token has the key, and returns it with its ID.
// The errors are the ones of [Accounts.Create].
func (p *Programs) Create(
	ctx context.Context, program user.Program, key signin.Key,
) (user.Program, error) {
	name, err := user.NewName(program.Name)
	if err != nil {
		return user.Program{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := toList(program.Roles)
	if err != nil {
		return user.Program{}, err
	}

	row, err := p.queries.AddProgram(ctx, gen.AddProgramParams{
		Name: name, Key: key[:], Roles: roles,
		ExpiresAt: toNullTime(program.ExpiresAt),
	})
	if err != nil {
		return user.Program{}, orTaken("program", err)
	}

	program.Name, program.ID, program.CreatedAt = name, row.ID, row.CreatedAt

	return program, nil
}

// Delete removes a program. Its token stops working at once.
func (p *Programs) Delete(ctx context.Context, programID string) error {
	count, err := p.queries.RemoveProgram(ctx, programID)

	return userChange("delete program", count, err)
}

func fromProgramRow(row gen.GetProgramRow) (user.Program, error) {
	roles, err := fromList[string](row.Roles)

	return user.Program{
		CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt.Time, ID: row.ID,
		Name: row.Name, Roles: roles,
	}, err
}
