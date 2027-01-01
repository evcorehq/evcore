// Package password makes, checks and hashes the passwords of the users.
//
// A hash is Argon2id with a salt of its own, in the PHC format, so a later
// version can change the cost and still read the old hashes. [Hash] and
// [Matches] each take some tens of milliseconds and 19 MiB of memory: a caller
// that answers the network limits how many run at once.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// The cost is a recommendation of OWASP for Argon2id.
const (
	memory  = 19 << 10 // KiB
	passes  = 2
	threads = 1

	saltSize = 16
	keySize  = 32

	// equal is what [subtle.ConstantTimeCompare] returns for the same key.
	equal = 1
)

// The lengths of a password that a user chooses, in characters.
const (
	minLength = 12
	maxLength = 128
)

// format is the start of a hash. The salt and the key come after it.
const format = "$argon2id$v=%d$m=%d,t=%d,p=%d$"

// ErrWeak reports a password that a user cannot choose.
var ErrWeak = errors.New("choose another password")

// New returns a random password.
func New() string { return rand.Text() }

// Validate reports whether the user with the name can choose text.
func Validate(text, name string) error {
	length := utf8.RuneCountInString(text)

	switch {
	case !utf8.ValidString(text), length < minLength, length > maxLength:
		return fmt.Errorf(
			"%w: it needs %d to %d characters", ErrWeak, minLength, maxLength,
		)
	case strings.EqualFold(text, name):
		return fmt.Errorf("%w: this one is your user name", ErrWeak)
	default:
		return nil
	}
}

// Hash returns the hash of text, with a new salt.
func Hash(text string) string {
	salt := make([]byte, saltSize)
	_, _ = rand.Read(salt) // it never fails

	key := argon2.IDKey([]byte(text), salt, passes, memory, threads, keySize)
	encode := base64.RawStdEncoding.EncodeToString

	return fmt.Sprintf(
		format, argon2.Version, memory, passes, threads,
	) + encode(salt) + "$" + encode(key)
}

// Matches reports whether hash is the one of text.
func Matches(hash, text string) bool {
	var (
		version        int
		size, rounds   uint32
		lanes          uint8
		encoded        string
		salt, expected []byte
	)

	_, err := fmt.Sscanf(
		hash, format+"%s", &version, &size, &rounds, &lanes, &encoded,
	)
	if err != nil || version != argon2.Version {
		return false
	}

	first, second, _ := strings.Cut(encoded, "$")

	salt, err = base64.RawStdEncoding.DecodeString(first)
	if err != nil {
		return false
	}

	expected, err = base64.RawStdEncoding.DecodeString(second)
	if err != nil || len(expected) != keySize {
		return false
	}

	key := argon2.IDKey([]byte(text), salt, rounds, size, lanes, keySize)

	return subtle.ConstantTimeCompare(key, expected) == equal
}
