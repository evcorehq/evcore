// Package user holds who works with the CSMS, and what each one may do.
//
// A [User] signed in. An [Account] is a person that EVCore signs in itself, and
// a [Program] is another program that calls the API. A [Role] is a name for
// some [Permissions]. Some roles are always there: see [BuiltInRoles]. An
// operator makes others with [NewRole].
//
// A permission to change something includes the permission to read it: see
// [NewPermissions].
package user

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	// ErrNotFound reports that there is no such user or role.
	ErrNotFound = errors.New("user or role not found")
	// ErrInvalid reports a user or a role that cannot exist.
	ErrInvalid = errors.New("invalid user or role")
	// ErrForbidden reports a change that the rights of the caller do not
	// allow.
	ErrForbidden = errors.New("not allowed")
	// ErrConflict reports a change that what is there does not allow.
	ErrConflict = errors.New("conflict")
)

// User is a person that signed in, or a program with an access token.
type User struct {
	// Subject is the ID of the [Account] or the [Program], or the one at the
	// OpenID Connect provider. It stays the same when the name changes.
	Subject string
	// Name is the name that the user signs in with.
	Name string
	// Roles are the names that the account or the provider gives. Not each one
	// is a role of EVCore.
	Roles []string
	// Granted are the roles of EVCore among them. The sign-in does not know
	// them.
	Granted []Role
}

// Account is a person that EVCore signs in itself.
type Account struct {
	Profile

	CreatedAt time.Time
	ID        string
}

// Profile is what a user manager can change in an [Account]. The name is an
// exception: it stays.
type Profile struct {
	Name      string
	Email     string
	FirstName string
	LastName  string
	// Roles are the names of the roles that somebody gave the user.
	Roles   []string
	Enabled bool
}

// Program is another program that calls the API with a token of its own.
type Program struct {
	CreatedAt time.Time
	// ExpiresAt is zero for a token without an end.
	ExpiresAt time.Time
	ID        string
	Name      string
	Roles     []string
}

const maxText = 255

// accountName has one form for each name, so no two look the same.
var accountName = regexp.MustCompile(`^[a-z0-9][a-z0-9._@+-]{0,254}$`)

// NewName returns the name of an account or a program in lower case, or
// [ErrInvalid].
func NewName(text string) (string, error) {
	name := strings.ToLower(text)
	if !accountName.MatchString(name) {
		return "", fmt.Errorf(
			"%w: a name has 1 to %d characters of a-z, 0-9 and . _ @ + -, and "+
				"starts with a letter or a digit", ErrInvalid, maxText,
		)
	}

	return name, nil
}

// Check returns [ErrInvalid] when a field other than the name cannot be right.
func (p Profile) Check() error {
	for _, text := range []string{p.Email, p.FirstName, p.LastName} {
		if utf8.RuneCountInString(text) > maxText {
			return fmt.Errorf(
				"%w: a field has at most %d characters", ErrInvalid, maxText,
			)
		}
	}

	if p.Email == "" {
		return nil
	}

	address, err := mail.ParseAddress(p.Email)
	if err != nil || address.Address != p.Email {
		return fmt.Errorf("%w: the email address is not valid", ErrInvalid)
	}

	return nil
}
