//go:build !unit && !integration

package keycloak_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/keycloak"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	luisID = "id-luis"
	secret = "secret"
)

func newDirectory(
	t *testing.T, password string,
) (*keycloak.Directory, *testutil.Keycloak) {
	t.Helper()

	fake := testutil.NewKeycloak(t)

	return keycloak.New(fake.Address, "csms", password), fake
}

func newLuis(roles ...string) user.Profile {
	return user.Profile{
		Name: "luis", Email: "luis@example.org", FirstName: "Luis",
		LastName: "Gil", Roles: roles, Enabled: true,
	}
}

func TestDirectory_Create(t *testing.T) {
	t.Parallel()

	users, fake := newDirectory(t, secret)

	created, err := users.Create(t.Context(), newLuis(user.RoleViewer))
	if err != nil || created.ID != luisID ||
		created.Password != fake.Passwords[luisID] {
		t.Fatalf("Create = %+v, %v", created, err)
	}

	got, err := users.Get(t.Context(), created.ID)
	if err != nil || got.Email != "luis@example.org" || !got.Enabled ||
		!slices.Contains(got.Roles, user.RoleViewer) {
		t.Errorf("Get = %+v, %v", got, err)
	}
}

// A user without the wanted roles, and with a password that nobody saw, does
// not stay behind.
func TestDirectory_CreateLeavesNoHalfUser(t *testing.T) {
	t.Parallel()

	users, fake := newDirectory(t, secret)

	_, err := users.Create(t.Context(), newLuis("nothing"))
	if !errors.Is(err, user.ErrNotFound) || fake.Account(luisID) != nil {
		t.Errorf("error = %v, account = %v", err, fake.Account(luisID))
	}
}

// Get also says which roles come with a group.
func TestDirectory_GetHasTheEffectiveRoles(t *testing.T) {
	t.Parallel()

	users, _ := newDirectory(t, secret)

	got, err := users.Get(t.Context(), testutil.KeycloakGrouped)
	if err != nil || slices.Contains(got.Roles, user.RoleAdmin) ||
		!slices.Contains(got.Effective, user.RoleAdmin) {
		t.Errorf("Get = %+v, %v", got, err)
	}
}

func TestDirectory_WithAWrongSecret(t *testing.T) {
	t.Parallel()

	users, _ := newDirectory(t, "wrong")

	_, err := users.Get(t.Context(), testutil.KeycloakAna)
	if err == nil || errors.Is(err, user.ErrNotFound) {
		t.Errorf("error = %v", err)
	}
}

func TestDirectory_List(t *testing.T) {
	t.Parallel()

	const (
		start = 0
		first = 1
		most  = 1
	)

	users, _ := newDirectory(t, secret)

	got, err := users.List(t.Context(), "", first, most)
	if err != nil || len(got) != most ||
		got[start].ID != testutil.KeycloakBoss ||
		!slices.Contains(got[start].Roles, user.RoleKeycloakAdmin) {
		t.Errorf("List = %+v, %v", got, err)
	}
}

func TestDirectory_ChangesAUser(t *testing.T) {
	t.Parallel()

	users, fake := newDirectory(t, secret)
	ctx := t.Context()

	before, err := users.SetPassword(ctx, testutil.KeycloakAna)
	if err != nil || fake.Passwords[testutil.KeycloakAna] != before {
		t.Errorf("SetPassword = %q, %v", before, err)
	}

	err = errors.Join(
		users.Update(ctx, testutil.KeycloakAna, newLuis()),
		users.RemoveRoles(
			ctx, testutil.KeycloakAna, []string{user.RoleViewer},
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	got, err := users.Get(ctx, testutil.KeycloakAna)
	if err != nil || got.FirstName != "Luis" || got.Name != "ana" ||
		slices.Contains(got.Roles, user.RoleViewer) {
		t.Errorf("after the changes: %+v, %v", got, err)
	}

	err = users.Delete(ctx, testutil.KeycloakAna)
	if err != nil || fake.Account(testutil.KeycloakAna) != nil {
		t.Errorf("Delete: error = %v", err)
	}
}

// A second definition changes the role, and a role that is gone can go again.
func TestDirectory_Roles(t *testing.T) {
	t.Parallel()

	users, fake := newDirectory(t, secret)
	role := user.Role{
		Name: "clerk", Description: "", Permissions: nil, BuiltIn: false,
		Scope: user.Everywhere(),
	}

	err := errors.Join(
		users.DefineRole(t.Context(), role),
		users.DefineRole(t.Context(), role),
	)
	if err != nil || !slices.Contains(fake.Roles[role.Name], user.RoleAPI) {
		t.Errorf("roles = %v, error = %v", fake.Roles, err)
	}

	err = errors.Join(
		users.ForgetRole(t.Context(), role.Name),
		users.ForgetRole(t.Context(), role.Name),
	)
	if _, found := fake.Roles[role.Name]; found || err != nil {
		t.Errorf("roles = %v, error = %v", fake.Roles, err)
	}
}

// The errors of the caller are the ones of package user.
func TestDirectory_SaysWhyKeycloakRefuses(t *testing.T) {
	t.Parallel()

	users, _ := newDirectory(t, secret)
	nameless, taken := newLuis(), newLuis()
	nameless.Name, taken.Name = "", "ana"

	_, noName := users.Create(t.Context(), nameless)
	_, twice := users.Create(t.Context(), taken)
	_, unknown := users.SetPassword(t.Context(), luisID)

	for want, got := range map[error]error{
		user.ErrInvalid: noName, user.ErrConflict: twice,
		user.ErrNotFound: unknown,
	} {
		if !errors.Is(got, want) {
			t.Errorf("error = %v, want %v", got, want)
		}
	}
}
