//go:build !functional && !integration

package signin_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/signin"
)

// A claim gives roles that another token can hold, or an error and no role.
func FuzzRolesIn(f *testing.F) {
	for _, claim := range []string{
		"", `["operator","viewer"]`, `{"viewer":{"1":"evcore"},"admin":{}}`,
		"[]", "{}", "null", `["viewer",1]`, `"admin"`, "{", "1",
	} {
		f.Add([]byte(claim))
	}

	f.Fuzz(func(t *testing.T, claim []byte) {
		got, err := signin.RolesIn("roles", claim)
		if err == nil {
			wantSameRoles(t, got)
		} else if got != nil || !errors.Is(err, signin.ErrRoles) {
			t.Errorf("RolesIn(%q) = %q, %v", claim, got, err)
		}
	})
}

// wantSameRoles checks that a list with these roles gives them again.
func wantSameRoles(t *testing.T, roles []string) {
	t.Helper()

	claim, err := json.Marshal(roles)
	if err != nil {
		t.Fatal(err)
	}

	got, err := signin.RolesIn("roles", claim)
	if err != nil || !slices.Equal(got, roles) {
		t.Errorf("RolesIn(%q) = %q, %v; want %q", claim, got, err, roles)
	}
}
