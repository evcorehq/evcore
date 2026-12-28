package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// Roles is the table of the roles that the operator defines, together with the
// built-in ones. Build it with [NewRoles]. It is safe for concurrent use.
type Roles struct {
	queries *gen.Queries
}

// NewRoles returns the roles of conn. Run [Migrate] first.
func NewRoles(conn *sql.DB) *Roles {
	return &Roles{queries: gen.New(conn)}
}

// List returns every role, the built-in ones first.
func (r *Roles) List(ctx context.Context) ([]user.Role, error) {
	rows, err := r.queries.ListRoles(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: list roles: %w", err)
	}

	roles := user.BuiltInRoles()

	for _, row := range rows {
		permissions, err := fromList[user.Permission](row.Permissions)
		if err != nil {
			return nil, err
		}

		var sites []int64

		err = json.Unmarshal(row.Sites, &sites)
		if err != nil {
			return nil, fmt.Errorf("postgres: read the sites: %w", err)
		}

		roles = append(roles, user.Role{
			Name: row.Name, Description: row.Description,
			Permissions: permissions, BuiltIn: false,
			Scope: user.Scope{Sites: sites, Every: row.EverySite},
		})
	}

	return roles, nil
}

// Get returns the role with the name, or [user.ErrNotFound].
func (r *Roles) Get(ctx context.Context, name string) (user.Role, error) {
	roles, err := r.List(ctx)
	if err != nil {
		return user.Role{}, err
	}

	index := slices.IndexFunc(roles, func(role user.Role) bool {
		return role.Name == name
	})
	if index < noRows {
		return user.Role{}, user.ErrNotFound
	}

	return roles[index], nil
}

// Set adds a role of the operator, or replaces the one with the same name. It
// returns [user.ErrInvalid] for a site that does not exist.
func (r *Roles) Set(ctx context.Context, role user.Role) error {
	permissions, err := toList(role.Permissions)
	if err != nil {
		return err
	}

	sites, err := toList(role.Scope.Sites)
	if err != nil {
		return err
	}

	err = r.queries.SetRole(ctx, gen.SetRoleParams{
		Name: role.Name, Description: role.Description,
		Permissions: permissions, EverySite: role.Scope.Every, Sites: sites,
	})
	if isMissing(err) {
		return fmt.Errorf("%w: there is no such site", user.ErrInvalid)
	}

	if err != nil {
		return fmt.Errorf("postgres: set role: %w", err)
	}

	return nil
}

// Remove deletes a role of the operator, or returns [user.ErrNotFound].
func (r *Roles) Remove(ctx context.Context, name string) error {
	removed, err := r.queries.RemoveRole(ctx, name)
	if err != nil {
		return fmt.Errorf("postgres: remove role: %w", err)
	}

	if removed == noRows {
		return user.ErrNotFound
	}

	return nil
}

// toList returns the items as a list in JSON.
func toList[T any](items []T) (json.RawMessage, error) {
	if items == nil {
		items = []T{}
	}

	list, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("postgres: write a list: %w", err)
	}

	return list, nil
}

// fromList returns the names in a list in JSON.
func fromList[T ~string](list json.RawMessage) ([]T, error) {
	var names []T

	err := json.Unmarshal(list, &names)
	if err != nil {
		return nil, fmt.Errorf("postgres: read a list: %w", err)
	}

	return names, nil
}
