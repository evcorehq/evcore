//go:build !unit && !functional

package api_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	users    = "GET /users"
	addUser  = "POST /users"
	newOne   = "PUT /roles/new"
	roles    = "GET /roles"
	oneUser  = "/users/"
	password = "/password"
	oneRole  = "/roles/"
	refused  = http.StatusForbidden
	manager  = "manager"
	clerk    = "clerk"
	fields   = `{"enabled": true, "email": "ana@example.org",
		"firstName": "Ana", "lastName": "Ruiz", "roles": ["operator"]}`
	luis = `{"name": "luis", "enabled": true, "roles": ["viewer"]}`
	// notYours is a part of the message about a right that is missing.
	notYours = "a permission that you do not have"
	noUser   = "not found"
	// emptyRole is a role without a permission.
	emptyRole = `{"description": "", "everySite": true, "permissions": []}`
	emptyList = "[]"

	get    = "GET "
	put    = "PUT "
	post   = "POST "
	remove = "DELETE "
)

// newAdmin returns a client that is signed in as an admin.
func newAdmin(t *testing.T) *client {
	t.Helper()

	tested := newClient(t)
	tested.users.role = user.RoleAdmin

	return tested
}

// person is what the tests read of a user.
type person struct {
	ID            string
	Roles         []string
	KeycloakAdmin bool
}

// named is what the tests read of a role.
type named struct {
	Name    string
	BuiltIn bool
}

// people is a page of users.
type people struct {
	NextPageToken string
	Users         []person
}

// secret is the answer with a password.
type secret struct {
	Password string
	User     person
}

// do makes a call that works, and reads its answer into target.
func (c *client) do(line, body string, target any) {
	c.t.Helper()

	recorder := c.send(line, body)
	if recorder.Code >= http.StatusBadRequest {
		c.t.Fatalf("%s: %d %s", line, recorder.Code, recorder.Body)
	}

	err := json.Unmarshal(recorder.Body.Bytes(), target)
	if err != nil {
		c.t.Fatal(err)
	}
}

// define sets a role.
func (c *client) define(name, permissions string) {
	c.t.Helper()
	c.do(
		put+oneRole+name,
		`{"description": "", "everySite": true, "permissions": [`+
			permissions+`]}`,
		new(any),
	)
}

func TestAPI_Users(t *testing.T) {
	t.Parallel()

	const ana = "/users/" + testutil.KeycloakAna

	tested := newAdmin(t)

	var first, second secret

	tested.do(addUser, luis, &first)

	accountID := first.User.ID
	if first.Password == "" ||
		tested.keycloak.Passwords[accountID] != first.Password {
		t.Errorf("the first password is %q", first.Password)
	}

	changed := `{"id": "id-ana", "name": "ana", "enabled": true,
		"createdAt": "2026-12-26T10:00:00Z", "email": "ana@example.org",
		"firstName": "Ana", "lastName": "Ruiz", "roles": ["operator"],
		"keycloakAdmin": false}`

	tested.run([]step{
		{addUser, luis, "same username", conflict},
		{put + ana, fields, changed, okay},
		{get + ana, noBody, changed, okay},
		{remove + oneUser + accountID, noBody, noBody, gone},
		{get + oneUser + accountID, noBody, noUser, missing},
		{
			get + oneUser + testutil.KeycloakProgram, noBody, noUser,
			missing,
		},
	})

	if tested.keycloak.Account(testutil.KeycloakAna)["locale"] != "es" {
		t.Error("the change removed an attribute of Keycloak")
	}

	tested.do(post+ana+password, noBody, &second)

	if second.Password == "" ||
		tested.keycloak.Passwords[testutil.KeycloakAna] != second.Password {
		t.Errorf("the new password is %q", second.Password)
	}
}

func TestAPI_ListsTheUsers(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	ana := person{
		ID: testutil.KeycloakAna, Roles: []string{user.RoleViewer},
		KeycloakAdmin: false,
	}
	boss := person{
		ID: testutil.KeycloakBoss, Roles: []string{user.RoleAdmin},
		KeycloakAdmin: true,
	}
	grouped := person{
		ID: testutil.KeycloakGrouped, Roles: []string{}, KeycloakAdmin: false,
	}

	for query, want := range map[string]people{
		"?pageSize=2": {
			Users: []person{ana, boss}, NextPageToken: "2",
		},
		"?pageSize=2&pageToken=2": {
			Users: []person{grouped}, NextPageToken: "",
		},
		"?search=ana": {Users: []person{ana}, NextPageToken: ""},
	} {
		var got people

		tested.do(users+query, noBody, &got)

		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", query, got, want)
		}
	}
}

