package user

import (
	"fmt"
	"slices"
)

// Permission lets a user do one kind of thing.
type Permission string

// The permissions. The ones that change something include what their screen
// has to read: see [NewPermissions].
const (
	ReadStations Permission = "stations.read"
	// WriteStations adds and deletes stations, and sets their site.
	WriteStations Permission = "stations.write"
	// SecureStations changes the security profile, the password and the
	// certificate of a station.
	SecureStations Permission = "stations.secure"
	// CommandStations sends every OCPP command.
	CommandStations Permission = "stations.command"
	// ControlCharging starts and stops charges, and unlocks connectors.
	ControlCharging Permission = "charging.control"
	ReadSites       Permission = "sites.read"
	WriteSites      Permission = "sites.write"
	ReadTokens      Permission = "tokens.read"
	WriteTokens     Permission = "tokens.write"
	ReadSessions    Permission = "sessions.read"
	ReadAudit       Permission = "audit.read"
	// ReadUsers reads the users and the roles.
	ReadUsers  Permission = "users.read"
	WriteUsers Permission = "users.write"
	WriteRoles Permission = "roles.write"
)

// Permissions are a set, in the order of [AllPermissions].
type Permissions []Permission

// AllPermissions returns every permission.
func AllPermissions() Permissions {
	return Permissions{
		ReadStations, WriteStations, SecureStations, CommandStations,
		ControlCharging, ReadSites, WriteSites, ReadTokens, WriteTokens,
		ReadSessions, ReadAudit, ReadUsers, WriteUsers, WriteRoles,
	}
}

// atSites returns the permissions for what a site has. The tokens, the users
// and the audit log belong to no site.
func atSites() Permissions {
	return Permissions{
		ReadStations, WriteStations, SecureStations, CommandStations,
		ControlCharging, ReadSites, WriteSites, ReadSessions,
	}
}

// included returns the permissions that come with one, without itself.
func included(permission Permission) Permissions {
	switch permission {
	case WriteStations, SecureStations, ControlCharging:
		return Permissions{ReadStations}
	case CommandStations:
		return Permissions{ReadStations, ControlCharging}
	case WriteSites:
		return Permissions{ReadSites}
	case WriteTokens:
		return Permissions{ReadTokens}
	case WriteUsers, WriteRoles:
		return Permissions{ReadUsers}
	case ReadStations, ReadSites, ReadTokens, ReadSessions, ReadAudit,
		ReadUsers:
		fallthrough
	default:
		return nil
	}
}

// NewPermissions returns the set of the names, and of what comes with them. It
// returns [ErrInvalid] for a name that is no permission.
func NewPermissions(names []string) (Permissions, error) {
	all := AllPermissions()

	var wanted Permissions

	for _, name := range names {
		permission := Permission(name)
		if !slices.Contains(all, permission) {
			return nil, fmt.Errorf("%w: no permission %q", ErrInvalid, name)
		}

		wanted = append(wanted, permission)
		wanted = append(wanted, included(permission)...)
	}

	return ordered(wanted), nil
}

// ordered returns the set of the permissions.
func ordered(permissions Permissions) Permissions {
	return slices.DeleteFunc(AllPermissions(), func(one Permission) bool {
		return !slices.Contains(permissions, one)
	})
}

// Include reports whether each of the others is in the set.
func (p Permissions) Include(others ...Permission) bool {
	return !slices.ContainsFunc(others, func(other Permission) bool {
		return !slices.Contains(p, other)
	})
}
