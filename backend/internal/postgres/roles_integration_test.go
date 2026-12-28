//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
)

const roleName = "clerk"

func newRole(scope user.Scope) user.Role {
	return user.Role{
		Name: roleName, Description: "At the desk", Scope: scope,
		Permissions: user.Permissions{user.ReadStations}, BuiltIn: false,
	}
}

// A second Set replaces the role and its sites, and a site that is gone leaves
// the role.
func TestRoles_Set(t *testing.T) {
	t.Parallel()

	const first, second = 0, 1

	conn := testdb.Pool(t)
	roles, sites := postgres.NewRoles(conn), postgres.NewSites(conn)
	stored := addSites(t, sites)
	one := []int64{stored[first].ID}
	both := []int64{stored[first].ID, stored[second].ID}

	for _, scope := range []user.Scope{
		{Sites: one, Every: false},
		{Sites: both, Every: false},
		{Sites: []int64{}, Every: true},
		{Sites: both, Every: false},
		{Sites: one, Every: false},
	} {
		want := newRole(scope)

		refused := roles.Set(t.Context(), want)

		got, err := roles.Get(t.Context(), want.Name)
		if errors.Join(refused, err) != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Get = %+v, %v, %v; want %+v", got, refused, err, want)
		}
	}

	err := sites.Remove(t.Context(), stored[first].ID)
	if err != nil {
		t.Fatal(err)
	}

	got, err := roles.Get(t.Context(), roleName)
	if err != nil || !reflect.DeepEqual(
		got.Scope, user.Scope{Sites: []int64{}, Every: false},
	) {
		t.Errorf("without its site: %+v, %v", got, err)
	}
}

func TestRoles_Refuses(t *testing.T) {
	t.Parallel()

	const noSuchSite = 9

	roles := postgres.NewRoles(testdb.Pool(t))
	lost := user.Scope{Sites: []int64{noSuchSite}, Every: false}

	err := roles.Set(t.Context(), newRole(lost))
	if !errors.Is(err, user.ErrInvalid) {
		t.Errorf("Set: error = %v, want ErrInvalid", err)
	}

	// Nothing of the refused role stays.
	err = roles.Remove(t.Context(), roleName)
	if !errors.Is(err, user.ErrNotFound) {
		t.Errorf("Remove: error = %v, want ErrNotFound", err)
	}
}

func TestSites_StationsIn(t *testing.T) {
	t.Parallel()

	const (
		first, second = 0, 1
		last          = "b"
	)

	sites := postgres.NewSites(testdb.Pool(t))
	stored := addSites(t, sites)
	here := []int64{stored[first].ID}

	for name, siteID := range map[string]int64{
		"B": stored[first].ID, "A": stored[first].ID, "C": stored[second].ID,
	} {
		err := sites.Move(t.Context(), name, siteID)
		if err != nil {
			t.Fatal(err)
		}
	}

	for after, want := range map[string][]string{
		"": {"a", last}, "a": {last}, last: nil,
	} {
		got, err := sites.StationsIn(t.Context(), here, after, pageSize)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("after %q: %v, %v; want %v", after, got, err, want)
		}
	}
}
