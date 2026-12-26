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

	row, err := toLoginRow(key, login)
	if err != nil {
		return err
	}

	err = l.queries.SetLogin(ctx, row)
	if err != nil {
		return fmt.Errorf("postgres: add login: %w", err)
	}

	return nil
}

// Recheck has the provider confirm the user at the next request of each
// browser. So a new role or a disabled account counts at once.
func (l *Logins) Recheck(ctx context.Context, subject string) error {
	err := l.queries.RecheckLogins(ctx, subject)
	if err != nil {
		return fmt.Errorf("postgres: recheck logins: %w", err)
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
		err = replaceLogin(ctx, queries, key, renewed)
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

func replaceLogin(
	ctx context.Context, queries *gen.Queries, key signin.Key,
	login signin.Login,
) error {
	row, err := toLoginRow(key, login)
	if err != nil {
		return err
	}

	return queries.SetLogin(ctx, row) //nolint:wrapcheck // the caller does
}

func toLoginRow(
	key signin.Key, login signin.Login,
) (gen.SetLoginParams, error) {
	roles, err := toList(login.User.Roles)

	return gen.SetLoginParams{
		Key:          key[:],
		Subject:      login.User.Subject,
		Name:         login.User.Name,
		Roles:        roles,
		RefreshToken: login.RefreshToken,
		IDToken:      login.IDToken,
		CheckedUntil: login.CheckedUntil,
	}, err
}

// fromLoginRow returns the login of a row, or the reason that there is none.
func fromLoginRow(row gen.CsmsLogin, err error) (signin.Login, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return signin.Login{}, signin.ErrSignedOut
	}

	if err != nil {
		return signin.Login{}, fmt.Errorf("postgres: read login: %w", err)
	}

	roles, err := fromList[string](row.Roles)
	if err != nil {
		return signin.Login{}, err
	}

	return signin.Login{
		CheckedUntil: row.CheckedUntil,
		User: user.User{
			Subject: row.Subject, Name: row.Name, Roles: roles,
			Permissions: nil,
		},
		RefreshToken: row.RefreshToken,
		IDToken:      row.IDToken,
	}, nil
}
