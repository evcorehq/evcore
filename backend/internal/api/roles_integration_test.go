//go:build !unit && !functional

package api_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	newOne  = "PUT /roles/new"
	roles   = "GET /roles"
	oneRole = "/roles/"
	refused = http.StatusForbidden
	manager = "manager"
	clerk   = "clerk"
	// notYours is a part of the message about a right that is missing.
	notYours = "a permission that you do not have"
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

// named is what the tests read of a role.
type named struct {
	Name    string
	BuiltIn bool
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

// Nobody can get more rights, or give more than their own.
func TestAPI_StopsAnEscalation(t *testing.T) {
	t.Parallel()

	tested := newAdmin(t)
	tested.define(manager, `"roles.write"`)
	tested.define(clerk, `"users.read"`)
	tested.define("auditor", `"audit.read"`)

	tested.users.role = manager
	tested.run([]step{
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
		{"PUT /roles/auditor", emptyRole, notYours, refused},
		{"DELETE /roles/auditor", noBody, notYours, refused},
		{"DELETE /roles/clerk", noBody, noBody, gone},
	})
}

func TestAPI_Roles(t *testing.T) {
	t.Parallel()

	const night = "/roles/night-shift"

	newAdmin(t).run([]step{
		{
			put + night, `{"description": "Night",
			"everySite": true, "permissions": ["charging.control"]}`,
			`{"name": "night-shift", "description": "Night",
			"builtIn": false, "everySite": true, "sites": [],
			"permissions": ["stations.read", "charging.control"]}`, okay,
		},
		{
			put + night,
			`{"description": "", "everySite": true, "permissions": ["x"]}`,
			"no permission",
			wrong,
		},
		{put + night, emptyList, "", wrong},
		{"PUT /roles/admin", emptyRole, "built-in", wrong},
		{"DELETE /roles/viewer", noBody, "built-in", conflict},
		{"DELETE /roles/nothing", noBody, "not found", missing},
		{remove + night, noBody, noBody, gone},
	})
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