func TestAPI_RefusesWrongUsers(t *testing.T) {
	t.Parallel()

	const ana = "PUT /users/" + testutil.KeycloakAna

	newAdmin(t).run([]step{
		{addUser, `{"name": "x", "roles": []}`, "enabled is missing", wrong},
		{
			addUser,
			`{"name": "x", "enabled": true, "roles": ["keycloak-admin"]}`,
			"there are no roles",
			wrong,
		},
		{
			addUser, `{"name": "", "enabled": true, "roles": []}`,
			"User name is missing", wrong,
		},
		{addUser, emptyList, "", wrong},
		{ana, emptyList, "", wrong},
		{ana, `{"roles": []}`, "enabled is missing", wrong},
		{users + "?pageToken=x", noBody, "", wrong},
		{users + "?pageSize=x", noBody, "", wrong},
		{users + "?search=%00", noBody, "", wrong},
		{"DELETE /users/id-nobody", noBody, noUser, missing},
		{"POST /users/id-nobody/password", noBody, noUser, missing},
	})
}

// Nobody can get more rights, or give more than their own.
func TestAPI_StopsAnEscalation(t *testing.T) {
	t.Parallel()

	const (
		ana     = oneUser + testutil.KeycloakAna
		boss    = oneUser + testutil.KeycloakBoss
		grouped = oneUser + testutil.KeycloakGrouped
		console = "in its console"
		viewers = `{"enabled": true, "roles": ["viewer"]}`
	)

	tested := newAdmin(t)
	tested.run([]step{
		// An administrator of Keycloak has more rights than an admin.
		{post + boss + password, noBody, console, conflict},
		{put + boss, viewers, console, conflict},
		{remove + boss, noBody, console, conflict},
	})
	tested.define(manager, `"users.write", "roles.write"`)
	tested.define(clerk, `"users.read"`)

	tested.users.role = manager
	tested.run([]step{
		{put + ana, fields, notYours, refused},
		{addUser, luis, notYours, refused},
		// Ana sees the stations, which a manager does not.
		{post + ana + password, noBody, notYours, refused},
		// This user is an admin because of a group.
		{post + grouped + password, noBody, notYours, refused},
		{
			"PUT /roles/clerk", `{"description": "",
			"everySite": true, "permissions": ["stations.read"]}`,
			notYours, refused,
		},
		{
			newOne, `{"description": "",
			"everySite": true, "permissions": ["audit.read"]}`,
			notYours, refused,
		},
	})
	tested.do(addUser,
		`{"name": "eva", "enabled": true, "roles": ["clerk"]}`, new(any))

	tested.users.role = user.RoleAdmin
	tested.define("auditor", `"audit.read"`)

	tested.users.role = manager
	tested.run([]step{
		{
			"PUT /roles/auditor", emptyRole,
			notYours, refused,
		},
		{"DELETE /roles/auditor", noBody, notYours, refused},
		{"DELETE /roles/clerk", noBody, noBody, gone},
	})
}

func TestAPI_ProtectsTheOwnAccount(t *testing.T) {
	t.Parallel()

	const (
		ana = oneUser + testutil.KeycloakAna
		own = "their own account"
	)

	tested := newAdmin(t)
	tested.users.subject = testutil.KeycloakAna

	tested.run([]step{
		{put + ana, fields, own, refused},
		{remove + ana, noBody, own, refused},
		{post + ana + password, noBody, own, refused},
	})
}

