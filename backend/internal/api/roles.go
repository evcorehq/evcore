package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/user"
)

const nameParameter = "name"

type roleJSON struct {
	roleFieldsJSON

	Name    string `json:"name"`
	BuiltIn bool   `json:"builtIn"`
}

type roleFieldsJSON struct {
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type rolesJSON struct {
	Roles []roleJSON `json:"roles"`
}

func (h *handler) listRoles(request *http.Request) (answer, error) {
	roles, err := h.roles.List(request.Context())
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(rolesJSON{Roles: convert(roles, newRole)}), nil
}

func (h *handler) setRole(request *http.Request) (answer, error) {
	var body roleFieldsJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	role, err := user.NewRole(
		request.PathValue(nameParameter), body.Description, body.Permissions,
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	ctx := request.Context()

	err = h.mayChangeRole(ctx, role.Name, role)
	if err != nil {
		return answer{}, err
	}

	// A role in Keycloak alone allows nothing, so a second try completes one
	// that failed halfway.
	if h.directory != nil {
		err = h.directory.DefineRole(ctx, role)
		if err != nil {
			return answer{}, err //nolint:wrapcheck // it says enough
		}
	}

	err = h.roles.Set(ctx, role)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(newRole(role)), nil
}

func (h *handler) deleteRole(request *http.Request) (answer, error) {
	ctx, name := request.Context(), request.PathValue(nameParameter)

	role, err := h.roles.Get(ctx, name)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	if role.BuiltIn {
		return answer{}, fmt.Errorf(
			"%w: %s is a built-in role", user.ErrConflict, name,
		)
	}

	err = mayGive(callerOf(ctx), []user.Role{role})
	if err != nil {
		return answer{}, err
	}

	// Keycloak comes first: with a new role of the same name, the users that
	// still have the old one would get its permissions.
	if h.directory != nil {
		err = h.directory.ForgetRole(ctx, name)
		if err != nil {
			return answer{}, err //nolint:wrapcheck // it says enough
		}
	}

	return done(), h.roles.Remove(ctx, name)
}

// mayChangeRole checks that the caller has the permissions of the new role, and
// of the one that it replaces.
func (h *handler) mayChangeRole(
	ctx context.Context, name string, next user.Role,
) error {
	roles, err := h.roles.List(ctx)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	return mayGive(
		callerOf(ctx), append(user.Held(roles, []string{name}), next),
	)
}

// mayGive checks that the caller has every permission in roles. So nobody can
// give more rights than their own, to themselves or to others.
func mayGive(caller user.User, roles []user.Role) error {
	if caller.Permissions.Include(user.PermissionsOf(roles)...) {
		return nil
	}

	return fmt.Errorf(
		"%w: this needs a permission that you do not have", user.ErrForbidden,
	)
}

func newRole(from user.Role) roleJSON {
	return roleJSON{
		Name: from.Name, BuiltIn: from.BuiltIn, roleFieldsJSON: roleFieldsJSON{
			Description: from.Description,
			Permissions: convert(
				from.Permissions,
				func(one user.Permission) string { return string(one) },
			),
		},
	}
}

func namesOf(roles []user.Role) []string {
	return convert(roles, func(role user.Role) string { return role.Name })
}
