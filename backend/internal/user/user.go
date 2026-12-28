// Package user holds who works with the CSMS, and what each one may do.
//
// A [User] signed in. An [Account] is a user as Keycloak keeps it, for the
// screen that manages the users. A [Role] is a name for some [Permissions].
// Some roles are always there: see [BuiltInRoles]. An operator makes others
// with [NewRole].
//
// A permission to change something includes the permission to read it: see
// [NewPermissions].
package user

import (
	"errors"
	"time"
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
	// Subject identifies the user at the OpenID Connect provider. It stays
	// the same when the name changes.
	Subject string
	// Name is the name that the user signs in with.
	Name string
	// Roles are the names that the provider gives. Not each one is a role of
	// EVCore.
	Roles []string
	// Granted are the roles of EVCore among them. The sign-in does not know
	// them.
	Granted []Role
}

// Account is a person that Keycloak can sign in.
type Account struct {
	Profile

	CreatedAt time.Time
	ID        string
	// Effective are the names of all the roles that the user has in Keycloak,
	// also through a group or another role. A list of accounts leaves them out.
	Effective []string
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
