package user

import (
	"fmt"
	"slices"
)

// NoSite is the site of what belongs to none, such as a new station.
const NoSite = 0

const noSites = 0

// Scope is where a role counts. Its zero value is nowhere.
type Scope struct {
	// Sites are the ids of the sites, in order. The list is empty for a scope
	// with every site.
	Sites []int64
	// Every includes the sites that come later, and what belongs to none.
	Every bool
}

// Everywhere returns the scope with every site.
func Everywhere() Scope {
	return Scope{Sites: nil, Every: true}
}

// NewScope returns the scope with the sites, or [ErrInvalid] when there is
// none.
func NewScope(sites []int64) (Scope, error) {
	if len(sites) == noSites || slices.Min(sites) <= NoSite {
		return Scope{}, fmt.Errorf(
			"%w: a role needs every site, or a list of sites", ErrInvalid,
		)
	}

	return Scope{
		Sites: slices.Compact(slices.Sorted(slices.Values(sites))),
		Every: false,
	}, nil
}

// Has reports whether the scope includes a site. Only [Everywhere] includes
// [NoSite].
func (s Scope) Has(siteID int64) bool {
	return s.Every || slices.Contains(s.Sites, siteID)
}

// Reach returns where the user has a permission.
func (u User) Reach(permission Permission) Scope {
	reach := Scope{Sites: nil, Every: false}

	for _, role := range u.Granted {
		if !role.Permissions.Include(permission) {
			continue
		}

		if role.Scope.Every {
			return Everywhere()
		}

		reach.Sites = append(reach.Sites, role.Scope.Sites...)
	}

	slices.Sort(reach.Sites)
	reach.Sites = slices.Compact(reach.Sites)

	return reach
}

// May reports whether the user has a permission somewhere.
func (u User) May(permission Permission) bool {
	reach := u.Reach(permission)

	return reach.Every || len(reach.Sites) > noSites
}

// MayAt reports whether the user has a permission at a site.
func (u User) MayAt(permission Permission, siteID int64) bool {
	return u.Reach(permission).Has(siteID)
}

// Covers reports whether the user may do all that a role allows, everywhere
// where the role counts.
func (u User) Covers(role Role) bool {
	return !slices.ContainsFunc(role.Permissions, func(one Permission) bool {
		reach := u.Reach(one)
		if role.Scope.Every {
			return !reach.Every
		}

		return slices.ContainsFunc(role.Scope.Sites, func(siteID int64) bool {
			return !reach.Has(siteID)
		})
	})
}