// A change of a user counts at once: their logins ask the provider again.
func TestAPI_ChecksTheLoginsAfterAChange(t *testing.T) {
	t.Parallel()

	const ana = oneUser + testutil.KeycloakAna

	for _, change := range []step{
		{put + ana, fields, noBody, okay},
		{post + ana + password, noBody, noBody, okay},
		{remove + ana, noBody, noBody, gone},
	} {
		tested := newAdmin(t)
		logins, key := postgres.NewLogins(tested.conn), signin.Key{}

		var login signin.Login

		login.CheckedUntil = time.Now().Add(time.Hour)
		login.User.Subject = testutil.KeycloakAna

		err := logins.Add(t.Context(), key, login)
		if err != nil {
			t.Fatal(err)
		}

		tested.send(change.line, change.body)

		got, err := logins.Get(t.Context(), key)
		if err != nil || got.CheckedUntil.After(time.Now()) {
			t.Errorf("%s: %v, %v", change.line, got.CheckedUntil, err)
		}
	}
}

func TestAPI_Roles(t *testing.T) {
	t.Parallel()

	const (
		night = "/roles/night-shift"
		ana   = oneUser + testutil.KeycloakAna
	)

	tested := newAdmin(t)
	role := `{"name": "night-shift", "description": "Night", "builtIn": false,
		"everySite": true, "sites": [],
		"permissions": ["stations.read", "charging.control"]}`

	tested.run([]step{
		{
			put + night, `{"description": "Night",
			"everySite": true, "permissions": ["charging.control"]}`,
			role, okay,
		},
		{
			put + night,
			`{"description": "", "everySite": true, "permissions": ["x"]}`,
			"no permission",
			wrong,
		},
		{put + night, emptyList, "", wrong},
		{
			"PUT /roles/admin", emptyRole,
			"built-in", wrong,
		},
		{"DELETE /roles/viewer", noBody, "built-in", conflict},
		{"DELETE /roles/nothing", noBody, noUser, missing},
	})

	if !slices.Contains(tested.keycloak.Roles["night-shift"], user.RoleAPI) {
		t.Error("the role in Keycloak does not open the API")
	}

	tested.do(put+ana,
		`{"enabled": true, "roles": ["night-shift", "viewer"]}`, new(any))
	tested.run([]step{{remove + night, noBody, noBody, gone}})

	var account person

	tested.do(get+ana, noBody, &account)

	if !slices.Equal(account.Roles, []string{user.RoleViewer}) {
		t.Errorf("Ana has the roles %v", account.Roles)
	}
}

func TestAPI_ListsTheRoles(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	tested.define(clerk, "")

	var list struct{ Roles []named }

	tested.do(roles, noBody, &list)

	want := []named{
		{Name: user.RoleAdmin, BuiltIn: true},
		{Name: user.RoleOperator, BuiltIn: true},
		{Name: user.RoleViewer, BuiltIn: true},
		{Name: clerk, BuiltIn: false},
	}
	if !slices.Equal(list.Roles, want) {
		t.Errorf("the roles are %+v, want %+v", list.Roles, want)
	}
}

// With another provider, the users are there, and the roles still here.
func TestAPI_WithAnotherProvider(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	tested.handler = tested.newHandler(nil, testutil.DialEngine(t))

	const night = "/roles/night"

	tested.run([]step{
		{users, noBody, "another provider", conflict},
		{addUser, luis, "another provider", conflict},
		{
			put + night, emptyRole,
			`{"name": "night", "description": "", "builtIn": false,
				"everySite": true, "sites": [], "permissions": []}`, okay,
		},
		{remove + night, noBody, noBody, gone},
	})
}

func TestAPI_WhenKeycloakFails(t *testing.T) {
	t.Parallel()

	const ana = oneUser + testutil.KeycloakAna

	for failing, change := range map[string]step{
		"GET /users":           {users, noBody, "", away},
		get + ana:              {get + ana, noBody, "", away},
		put + ana:              {put + ana, fields, "", away},
		post + ana + "/role":   {put + ana, fields, "", away},
		remove + ana + "/role": {put + ana, fields, "", away},
		post + ana + "/logout": {post + ana + password, "", "", away},
		remove + ana:           {remove + ana, noBody, "", away},
		"POST /users/id-luis":  {addUser, luis, "", away},
		"POST /roles": {
			"PUT /roles/night", `{"everySite": true}`, "", away,
		},
	} {
		tested := newAdmin(t)
		tested.keycloak.Failing = failing
		tested.run([]step{change})
	}
}
