package user

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The names of the roles that are always there.
const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleViewer   = "viewer"
)

// The names of the roles in Keycloak that are not roles of EVCore.
const (
	// RoleKeycloakAdmin may use the console of Keycloak.
	RoleKeycloakAdmin = "keycloak-admin"
	// RoleAPI puts the API in the audience of an access token. Each role of
	// EVCore has it.
	RoleAPI = "csms-api"
	// defaultRoles starts the name of the role that each user has.
	defaultRoles = "default-roles"
)

const maxDescription = 255

// roleName is what Keycloak, a URL and a claim all take.
var roleName = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)

// Role is a name for some permissions. A user can have more than one role.
type Role struct {
	Name        string
	Description string
	Permissions Permissions
	Scope       Scope
	// BuiltIn roles are always there, and nobody can change them.
	BuiltIn bool
}

// BuiltInRoles returns the roles that are always there.
func BuiltInRoles() []Role {
	reads := Permissions{
		ReadStations, ReadSites, ReadTokens, ReadSessions, ReadAudit,
	}
	operates := Permissions{
		WriteStations, SecureStations, CommandStations, ControlCharging,
		WriteSites, WriteTokens,
	}

	return []Role{
		{
			Name:        RoleAdmin,
			BuiltIn:     true,
			Scope:       Everywhere(),
			Permissions: AllPermissions(),
			Description: "Everything, also the users and the roles",
		},
		{
			Name: RoleOperator, BuiltIn: true, Scope: Everywhere(),
			Permissions: ordered(slices.Concat(reads, operates)),
			Description: "Runs the stations, the sites and the tokens",
		},
		{
			Name:        RoleViewer,
			BuiltIn:     true,
			Scope:       Everywhere(),
			Permissions: ordered(reads),
			Description: "Sees everything but the users, and changes nothing",
		},
	}
}

// NewRole returns a role of the operator, or [ErrInvalid].
func NewRole(
	name, description string, permissions []string, scope Scope,
) (Role, error) {
	if !roleName.MatchString(name) || isReserved(name) {
		return Role{}, fmt.Errorf(
			"%w: a name has 2 to 40 characters of a-z, 0-9 and -, starts "+
				"with a letter and is not the one of a built-in role",
			ErrInvalid,
		)
	}

	if utf8.RuneCountInString(description) > maxDescription {
		return Role{}, fmt.Errorf(
			"%w: a description has at most %d characters",
			ErrInvalid, maxDescription,
		)
	}

	set, err := NewPermissions(permissions)
	if err != nil {
		return Role{}, err
	}

	if !scope.Every && !atSites().Include(set...) {
		return Role{}, fmt.Errorf(
			"%w: a role for some sites can only have these permissions: %q",
			ErrInvalid, atSites(),
		)
	}

	return Role{
		Name: name, Description: description, Permissions: set, Scope: scope,
		BuiltIn: false,
	}, nil
}

func isReserved(name string) bool {
	return name == RoleKeycloakAdmin || name == RoleAPI ||
		strings.HasPrefix(name, defaultRoles) || slices.ContainsFunc(
		BuiltInRoles(), func(role Role) bool { return role.Name == name },
	)
}

// Held returns the roles with the names. It ignores the names that are not a
// role: a provider has its own ones too.
func Held(roles []Role, names []string) []Role {
	return slices.DeleteFunc(slices.Clone(roles), func(role Role) bool {
		return !slices.Contains(names, role.Name)
	})
}
