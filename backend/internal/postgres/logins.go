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

// Logins is the table of the browsers that are signed in. Build it with
// [NewLogins]. It is safe for concurrent use.
type Logins struct {
	conn    *sql.DB
	queries *gen.Queries
}

// NewLogins returns the login table of conn. Run [Migrate] first.
func NewLogins(conn *sql.DB) *Logins {
	return &Logins{conn: conn, queries: gen.New(conn)}
}

// Add stores a login, and deletes the ones that nobody used for a day.
func (l *Logins) Add(
	ctx context.Context, key signin.Key, login signin.Login,
) error {
	err := l.queries.RemoveUnusedLogins(ctx)
	if err != nil {
		return fmt.Errorf("postgres: remove unused logins: %w", err)
	}

	err = l.queries.SetLogin(ctx, toLoginRow(key, login))
	if err != nil {
		return fmt.Errorf("postgres: add login: %w", err)
	}

	return nil
}

// Get returns the login, or [signin.ErrSignedOut].
func (l *Logins) Get(
	ctx context.Context, key signin.Key,
) (signin.Login, error) {
	return fromLoginRow(l.queries.GetLogin(ctx, key[:]))
}

// Remove deletes the login and returns it, or returns [signin.ErrSignedOut].
func (l *Logins) Remove(
	ctx context.Context, key signin.Key,
) (signin.Login, error) {
	return fromLoginRow(l.queries.RemoveLogin(ctx, key[:]))
}

// Renew replaces the login with what renew returns. It holds a lock on the
// login while renew runs, because a provider can accept a refresh token only
// once. When renew returns [signin.ErrSignedOut], Renew deletes the login.
func (l *Logins) Renew(
	ctx context.Context,
	key signin.Key,
	renew func(signin.Login) (signin.Login, error),
) (signin.Login, error) {
	transaction, err := l.conn.BeginTx(ctx, nil)
	if err != nil {
		return signin.Login{}, fmt.Errorf("postgres: begin: %w", err)
	}
	defer transaction.Rollback() //nolint:errcheck // Commit reports the error

	queries := l.queries.WithTx(transaction)

	login, err := fromLoginRow(queries.LockLogin(ctx, key[:]))
	if err != nil {
		return signin.Login{}, err
	}

	renewed, renewErr := renew(login)

	switch {
	case renewErr == nil:
		err = queries.SetLogin(ctx, toLoginRow(key, renewed))
	case errors.Is(renewErr, signin.ErrSignedOut):
		_, err = queries.RemoveLogin(ctx, key[:])
	default:
		return signin.Login{}, renewErr
	}

	if err != nil {
		return signin.Login{}, fmt.Errorf("postgres: renew login: %w", err)
	}

	err = transaction.Commit()
	if err != nil {
		return signin.Login{}, fmt.Errorf("postgres: commit login: %w", err)
	}

	return renewed, renewErr
}

func toLoginRow(key signin.Key, login signin.Login) gen.SetLoginParams {
	return gen.SetLoginParams{
		Key:          key[:],
		Subject:      login.User.Subject,
		Name:         login.User.Name,
		Role:         string(login.User.Role),
		RefreshToken: login.RefreshToken,
		IDToken:      login.IDToken,
		CheckedUntil: login.CheckedUntil,
	}
}

// fromLoginRow returns the login of a row, or the reason that there is none.
func fromLoginRow(row gen.CsmsLogin, err error) (signin.Login, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return signin.Login{}, signin.ErrSignedOut
	}

	if err != nil {
		return signin.Login{}, fmt.Errorf("postgres: read login: %w", err)
	}

	return signin.Login{
		CheckedUntil: row.CheckedUntil,
		User: user.User{
			Subject: row.Subject, Name: row.Name, Role: user.Role(row.Role),
		},
		RefreshToken: row.RefreshToken,
		IDToken:      row.IDToken,
	}, nil
}
