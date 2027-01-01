package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/jackc/pgx/v5/pgconn"
)

// Accounts is the table of the people that EVCore signs in itself. Build it
// with [NewAccounts]. It is safe for concurrent use.
type Accounts struct {
	queries *gen.Queries
}

// NewAccounts returns the accounts of conn. Run [Migrate] first.
func NewAccounts(conn *sql.DB) *Accounts {
	return &Accounts{queries: gen.New(conn)}
}

// List returns at most maximum users after the one with the name, which may be
// empty, ordered by their names. With search, it returns only the ones that
// have it in a name or in the email address.
func (a *Accounts) List(
	ctx context.Context, search, after string, maximum int32,
) ([]user.Account, error) {
	rows, err := a.queries.ListAccounts(ctx, gen.ListAccountsParams{
		After: after, Search: search, Maximum: maximum,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list users: %w", err)
	}

	accounts := make([]user.Account, len(rows))

	for index, row := range rows {
		accounts[index], err = fromAccountRow(gen.GetAccountRow(row))
		if err != nil {
			return nil, err
		}
	}

	return accounts, nil
}

// Get returns the user with the ID, or [user.ErrNotFound].
func (a *Accounts) Get(
	ctx context.Context, accountID string,
) (user.Account, error) {
	row, err := a.queries.GetAccount(ctx, accountID)
	if err != nil {
		return user.Account{}, orNotFound("get user", err)
	}

	return fromAccountRow(row)
}

// Find returns the ID of the user with the name, or [user.ErrNotFound].
func (a *Accounts) Find(ctx context.Context, name string) (string, error) {
	accountID, err := a.queries.FindAccount(ctx, name)

	return accountID, orNotFound("find user", err)
}

// Create adds a user with the first password, which the user has to change. It
// returns [user.ErrInvalid] for a wrong profile, and [user.ErrConflict] when
// the name is taken.
func (a *Accounts) Create(
	ctx context.Context, profile user.Profile, first string,
) (user.Account, error) {
	name, err := user.NewName(profile.Name)
	if err != nil {
		return user.Account{}, err //nolint:wrapcheck // it says enough
	}

	profile.Name = name

	err = profile.Check()
	if err != nil {
		return user.Account{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := toList(profile.Roles)
	if err != nil {
		return user.Account{}, err
	}

	row, err := a.queries.AddAccount(ctx, gen.AddAccountParams{
		Name: profile.Name, Email: profile.Email,
		FirstName: profile.FirstName, LastName: profile.LastName,
		Enabled: profile.Enabled, Roles: roles,
		PasswordHash: password.Hash(first),
	})
	if err != nil {
		return user.Account{}, orTaken("user", err)
	}

	return user.Account{
		Profile: profile, CreatedAt: row.CreatedAt, ID: row.ID,
	}, nil
}

// Update changes a user, but not the name. It counts in the browsers of the
// user at their next request.
func (a *Accounts) Update(
	ctx context.Context, accountID string, profile user.Profile,
) error {
	err := profile.Check()
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	roles, err := toList(profile.Roles)
	if err != nil {
		return err
	}

	count, err := a.queries.UpdateAccount(ctx, gen.UpdateAccountParams{
		Email: profile.Email, FirstName: profile.FirstName,
		LastName: profile.LastName, Enabled: profile.Enabled, Roles: roles,
		ID: accountID,
	})

	return userChange("change user", count, err)
}

// SetPassword gives a user the password with the hash, and signs the user out
// everywhere. mustChange is for a password that somebody else knows.
func (a *Accounts) SetPassword(
	ctx context.Context, accountID, hash string, mustChange bool,
) error {
	count, err := a.queries.SetPassword(ctx, gen.SetPasswordParams{
		PasswordHash: hash, MustChange: mustChange, ID: accountID,
	})

	return userChange("set password", count, err)
}

// Delete removes a user, and signs them out everywhere.
func (a *Accounts) Delete(ctx context.Context, accountID string) error {
	count, err := a.queries.RemoveAccount(ctx, accountID)

	return userChange("delete user", count, err)
}

// StartAttempt counts a try to sign in, and returns what the password has to
// match. It returns [user.ErrNotFound] when nobody with the name may sign in
// now: also for a user that is not enabled, or locked out.
func (a *Accounts) StartAttempt(
	ctx context.Context, name string,
) (signin.Attempt, error) {
	row, err := a.queries.StartAttempt(ctx, name)
	if err != nil {
		return signin.Attempt{}, orNotFound("start sign-in", err)
	}

	roles, err := fromList[string](row.Roles)
	if err != nil {
		return signin.Attempt{}, err
	}

	return signin.Attempt{
		User: user.User{
			Subject: row.ID, Name: row.Name, Roles: roles, Granted: nil,
		},
		Hash: row.PasswordHash, MustChange: row.MustChange,
	}, nil
}

// EndAttempt forgets the tries of a user who knows the password.
func (a *Accounts) EndAttempt(ctx context.Context, accountID string) error {
	err := a.queries.EndAttempt(ctx, accountID)
	if err != nil {
		return fmt.Errorf("postgres: end sign-in: %w", err)
	}

	return nil
}

func fromAccountRow(row gen.GetAccountRow) (user.Account, error) {
	roles, err := fromList[string](row.Roles)

	return user.Account{
		CreatedAt: row.CreatedAt, ID: row.ID,
		Profile: user.Profile{
			Name: row.Name, Email: row.Email, FirstName: row.FirstName,
			LastName: row.LastName, Roles: roles, Enabled: row.Enabled,
		},
	}, err
}

// orNotFound returns the error of a statement that reads one user or program.
func orNotFound(action string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return user.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("postgres: %s: %w", action, err)
	}

	return nil
}

// orTaken returns the error of a statement that adds a user or a program.
func orTaken(kind string, err error) error {
	const uniqueViolation = "23505"

	refused, ok := errors.AsType[*pgconn.PgError](err)
	if ok && refused.Code == uniqueViolation {
		return fmt.Errorf(
			"%w: there is a %s with this name", user.ErrConflict, kind,
		)
	}

	return fmt.Errorf("postgres: add %s: %w", kind, err)
}

// userChange returns the error of a statement that changes one user or
// program.
func userChange(action string, count int64, err error) error {
	if err != nil {
		return fmt.Errorf("postgres: %s: %w", action, err)
	}

	if count == noRows {
		return user.ErrNotFound
	}

	return nil
}
