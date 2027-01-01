// Package user holds who works with the CSMS, and what each one may do.
//
// A [User] signed in. The sign-in provider keeps the users, and the names of
// their roles. A [Role] is a name for some [Permissions]. Some roles are always
// there: see [BuiltInRoles]. An operator makes others with [NewRole].
//
// A permission to change something includes the permission to read it: see
// [NewPermissions].
package user

import "errors"

var (
	// ErrNotFound reports that there is no such role.
	ErrNotFound = errors.New("role not found")
	// ErrInvalid reports a role that cannot exist.
	ErrInvalid = errors.New("invalid role")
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
