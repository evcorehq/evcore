//go:build !functional && !integration

package user_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// The sites of the tests.
const (
	north = 1
	south = 2
	west  = 3
)

func newUser(roles ...user.Role) user.User {
	return user.User{Subject: "7f3a", Name: "ana", Roles: nil, Granted: roles}
}

// newRole returns a role for the sites, or for every site without one.
func newRole(
	t *testing.T, permission user.Permission, sites ...int64,
) user.Role {
	t.Helper()

	scope := user.Everywhere()

	if len(sites) > user.NoSite {
		var err error

		scope, err = user.NewScope(sites)
		if err != nil {
			t.Fatal(err)
		}
	}

	role, err := user.NewRole(
		"some-role", "", []string{string(permission)}, scope,
	)
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func TestNewScope(t *testing.T) {
	t.Parallel()

	got, err := user.NewScope([]int64{south, north, south})
	if err != nil || !slices.Equal(got.Sites, []int64{north, south}) ||
		got.Has(west) || got.Has(user.NoSite) {
		t.Errorf("NewScope = %+v, %v", got, err)
	}

	for _, sites := range [][]int64{nil, {}, {user.NoSite}, {north, -south}} {
		_, err = user.NewScope(sites)
		if !errors.Is(err, user.ErrInvalid) {
			t.Errorf("%v: error = %v, want ErrInvalid", sites, err)
		}
	}
}

// What belongs to no site needs a role for every site.
func TestNewRole_ForSomeSites(t *testing.T) {
	t.Parallel()

	scope, err := user.NewScope([]int64{north})
	if err != nil {
		t.Fatal(err)
	}

	for _, permission := range user.AllPermissions() {
		_, err = user.NewRole(
			support, "", []string{string(permission)}, scope,
		)
		refused := slices.Contains([]user.Permission{
			user.ReadTokens, user.WriteTokens, user.ReadAudit, user.ReadUsers,
			user.WriteUsers, user.WriteRoles,
		}, permission)

		if errors.Is(err, user.ErrInvalid) != refused {
			t.Errorf("%s: error = %v", permission, err)
		}
	}
}

func TestUser_MayAt(t *testing.T) {
	t.Parallel()

	ana := newUser(
		newRole(t, user.ReadStations, north),
		newRole(t, user.WriteStations, south),
		newRole(t, user.ReadSessions),
	)

	for _, test := range []struct {
		permission user.Permission
		siteID     int64
		want       bool
	}{
		{user.ReadStations, north, true},
		{user.ReadStations, south, true},
		{user.ReadStations, west, false},
		{user.ReadStations, user.NoSite, false},
		{user.WriteStations, north, false},
		{user.WriteStations, south, true},
		{user.ReadSessions, west, true},
		{user.ReadSessions, user.NoSite, true},
		{user.ReadSites, north, false},
	} {
		if ana.MayAt(test.permission, test.siteID) != test.want {
			t.Errorf("%+v is wrong", test)
		}
	}

	// A role whose last site is gone allows nothing.
	left := newRole(t, user.ReadStations, north)
	left.Scope.Sites = nil

	if newUser(left).May(user.ReadStations) {
		t.Error("a role without a site allows something")
	}
}

func TestUser_Covers(t *testing.T) {
	t.Parallel()

	ana := newUser(
		newRole(t, user.WriteStations, north, south),
		newRole(t, user.ReadStations),
	)

	for name, test := range map[string]struct {
		role user.Role
		want bool
	}{
		"fewer sites":     {newRole(t, user.WriteStations, south), true},
		"another site":    {newRole(t, user.WriteStations, south, west), false},
		"every site":      {newRole(t, user.WriteStations), false},
		"from every site": {newRole(t, user.ReadStations, west), true},
		"another right":   {newRole(t, user.ReadSessions, north), false},
	} {
		if ana.Covers(test.role) != test.want {
			t.Errorf("%s: Covers = %v", name, !test.want)
		}
	}
}
