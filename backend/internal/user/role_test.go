//go:build !functional && !integration

package user_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// A permission to change something comes with what its screen has to read.
func TestNewRole_AddsWhatComesWithAPermission(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		given []string
		want  user.Permissions
	}{
		"a command": {
			given: []string{"stations.command"},
			want: user.Permissions{
				user.ReadStations, user.CommandStations, user.ControlCharging,
			},
		},
		"the same twice, in another order": {
			given: []string{"tokens.write", "sites.read", "tokens.write"},
			want: user.Permissions{
				user.ReadSites, user.ReadTokens, user.WriteTokens,
			},
		},
		"users": {
			given: []string{"users.write"},
			want:  user.Permissions{user.ReadUsers, user.WriteUsers},
		},
		"nothing": {given: nil, want: user.Permissions{}},
	} {
		got, err := user.NewRole(support, "", test.given)
		if err != nil || !slices.Equal(got.Permissions, test.want) {
			t.Errorf("%s: %v, %v; want %v",
				name, got.Permissions, err, test.want)
		}
	}
}

const (
	support  = "support"
	longName = "a-name-that-is-longer-than-40-characters-"
	longText = 256
)

func TestNewRole_Refuses(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, description string
		permissions       []string
	}{
		{name: "", description: "", permissions: nil},
		{name: "Support", description: "", permissions: nil},
		{name: "a", description: "", permissions: nil},
		{name: "a/b", description: "", permissions: nil},
		{name: longName, description: "", permissions: nil},
		{name: user.RoleAdmin, description: "", permissions: nil},
		{name: user.RoleAPI, description: "", permissions: nil},
		{name: user.RoleKeycloakAdmin, description: "", permissions: nil},
		{name: "default-roles-evcore", description: "", permissions: nil},
		{
			name: support, description: strings.Repeat("ñ", longText),
			permissions: nil,
		},
		{name: support, description: "", permissions: []string{"root"}},
	} {
		_, err := user.NewRole(test.name, test.description, test.permissions)
		if !errors.Is(err, user.ErrInvalid) {
			t.Errorf("%+v: error = %v, want ErrInvalid", test, err)
		}
	}
}

// Two roles allow what each of them allows, and a name of the provider that is
// no role allows nothing.
func TestPermissionsOf(t *testing.T) {
	t.Parallel()

	helper, err := user.NewRole(support, "", []string{"users.read"})
	if err != nil {
		t.Fatal(err)
	}

	known := append(user.BuiltInRoles(), helper)
	held := user.Held(known, []string{"offline_access", support, "viewer"})
	allowed := user.PermissionsOf(held)

	if !allowed.Include(user.ReadUsers, user.ReadAudit) ||
		allowed.Include(user.WriteTokens) {
		t.Errorf("permissions = %v", allowed)
	}

	none := user.PermissionsOf(user.Held(known, []string{"Admin"}))
	if none.Include(user.ReadStations) || !none.Include() {
		t.Errorf("permissions of an unknown role = %v", none)
	}
}

// Each built-in role may do what the next one may, and only the admin manages
// the users.
func TestBuiltInRoles(t *testing.T) {
	t.Parallel()

	roles := user.BuiltInRoles()
	permissions := func(name string) user.Permissions {
		return user.PermissionsOf(user.Held(roles, []string{name}))
	}
	admin, operator := permissions(user.RoleAdmin), permissions(
		user.RoleOperator,
	)

	if !slices.Equal(admin, user.AllPermissions()) ||
		!admin.Include(operator...) ||
		!operator.Include(permissions(user.RoleViewer)...) {
		t.Errorf("roles = %+v", roles)
	}

	for _, permission := range []user.Permission{
		user.ReadUsers, user.WriteUsers, user.WriteRoles,
	} {
		if operator.Include(permission) {
			t.Errorf("an operator has %s", permission)
		}
	}
}
