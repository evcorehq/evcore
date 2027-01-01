//go:build !unit && !functional

package signin_test

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	// auth0Prefix starts the name of everything that the test makes.
	auth0Prefix  = "evcore-test-"
	auth0API     = "/api/v2"
	slash        = "/"
	auth0Clients = "/clients"
	auth0Lists   = "/connections"
	auth0Actions = "/actions/actions"
	auth0Roles   = "https://evcore.example/roles"
	// auth0Pause keeps the test below the two calls in a second that the free
	// plan allows.
	auth0Pause = 600 * time.Millisecond
)

// What puts the roles into the tokens. An operator needs the same two.
var (
	//go:embed testdata/auth0-login.js
	auth0Login string
	//go:embed testdata/auth0-program.js
	auth0Program string
)

// realAuth0 is an account at Auth0 that only this test uses.
type realAuth0 struct {
	admin console
	// name is the name of what this run makes.
	name string
	// personPath is the path of the person in the console.
	personPath    string
	programID     string
	programSecret string
}

// auth0Application is the answer about a new application.
//
//nolint:tagliatelle // the names of Auth0
type auth0Application struct {
	ID     string `json:"client_id"`
	Secret string `json:"client_secret"`
}

// TestService_WithAuth0 needs an account, so it runs only where the settings
// of one are.
func TestService_WithAuth0(t *testing.T) {
	t.Parallel()

	domain := os.Getenv("AUTH0_DOMAIN")
	if domain == "" {
		t.Skip("AUTH0_DOMAIN is not set")
	}

	provider := new(realAuth0)
	provider.name = fmt.Sprintf("%s%d", auth0Prefix, time.Now().Unix())
	provider.admin.address = "https://" + domain
	provider.admin.token = provider.token(
		t, os.Getenv("AUTH0_CLIENT_ID"), os.Getenv("AUTH0_CLIENT_SECRET"),
		provider.admin.address+auth0API+slash,
	)

	// A run that somebody stopped leaves its things behind.
	provider.clean(t)
	defer provider.clean(t)

	testProvider(t, provider)
}

func (a *realAuth0) token(
	t *testing.T, client, secret, audience string,
) string {
	t.Helper()

	return grant(t, a.admin.address+"/oauth/token", "", "", url.Values{
		grantType: {clientCredentials}, clientField: {client},
		"client_secret": {secret}, "audience": {audience},
	})
}

// call sends body as JSON to the console, and reads the answer into answer.
func (a *realAuth0) call(
	t *testing.T, method, path string, body, answer any,
) {
	t.Helper()
	time.Sleep(auth0Pause)

	if body == nil {
		a.admin.call(t, method, auth0API+path, "", answer)

		return
	}

	text, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	a.admin.call(t, method, auth0API+path, string(text), answer)
}

func (a *realAuth0) config(t *testing.T, address string) signin.Config {
	t.Helper()

	var csms, billing auth0Application

	a.call(t, http.MethodPost, auth0Clients, map[string]any{
		nameField:         a.name,
		"app_type":        "regular_web",
		"oidc_conformant": true,
		"callbacks":       []string{address + "/auth/csms/callback"},
		"allowed_logout_urls": []string{
			address + "/auth/csms/signed-out",
		},
		"grant_types": []string{
			"authorization_code",
			"refresh_token",
		},
		"token_endpoint_auth_method": "client_secret_basic",
		"jwt_configuration":          map[string]string{"alg": "RS256"},
	}, &csms)
	a.addPerson(t, csms.ID)
	a.addActions(t)

	a.call(t, http.MethodPost, auth0Clients, map[string]any{
		nameField: a.name + "-" + program, "app_type": "non_interactive",
		"grant_types":     []string{clientCredentials},
		"client_metadata": map[string]string{"role": user.RoleOperator},
	}, &billing)
	a.programID, a.programSecret = billing.ID, billing.Secret

	a.call(t, http.MethodPost, "/resource-servers", map[string]any{
		nameField: a.name, "identifier": a.audience(), "signing_alg": "RS256",
	}, nil)
	a.call(t, http.MethodPost, "/client-grants", map[string]any{
		clientField: billing.ID, "audience": a.audience(), "scope": []string{},
	}, nil)
	a.waitUntilActive(t)

	return signin.Config{
		PublicURL: address, Issuer: a.admin.address + slash,
		ProviderAddress: "",
		ClientID:        csms.ID, ClientSecret: csms.Secret,
		APIAudience: a.audience(), RolesClaim: auth0Roles,
		Scopes: "openid profile offline_access",
	}
}

// audience returns the name of the API of the CSMS.
func (a *realAuth0) audience() string { return "https://" + a.name }

// addPerson adds a list of users for the application, with the person in it.
func (a *realAuth0) addPerson(t *testing.T, application string) {
	t.Helper()

	var list created

	a.call(t, http.MethodPost, auth0Lists, map[string]any{
		nameField: a.name, "strategy": "auth0",
		"options": map[string]bool{
			"requires_username": true, "disable_signup": true,
		},
	}, &list)
	a.setList(t, list.ID, application, true)
	// Auth0 lets only a program of the list add a user.
	a.setList(t, list.ID, os.Getenv("AUTH0_CLIENT_ID"), true)

	// Auth0 gives a new application the lists of the account too.
	var lists []auth0Item

	a.call(t, http.MethodGet, auth0Lists, nil, &lists)

	for _, other := range lists {
		if other.ID != list.ID {
			a.setList(t, other.ID, application, false)
		}
	}

	//nolint:tagliatelle // the name of Auth0
	var one struct {
		ID string `json:"user_id"`
	}

	a.call(t, http.MethodPost, "/users", map[string]any{
		"connection":     a.name,
		usernameField:    person,
		passwordField:    personPassword,
		"email":          person + "@evcore.example",
		"email_verified": true,
		"app_metadata":   map[string][]string{"roles": {user.RoleOperator}},
	}, &one)
	a.personPath = "/users/" + url.PathEscape(one.ID)
}

