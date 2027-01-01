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

// Key finds a [Login] or a program. It is the hash of the cookie or of the
// token, so what is in the database cannot sign anyone in.
type Key [sha256.Size]byte

// Login is one browser that a user signed in with.
type Login struct {
	// CheckedUntil is when the user has to be confirmed again.
	CheckedUntil time.Time
	// ExpiresAt is when the user has to sign in again. It is zero when the
	// provider decides that.
	ExpiresAt time.Time
	User      user.User
	// RefreshToken asks the provider to confirm the user. It is empty without
	// a provider, as IDToken is.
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

// Attempt is a user who tries to sign in.
type Attempt struct {
	// Hash is what the password has to match.
	Hash string
	User user.User
	// MustChange is a password that somebody else knows.
	MustChange bool
}

// Accounts are the people that EVCore signs in itself.
type Accounts interface {
	// StartAttempt counts a try to sign in. It returns [user.ErrNotFound]
	// when nobody with the name may sign in now.
	StartAttempt(ctx context.Context, name string) (Attempt, error)
	// EndAttempt forgets the tries of a user who knows the password.
	EndAttempt(ctx context.Context, accountID string) error
	// SetPassword changes the hash of a password, and deletes the logins of
	// the user.
	SetPassword(
		ctx context.Context, accountID, hash string, mustChange bool,
	) error
	// Get returns a user, or [user.ErrNotFound].
	Get(ctx context.Context, accountID string) (user.Account, error)
}

// Programs are the other programs that call the API.
type Programs interface {
	// User returns the program whose token has the key, or [ErrSignedOut].
	User(ctx context.Context, key Key) (user.User, error)
}

// tokenPrefix starts the token of each program. A scanner for secrets finds
// it, and no access token of a provider starts with it.
const tokenPrefix = "evcore_"

// NewToken returns a random token for a program, and its key. Nobody can find
// the token in the key.
func NewToken() (string, Key) {
	token := tokenPrefix + rand.Text()

	return token, keyOf(token)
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
