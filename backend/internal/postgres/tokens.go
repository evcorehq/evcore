package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/token"
)

// noRows is the count of rows that a statement changed when it found none.
const noRows = 0

// Tokens is the token table. Build it with [NewTokens]. It is safe for
// concurrent use.
type Tokens struct {
	queries *gen.Queries
}

// NewTokens returns the token table of conn. Run [Migrate] first.
func NewTokens(conn *sql.DB) *Tokens {
	return &Tokens{queries: gen.New(conn)}
}

// Get returns the token with the ID, or [token.ErrNotFound].
func (t *Tokens) Get(ctx context.Context, id token.ID) (token.Token, error) {
	row, err := t.queries.GetToken(ctx, string(id))
	if errors.Is(err, sql.ErrNoRows) {
		return token.Token{}, token.ErrNotFound
	}

	if err != nil {
		return token.Token{}, fmt.Errorf("postgres: get token: %w", err)
	}

	return fromRow(gen.ListTokensRow(row)), nil
}

// Set adds the token, or replaces the one with the same ID.
func (t *Tokens) Set(ctx context.Context, tok token.Token) error {
	err := t.queries.SetToken(ctx, gen.SetTokenParams{
		ID:      string(tok.ID),
		GroupID: string(tok.GroupID),
		Holder:  tok.Holder,
		Blocked: tok.Blocked,
		ExpiresAt: sql.NullTime{
			Time: tok.ExpiresAt, Valid: !tok.ExpiresAt.IsZero(),
		},
	})
	if err != nil {
		return fmt.Errorf("postgres: set token: %w", err)
	}

	return nil
}

// Remove deletes the token with the ID, or returns [token.ErrNotFound].
func (t *Tokens) Remove(ctx context.Context, id token.ID) error {
	removed, err := t.queries.RemoveToken(ctx, string(id))
	if err != nil {
		return fmt.Errorf("postgres: remove token: %w", err)
	}

	if removed == noRows {
		return token.ErrNotFound
	}

	return nil
}

// List returns at most maximum tokens after the one with the given ID, which
// may be empty. It orders them by the ID in lower case.
func (t *Tokens) List(
	ctx context.Context, after token.ID, maximum int32,
) ([]token.Token, error) {
	rows, err := t.queries.ListTokens(
		ctx, gen.ListTokensParams{After: string(after), Maximum: maximum},
	)
	if err != nil {
		return nil, fmt.Errorf("postgres: list tokens: %w", err)
	}

	tokens := make([]token.Token, len(rows))
	for index, row := range rows {
		tokens[index] = fromRow(row)
	}

	return tokens, nil
}

// fromRow returns the token of a row. The CHECK constraints of the table hold
// the rule of token.NewID.
func fromRow(row gen.ListTokensRow) token.Token {
	return token.Token{
		ExpiresAt: row.ExpiresAt.Time,
		ID:        token.ID(row.ID),
		GroupID:   token.ID(row.GroupID),
		Holder:    row.Holder,
		Blocked:   row.Blocked,
	}
}
