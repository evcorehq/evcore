package signin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// ErrSignedOut reports that nobody is signed in with a cookie.
var ErrSignedOut = errors.New("signed out")

// Key finds a [Login]. It is the hash of the cookie, so what is in the
// database cannot sign anyone in.
type Key [sha256.Size]byte

// Login is one browser that a user signed in with.
type Login struct {
	// CheckedUntil is when the provider has to confirm the user again.
	CheckedUntil time.Time
	User         user.User
	// RefreshToken asks the provider to confirm the user.
	RefreshToken string
	// IDToken tells the provider who signs out.
	IDToken string
}

// Store keeps the logins.
type Store interface {
	// Add stores a login.
	Add(ctx context.Context, key Key, login Login) error
	// Get returns a login, or [ErrSignedOut].
	Get(ctx context.Context, key Key) (Login, error)
	// Renew replaces a login with what renew returns, one call at a time for
	// each login. When renew returns [ErrSignedOut], Renew deletes the login.
	Renew(
		ctx context.Context, key Key, renew func(Login) (Login, error),
	) (Login, error)
	// Remove deletes a login and returns it, or returns [ErrSignedOut].
	Remove(ctx context.Context, key Key) (Login, error)
}

// newCookieValue returns a random value for a cookie, and its key.
func newCookieValue() (string, Key) {
	value := rand.Text()

	return value, keyOf(value)
}

// keyOf returns the key of the value of a cookie.
func keyOf(value string) Key {
	return sha256.Sum256([]byte(value))
}
