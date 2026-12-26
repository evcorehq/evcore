// Package user holds who works with the CSMS, and what each one may do.
package user

import "slices"

// Role says what a user may do. Each role may do what the ones after it may.
type Role string

// The roles. [RoleNone] is a user that no administrator gave a role yet.
const (
	RoleAdmin    Role = "admin"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
	RoleNone     Role = ""
)

// User is a person that signed in, or a program with an access token.
type User struct {
	// Subject identifies the user at the OpenID Connect provider. It stays
	// the same when the name changes.
	Subject string
	// Name is the name that the user signs in with.
	Name string
	Role Role
}

// May reports whether the role may do what the role needed may do.
func (r Role) May(needed Role) bool {
	return HighestRole([]string{string(r), string(needed)}) == r
}

// HighestRole returns the role in names that may do the most, or [RoleNone].
// It ignores the names that are not a role: a provider has its own ones too.
func HighestRole(names []string) Role {
	for _, role := range []Role{RoleAdmin, RoleOperator, RoleViewer} {
		if slices.Contains(names, string(role)) {
			return role
		}
	}

	return RoleNone
}
