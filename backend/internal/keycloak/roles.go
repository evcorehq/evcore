package keycloak

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/evcorehq/evcore/backend/internal/user"
)

const noNames = 0

// roleJSON is a role in Keycloak. It finds a role by its ID and its name.
type roleJSON struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// AddRoles gives a user more roles.
func (d *Directory) AddRoles(
	ctx context.Context, accountID string, names []string,
) error {
	return d.mapRoles(ctx, http.MethodPost, accountID, names)
}

// RemoveRoles takes roles from a user.
func (d *Directory) RemoveRoles(
	ctx context.Context, accountID string, names []string,
) error {
	return d.mapRoles(ctx, http.MethodDelete, accountID, names)
}

// DefineRole adds a role that users can have, or changes its description. The
// permissions stay in EVCore.
func (d *Directory) DefineRole(ctx context.Context, role user.Role) error {
	wanted := roleJSON{
		ID: "", Name: role.Name, Description: role.Description,
	}

	_, err := d.call(ctx, http.MethodPost, rolesPath, wanted, nil)
	if errors.Is(err, user.ErrConflict) {
		_, err = d.call(
			ctx, http.MethodPut, rolePath(role.Name), wanted, nil,
		)
	}

	if err != nil {
		return err
	}

	// Without this one, a program with the role cannot call the API.
	opensAPI, err := d.role(ctx, user.RoleAPI)
	if err != nil {
		return err
	}

	_, err = d.call(
		ctx, http.MethodPost, rolePath(role.Name)+"/composites",
		[]roleJSON{opensAPI}, nil,
	)

	return err
}

// ForgetRole deletes a role, and takes it from every user. A role that is not
// there is no error.
func (d *Directory) ForgetRole(ctx context.Context, name string) error {
	_, err := d.call(ctx, http.MethodDelete, rolePath(name), nil, nil)
	if errors.Is(err, user.ErrNotFound) {
		return nil
	}

	return err
}

func (d *Directory) mapRoles(
	ctx context.Context, method, accountID string, names []string,
) error {
	if len(names) == noNames {
		return nil
	}

	roles := make([]roleJSON, len(names))

	for index, name := range names {
		var err error

		roles[index], err = d.role(ctx, name)
		if err != nil {
			return err
		}
	}

	_, err := d.call(ctx, method, pathOf(accountID)+mappingsPath, roles, nil)

	return err
}

func (d *Directory) role(ctx context.Context, name string) (roleJSON, error) {
	var found roleJSON

	_, err := d.call(ctx, http.MethodGet, rolePath(name), nil, &found)

	return found, err
}

// rolesAt returns the names of the roles that a user has at a path of
// Keycloak.
func (d *Directory) rolesAt(
	ctx context.Context, accountID, at string,
) ([]string, error) {
	var found []roleJSON

	_, err := d.call(ctx, http.MethodGet, pathOf(accountID)+at, nil, &found)
	if err != nil {
		return nil, err
	}

	names := make([]string, len(found))
	for index, role := range found {
		names[index] = role.Name
	}

	return names, nil
}

func rolePath(name string) string {
	return rolesPath + "/" + url.PathEscape(name)
}
