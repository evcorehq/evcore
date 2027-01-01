//go:build !unit && !functional

package api_test

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	users   = "GET /users"
	addUser = "POST /users"

	listPrograms = "GET /programs"
	addProgram   = "POST /programs"
	oneProgram   = "/programs/"

	newOne  = "PUT /roles/new"
	roles   = "GET /roles"
	oneUser = "/users/"
	reset   = "/password"
	oneRole = "/roles/"
	refused = http.StatusForbidden
	manager = "manager"
	clerk   = "clerk"
	fields  = `{"enabled": true, "email": "ana@example.org",
		"firstName": "Ana", "lastName": "Ruiz", "roles": ["operator"]}`
	luis = `{"name": "luis", "enabled": true, "roles": ["viewer"]}`
	// notYours is a part of the message about a right that is missing.
	notYours = "a permission that you do not have"
	noUser   = "not found"
	// emptyRole is a role without a permission.
	emptyRole = `{"description": "", "everySite": true, "permissions": []}`
	emptyList = "[]"

	anaName     = "ana"
	benName     = "ben"
	oldPassword = "the-old-password"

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

// add adds a user with the roles, and returns the path after the method.
func (c *client) add(name string, roles ...string) string {
	c.t.Helper()

	var profile user.Profile

	profile.Name, profile.Roles, profile.Enabled = name, roles, true

	added, err := c.accounts.Create(c.t.Context(), profile, oldPassword)
	if err != nil {
		c.t.Fatal(err)
	}

	return oneUser + added.ID
}

// mayEnter reports whether the password opens the account of Ana.
func (c *client) mayEnter(text string) bool {
	c.t.Helper()

	attempt, err := c.accounts.StartAttempt(c.t.Context(), anaName)
	if err != nil {
		c.t.Fatal(err)
	}

	return attempt.MustChange && password.Matches(attempt.Hash, text)
}

// person is what the tests read of a user.
type person struct {
	ID    string
	Name  string
	Roles []string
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

	tested := newAdmin(t)

	var first, second secret

	tested.do(
		addUser, `{"name": "Ana", "enabled": true, "roles": ["viewer"]}`,
		&first,
	)

	if !tested.mayEnter(first.Password) {
		t.Errorf("the first password %q is wrong", first.Password)
	}

	ana := oneUser + first.User.ID

	var changed person

	tested.do(put+ana, fields, &changed)

	want := person{
		ID: first.User.ID, Name: anaName, Roles: []string{user.RoleOperator},
	}
	if !reflect.DeepEqual(changed, want) {
		t.Errorf("after the change: %+v, want %+v", changed, want)
	}

	tested.do(post+ana+reset, noBody, &second)

	if !tested.mayEnter(second.Password) || tested.mayEnter(first.Password) {
		t.Errorf("the new password %q is wrong", second.Password)
	}

	tested.run([]step{
		{
			addUser, `{"name": "ANA", "enabled": true, "roles": []}`,
			"there is a user with this name", conflict,
		},
		{remove + ana, noBody, noBody, gone},
		{get + ana, noBody, noUser, missing},
	})
}

func TestAPI_ListsTheUsers(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)

	for _, name := range []string{benName, anaName, "cai"} {
		tested.add(name, user.RoleViewer, "a-role-that-is-gone")
	}

	for query, want := range map[string]people{
		"?pageSize=2": {
			NextPageToken: benName, Users: viewers(anaName, benName),
		},
		"?pageSize=2&pageToken=ben": {
			NextPageToken: "", Users: viewers("cai"),
		},
		"?search=AN": {NextPageToken: "", Users: viewers(anaName)},
	} {
		var page people

		tested.do(users+query, noBody, &page)

		for index := range page.Users {
			page.Users[index].ID = ""
		}

		if !reflect.DeepEqual(page, want) {
			t.Errorf("%s: %+v, want %+v", query, page, want)
		}
	}
}

// viewers returns users without their IDs.
func viewers(names ...string) []person {
	all := make([]person, len(names))
	for index, name := range names {
		all[index] = person{
			ID: "", Name: name, Roles: []string{user.RoleViewer},
		}
	}

	return all
}

