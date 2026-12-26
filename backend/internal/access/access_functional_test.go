//go:build !unit && !integration

package access_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/access"
	"github.com/evcorehq/evcore/backend/internal/user"
)

var errAway = errors.New("away")

// visitor signs every request in with some roles.
type visitor struct {
	err   error
	roles []string
}

func (v visitor) User(*http.Request) (user.User, error) {
	return user.User{
		Subject: "7f3a", Name: "ana", Roles: v.roles, Permissions: nil,
	}, v.err
}

func (visitor) Register(*http.ServeMux) {}

// table has the roles.
type table struct {
	err error
}

func (t table) List(context.Context) ([]user.Role, error) {
	return append(user.BuiltInRoles(), user.Role{
		Name: "clerk", Description: "", BuiltIn: false,
		Permissions: user.Permissions{user.ReadUsers},
	}), t.err
}

func TestService_User(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		signIn visitor
		roles  table
		err    error
		want   user.Permissions
	}{
		"two roles": {
			signIn: visitor{err: nil, roles: []string{"clerk", "viewer"}},
			roles:  table{err: nil}, err: nil,
			want: user.Permissions{
				user.ReadStations, user.ReadSites, user.ReadTokens,
				user.ReadSessions, user.ReadAudit, user.ReadUsers,
			},
		},
		"an unknown role": {
			signIn: visitor{err: nil, roles: []string{"guest"}},
			roles:  table{err: nil}, err: nil, want: nil,
		},
		"nobody": {
			signIn: visitor{err: errAway, roles: nil},
			roles:  table{err: nil}, err: errAway, want: nil,
		},
		"no database": {
			signIn: visitor{err: nil, roles: []string{"admin"}},
			roles:  table{err: errAway}, err: errAway, want: nil,
		},
	} {
		got, err := access.New(test.signIn, test.roles).User(
			httptest.NewRequestWithContext(
				t.Context(), http.MethodGet, "/", http.NoBody,
			),
		)
		if !errors.Is(err, test.err) ||
			len(got.Permissions) != len(test.want) ||
			!got.Permissions.Include(test.want...) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}
