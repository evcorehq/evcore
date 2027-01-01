//go:build !unit && !integration

package signin_test

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// The names of claims.
const (
	audienceClaim = "aud"
	rolesClaim    = "roles"
	realmClaim    = "realm_access"
	issuerClaim   = "iss"
	expiryClaim   = "exp"
)

// bearer is the start of the header with an access token.
const bearer = "Bearer "

// authorized returns who sends a request with the header.
func (b *browser) authorized(header string) (user.User, error) {
	request := b.request(http.MethodGet, "/api/v1/sites")
	request.Header.Set("Authorization", header)

	return b.service.User(request) //nolint:wrapcheck // the test reads it
}

func TestService_AcceptsAnAccessToken(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	operator := []string{user.RoleOperator}

	for name, test := range map[string]struct {
		claims map[string]any
		want   user.User
	}{
		"of Keycloak": {
			claims: map[string]any{
				audienceClaim:        []string{audience, "account"},
				"preferred_username": "service-account-billing",
				realmClaim:           map[string]any{rolesClaim: operator},
			},
			want: user.User{
				Subject: subject, Name: "service-account-billing",
				Roles: operator, Granted: nil,
			},
		},
		"of another provider": {
			claims: map[string]any{
				audienceClaim: audience, rolesClaim: operator,
			},
			want: user.User{
				Subject: subject, Name: subject, Roles: operator,
				Granted: nil,
			},
		},
		"with the roles in an object": {
			claims: map[string]any{
				audienceClaim: audience, rolesClaim: map[string]any{
					user.RoleViewer: nil,
					user.RoleOperator: map[string]any{
						"1": "a.example",
					},
				},
			},
			want: user.User{
				Subject: subject, Name: subject,
				Roles:   []string{user.RoleOperator, user.RoleViewer},
				Granted: nil,
			},
		},
		"without a role": {
			claims: map[string]any{audienceClaim: audience},
			want: user.User{
				Subject: subject, Name: subject, Roles: nil, Granted: nil,
			},
		},
	} {
		got, err := client.authorized(
			"bearer " + client.provider.sign(test.claims),
		)
		if err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: %+v, %v; want %+v", name, got, err, test.want)
		}
	}
}

func TestService_RefusesAnAccessToken(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)
	// The login of the browser does not help a wrong token.
	client.signIn()

	other := newProvider(t)
	valid := map[string]any{audienceClaim: audience}

	for name, header := range map[string]string{
		"an ID token": bearer + client.provider.idToken(),
		"an expired token": bearer + client.provider.sign(map[string]any{
			audienceClaim: audience,
			expiryClaim:   time.Now().Add(-time.Minute).Unix(),
		}),
		"another issuer": bearer + client.provider.sign(map[string]any{
			audienceClaim: audience, issuerClaim: other.address,
		}),
		"another key": bearer + other.sign(map[string]any{
			audienceClaim: audience, issuerClaim: client.provider.address,
		}),
		"an ID token that has the audience of the API": bearer +
			client.provider.sign(map[string]any{
				audienceClaim: []string{clientID, audience},
			}),
		"an ID token of another program": bearer +
			client.provider.sign(map[string]any{
				audienceClaim: []string{"other", audience}, "at_hash": "a",
			}),
		"no token":       bearer,
		"another scheme": "Basic " + client.provider.sign(valid),
	} {
		got, err := client.authorized(header)
		if !errors.Is(err, signin.ErrSignedOut) {
			t.Errorf("%s: %+v, %v; want ErrSignedOut", name, got, err)
		}
	}
}

// A claim of another name replaces the default ones.
func TestService_ReadsTheRolesInTheClaimOfTheSettings(t *testing.T) {
	t.Parallel()

	const claim = "https://evcore.example/roles"

	client := newBrowser(t, publicURL)
	client.rolesClaim(claim)

	got, err := client.authorized(bearer + client.provider.sign(map[string]any{
		audienceClaim: audience, claim: []string{user.RoleViewer},
		rolesClaim: []string{"admin"},
		realmClaim: map[string]any{rolesClaim: []string{"admin"}},
	}))
	if err != nil || !reflect.DeepEqual(got.Roles, []string{user.RoleViewer}) {
		t.Errorf("roles = %v, %v", got.Roles, err)
	}
}

// Roles that nobody can read are a wrong setting, not a user without rights.
func TestService_FailsWithoutAListOfRoles(t *testing.T) {
	t.Parallel()

	client := newBrowser(t, publicURL)

	for name, claims := range map[string]map[string]any{
		"a yes":          {rolesClaim: true},
		"a wrong object": {realmClaim: map[string]any{rolesClaim: true}},
	} {
		claims[audienceClaim] = audience

		got, err := client.authorized(bearer + client.provider.sign(claims))
		if err == nil || errors.Is(err, signin.ErrSignedOut) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}