func TestAPI_RefusesWrongUsers(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	ana := put + tested.add(anaName)

	tested.run([]step{
		{addUser, `{"name": "x", "roles": []}`, "enabled is missing", wrong},
		{
			addUser, `{"name": "x", "enabled": true, "roles": ["clerk"]}`,
			"there are no roles", wrong,
		},
		{
			addUser, `{"name": "", "enabled": true, "roles": []}`,
			"a name has", wrong,
		},
		{addUser, emptyList, "", wrong},
		{ana, emptyList, "", wrong},
		{ana, `{"roles": []}`, "enabled is missing", wrong},
		{
			ana, `{"enabled": true, "roles": [], "email": "ana"}`,
			"email address", wrong,
		},
		{users + "?pageSize=x", noBody, "", wrong},
		{users + "?pageToken=%00", noBody, "", wrong},
		{users + "?search=%00", noBody, "", wrong},
		{"DELETE /users/id-nobody", noBody, noUser, missing},
		{"POST /users/id-nobody/password", noBody, noUser, missing},
	})
}

// Nobody can get more rights, or give more than their own.
func TestAPI_StopsAnEscalation(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	ana := tested.add(anaName, user.RoleViewer)
	tested.define(manager, `"users.write", "roles.write"`)
	tested.define(clerk, `"users.read"`)

	tested.users.role = manager
	tested.run([]step{
		{put + ana, fields, notYours, refused},
		{addUser, luis, notYours, refused},
		// Ana sees the stations, which a manager does not.
		{post + ana + reset, noBody, notYours, refused},
		{remove + ana, noBody, notYours, refused},
		{
			addProgram, `{"name": "x", "roles": ["viewer"]}`, notYours,
			refused,
		},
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

	const own = "their own account"

	tested := newAdmin(t)
	ana := tested.add(anaName)
	tested.users.subject = strings.TrimPrefix(ana, oneUser)

	tested.run([]step{
		{put + ana, fields, own, refused},
		{remove + ana, noBody, own, refused},
		{post + ana + reset, noBody, own, refused},
	})
}

func TestAPI_Programs(t *testing.T) {
	t.Parallel()

	var (
		first struct {
			Token   string
			Program person
		}
		page struct{ Programs []person }
	)

	tested := newAdmin(t)
	programs := postgres.NewPrograms(tested.conn)

	tested.do(
		addProgram, `{"name": "Billing", "roles": ["viewer"],
			"expiresAt": "2999-01-01T00:00:00Z"}`, &first,
	)
	tested.do(listPrograms, noBody, &page)

	want := person{
		ID: first.Program.ID, Name: "billing",
		Roles: []string{user.RoleViewer},
	}
	if !reflect.DeepEqual(page.Programs, []person{want}) {
		t.Errorf("programs = %+v, want %+v", page.Programs, want)
	}

	got, err := programs.User(t.Context(), sha256.Sum256([]byte(first.Token)))
	if err != nil || got.Subject != want.ID {
		t.Errorf("the token is the one of %+v, %v", got, err)
	}

	billing := oneProgram + want.ID

	tested.run([]step{
		{addProgram, emptyList, "", wrong},
		{
			addProgram, `{"name": "billing", "roles": []}`,
			"there is a program with this name", conflict,
		},
		{addProgram, `{"name": "x", "roles": ["y"]}`, "no roles", wrong},
		{
			addProgram, `{"name": "x", "roles": [],
				"expiresAt": "2020-01-01T00:00:00Z"}`, "in the past", wrong,
		},
		{listPrograms + "?pageSize=x", noBody, "", wrong},
		{listPrograms + "?pageToken=%00", noBody, "", wrong},
	})

	// A manager without the rights of the program cannot delete it.
	tested.define(manager, `"users.write"`)
	tested.users.role = manager
	tested.run([]step{{remove + billing, noBody, notYours, refused}})

	tested.users.role = user.RoleAdmin
	tested.run([]step{
		{remove + billing, noBody, noBody, gone},
		{remove + billing, noBody, noUser, missing},
	})
}

func TestAPI_Roles(t *testing.T) {
	t.Parallel()

	const night = "/roles/night-shift"

	tested := newAdmin(t)
	ana := tested.add(anaName)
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
		// The programs of EVCore work with each provider.
		{
			listPrograms, noBody, `{"programs": [], "nextPageToken": ""}`,
			okay,
		},
		{
			put + night, emptyRole,
			`{"name": "night", "description": "", "builtIn": false,
				"everySite": true, "sites": [], "permissions": []}`, okay,
		},
		{remove + night, noBody, noBody, gone},
	})
}