// setList says whether the users of a list can use an application.
func (a *realAuth0) setList(
	t *testing.T, list, application string, on bool,
) {
	t.Helper()
	a.call(t, http.MethodPatch, auth0Lists+slash+list+"/clients",
		[]map[string]any{{clientField: application, "status": on}}, nil)
}

// addActions adds the two programs that put the roles into the tokens.
func (a *realAuth0) addActions(t *testing.T) {
	t.Helper()

	for _, action := range []struct{ trigger, version, code string }{
		{trigger: "post-login", version: "v3", code: auth0Login},
		{trigger: "credentials-exchange", version: "v2", code: auth0Program},
	} {
		name := a.name + "-" + action.trigger

		var made created

		a.call(t, http.MethodPost, auth0Actions, map[string]any{
			nameField: name, "code": action.code, "runtime": "node22",
			"supported_triggers": []map[string]string{
				{"id": action.trigger, "version": action.version},
			},
		}, &made)
		a.waitUntilBuilt(t, made.ID)
		a.call(
			t, http.MethodPost, auth0Actions+slash+made.ID+"/deploy",
			struct{}{}, nil,
		)
		a.bind(t, action.trigger, []map[string]any{
			{
				"display_name": name,
				"ref": map[string]string{
					"type":  "action_id",
					"value": made.ID,
				},
			},
		})
	}
}

func (a *realAuth0) waitUntilBuilt(t *testing.T, action string) {
	t.Helper()

	const tries = 60

	for range tries {
		var state struct {
			Status string `json:"status"`
		}

		a.call(
			t, http.MethodGet, auth0Actions+slash+action, nil, &state,
		)

		if state.Status == "built" {
			return
		}
	}

	t.Fatal("Auth0 does not build the action")
}

// waitUntilActive waits until the tokens have the roles. Auth0 uses
// new actions some time after the change.
func (a *realAuth0) waitUntilActive(t *testing.T) {
	t.Helper()

	const (
		tries = 15
		pause = 10 * time.Second
	)

	for range tries {
		_, rest, _ := strings.Cut(a.programToken(t), ".")
		claims, _, _ := strings.Cut(rest, ".")

		text, err := base64.RawURLEncoding.DecodeString(claims)
		if err != nil {
			t.Fatal(err)
		}

		if strings.Contains(string(text), auth0Roles) {
			return
		}

		t.Log("the tokens have no roles yet")
		time.Sleep(pause)
	}

	t.Fatal("Auth0 does not put the roles into the tokens")
}

// bind replaces what runs at a trigger.
func (a *realAuth0) bind(
	t *testing.T, trigger string, bindings []map[string]any,
) {
	t.Helper()
	a.call(
		t, http.MethodPatch, "/actions/triggers/"+trigger+"/bindings",
		map[string]any{"bindings": bindings}, nil,
	)
}

// auth0Item is one thing in the lists of Auth0. An application has a
// ClientID, and the others have an ID.
//
//nolint:tagliatelle // the names of Auth0
type auth0Item struct {
	ID       string `json:"id"`
	ClientID string `json:"client_id"`
	Name     string `json:"name"`
}

func (i auth0Item) isFromTest() bool {
	return strings.HasPrefix(i.Name, auth0Prefix)
}

// clean removes what this test makes, also from an earlier run. The users go
// with their list.
func (a *realAuth0) clean(t *testing.T) {
	t.Helper()

	var actions struct {
		Actions []auth0Item `json:"actions"`
	}

	a.call(t, http.MethodGet, auth0Actions, nil, &actions)

	// Auth0 deletes no action that a trigger runs. An account that never had
	// an action has no triggers.
	if slices.ContainsFunc(actions.Actions, auth0Item.isFromTest) {
		a.bind(t, "post-login", []map[string]any{})
		a.bind(t, "credentials-exchange", []map[string]any{})
	}

	a.remove(t, auth0Actions, actions.Actions)

	for _, path := range []string{
		auth0Clients, auth0Lists, "/resource-servers",
	} {
		var items []auth0Item

		a.call(t, http.MethodGet, path, nil, &items)
		a.remove(t, path, items)
	}
}

// remove deletes the items that this test made.
func (a *realAuth0) remove(t *testing.T, path string, items []auth0Item) {
	t.Helper()

	for _, one := range items {
		if one.isFromTest() {
			a.call(
				t, http.MethodDelete, path+slash+one.ID+one.ClientID, nil, nil,
			)
		}
	}
}

func (a *realAuth0) setRole(t *testing.T, role string) {
	t.Helper()
	a.call(t, http.MethodPatch, a.personPath, map[string]any{
		"app_metadata": map[string][]string{"roles": {role}},
	}, nil)
}

func (a *realAuth0) block(t *testing.T) {
	t.Helper()
	a.call(
		t,
		http.MethodPatch,
		a.personPath,
		map[string]bool{"blocked": true},
		nil,
	)
}

func (a *realAuth0) programToken(t *testing.T) string {
	t.Helper()

	return a.token(t, a.programID, a.programSecret, a.audience())
}
