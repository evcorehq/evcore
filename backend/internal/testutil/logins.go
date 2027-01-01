package testutil

import (
	"context"
	"errors"
	"sync"

	"github.com/evcorehq/evcore/backend/internal/signin"
)

// Logins is a store of the sign-in that keeps its logins in memory.
type Logins struct {
	// Kept has the logins.
	Kept map[signin.Key]signin.Login
	lock sync.Mutex
}

// NewLogins returns a store without a login.
func NewLogins() *Logins {
	return &Logins{
		Kept: map[signin.Key]signin.Login{}, lock: sync.Mutex{},
	}
}

// Add implements [signin.Store].
func (l *Logins) Add(
	_ context.Context, key signin.Key, login signin.Login,
) error {
	l.Kept[key] = login

	return nil
}

// Get implements [signin.Store].
func (l *Logins) Get(
	_ context.Context, key signin.Key,
) (signin.Login, error) {
	login, ok := l.Kept[key]
	if !ok {
		return signin.Login{}, signin.ErrSignedOut
	}

	return login, nil
}

// Renew implements [signin.Store].
func (l *Logins) Renew(
	ctx context.Context,
	key signin.Key,
	renew func(signin.Login) (signin.Login, error),
) (signin.Login, error) {
	l.lock.Lock()
	defer l.lock.Unlock()

	login, err := l.Get(ctx, key)
	if err != nil {
		return signin.Login{}, err
	}

	login, err = renew(login)
	if errors.Is(err, signin.ErrSignedOut) {
		delete(l.Kept, key)
	}

	if err == nil {
		l.Kept[key] = login
	}

	return login, err
}

// Remove implements [signin.Store].
func (l *Logins) Remove(
	ctx context.Context, key signin.Key,
) (signin.Login, error) {
	login, err := l.Get(ctx, key)
	delete(l.Kept, key)

	return login, err
}
