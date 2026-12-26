//go:build !functional && !integration

package user_test

import (
	"testing"

	"github.com/evcorehq/evcore/backend/internal/user"
)

const viewer = "viewer"

func TestHighestRole(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		want  user.Role
		names []string
	}{
		{names: []string{viewer, "admin", "operator"}, want: user.RoleAdmin},
		{names: []string{viewer, "operator"}, want: user.RoleOperator},
		{names: []string{"offline_access", viewer}, want: user.RoleViewer},
		{names: []string{"Admin", "offline_access"}, want: user.RoleNone},
		{names: nil, want: user.RoleNone},
	} {
		if got := user.HighestRole(test.names); got != test.want {
			t.Errorf("%v: role = %q, want %q", test.names, got, test.want)
		}
	}
}

func TestRole_May(t *testing.T) {
	t.Parallel()

	roles := []user.Role{
		user.RoleNone, user.RoleViewer, user.RoleOperator, user.RoleAdmin,
	}

	for has, role := range roles {
		for needs, needed := range roles {
			if got := role.May(needed); got != (has >= needs) {
				t.Errorf("%q may do what %q may: %v", role, needed, got)
			}
		}
	}

	if user.Role("guest").May(user.RoleViewer) {
		t.Error("an unknown role may do something")
	}
}
