//go:build !unit && !functional

package api_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	// northRole counts for site 1 only, where CP001 and CS002 are. CS001 is
	// in site 2, and NEW is in none.
	northRole = "north"
	atOne     = "CP001"
	northern  = "/stations/CP001"
	southern  = "/stations/CS001"
	homeless  = "/stations/NEW"
	sitePath  = "/site"
	resetPath = "/commands/Reset"
	intoNorth = `{"siteId": 1}`
	intoSouth = `{"siteId": 2}`
	one       = 1
	end       = "}"
	seeing    = `"stations.read"`
	nowhere   = `{"siteId": null}`
	notHere   = "this needs the permission"
	elsewhere = "choose a site"
	// atNorth is where the role counts.
	atNorth = `"everySite": false, "sites": [1]`
)

// some is what these tests read of any list.
type some struct {
	NextPageToken string
	Stations      []place
	Sessions      []place
	Sites         []numbered
}

type numbered struct{ ID int64 }

// place is a station or a session.
type place struct {
	StationID string
	SiteID    *int64
}

// newNorth returns a client whose user has northRole, with the permissions.
func newNorth(t *testing.T, permissions string) *client {
	t.Helper()

	tested := newAdmin(t)
	tested.do(addSite, siteBody, new(any))
	tested.do(addSite, siteBody, new(any))
	tested.do(put+northern+sitePath, intoNorth, new(any))
	tested.do(put+"/stations/CS002/site", intoNorth, new(any))
	tested.do(put+southern+sitePath, intoSouth, new(any))
	tested.do(put+oneRole+northRole, `{"description": "", `+atNorth+
		`, "permissions": [`+permissions+`]}`, new(any))

	tested.users.role = northRole

	return tested
}

// Each list has only what is at the site.
func TestAPI_ListsTheSitesOfARole(t *testing.T) {
	t.Parallel()

	tested := newNorth(t, `"stations.read", "sites.read", "sessions.read"`)

	for number, stationID := range []string{atOne, "CS001", "NEW"} {
		charge := new(session.Update)
		charge.Protocol, charge.StationID = session.OCPP16, stationID
		charge.TransactionID = string(rune('a' + number))
		addSession(t, tested.conn, charge)
	}

	var first, second, rest some

	tested.do(stations+"?pageSize=1", noBody, &first)
	tested.do(stations+"?pageToken="+first.NextPageToken, noBody, &second)
	tested.do("GET /sessions", noBody, &rest)
	tested.expect("stations", append(first.Stations, second.Stations...),
		atOne, "CS002")
	tested.expect("sessions", rest.Sessions, atOne)

	tested.do(sites, noBody, &rest)

	if !slices.Equal(rest.Sites, []numbered{{ID: one}}) ||
		second.NextPageToken != noBody {
		t.Errorf("sites = %+v, next = %q", rest.Sites, second.NextPageToken)
	}
}

// expect checks the stations of a list, which are all at site 1.
func (c *client) expect(name string, got []place, want ...string) {
	c.t.Helper()

	if len(got) != len(want) {
		c.t.Fatalf("%s = %+v, want %v", name, got, want)
	}

	for index := range got {
		if got[index].StationID != want[index] || got[index].SiteID == nil ||
			*got[index].SiteID != one {
			c.t.Errorf("%s = %+v, want %v", name, got, want)
		}
	}
}

// What is at another site, or at none, does not exist for the user.
func TestAPI_HidesTheOtherSites(t *testing.T) {
	t.Parallel()

	tested := newNorth(t, `"stations.write", "stations.secure",
		"stations.command", "sites.write"`)

	for _, station := range []string{southern, homeless, "/stations/NOPE"} {
		tested.run([]step{
			{get + station, noBody, noStation, missing},
			{remove + station, noBody, noStation, missing},
			{put + station + sitePath, intoNorth, noStation, missing},
			{
				put + station + "/security", `{"securityProfile": 1}`,
				noStation, missing,
			},
			{
				post + station + resetPath, soft, noStation,
				missing,
			},
		})
	}

	tested.run([]step{
		{"GET /sites/2", noBody, noSite, missing},
		{"PUT /sites/2", siteBody, noSite, missing},
		{firstSite, noBody, siteAnswer, okay},
		{editSite, siteBody, siteAnswer, okay},
		// These change what other users have.
		{closeSite, noBody, notHere, refused},
		{addSite, siteBody, notHere, refused},
		{"GET /tokens", noBody, notHere, refused},
	})

	tested.do(put+northern+"/security", `{"securityProfile": 1}`, new(any))
}

// A user cannot move a station out of their sites, or add one elsewhere.
func TestAPI_KeepsAStationInTheSites(t *testing.T) {
	t.Parallel()

	tested := newNorth(t, `"stations.write"`)

	tested.run([]step{
		{put + northern + sitePath, intoSouth, elsewhere, refused},
		{put + northern + sitePath, nowhere, elsewhere, refused},
		{addOne, `{"stationId": "A"}`, elsewhere, refused},
		{addOne, `{"stationId": "A", "siteId": 2}`, elsewhere, refused},
		{addOne, `{"stationId": "A", "siteId": 0}`, "not valid", wrong},
	})

	var added struct{ Station place }

	tested.do(addOne, `{"stationId": "A", "siteId": 1}`, &added)
	tested.expect("the new station", []place{added.Station}, "A")
	tested.run([]step{{remove + northern, noBody, noBody, gone}})
}

// A user may see one site and change another one.
func TestAPI_AddsTheRolesTogether(t *testing.T) {
	t.Parallel()

	tested := newNorth(t, `"stations.command"`)

	tested.users.role = user.RoleAdmin
	tested.define("reader", seeing)

	tested.users.role, tested.users.other = northRole, "reader"
	tested.run([]step{
		{post + southern + resetPath, `{}`, notHere, refused},
		{post + homeless + resetPath, `{}`, notHere, refused},
	})
	tested.do(get+southern, noBody, new(any))
}

// Nobody gives a role for more sites than their own.
func TestAPI_GivesOnlyTheOwnSites(t *testing.T) {
	t.Parallel()

	const role = `{"description": "", "permissions": ["stations.read"], `

	tested := newNorth(t, seeing)

	tested.users.role = user.RoleAdmin
	tested.define(manager, `"users.write", "roles.write"`)

	tested.users.role, tested.users.other = northRole, manager
	tested.run([]step{
		{newOne, role + `"everySite": true}`, notYours, refused},
		{
			newOne, role + `"everySite": false, "sites": [1, 2]}`,
			notYours, refused,
		},
		{newOne, role + atNorth + end, `{"name": "new",
			"description": "", "permissions": ["stations.read"],
			"builtIn": false, ` + atNorth + end, okay},
		{
			"POST /users/" + testutil.KeycloakAna + password, noBody, notYours,
			refused,
		},
	})
	tested.do(addUser, `{"name": "eva", "enabled": true, "roles": ["new"]}`,
		new(any))
}

func TestAPI_RefusesWrongSitesOfARole(t *testing.T) {
	t.Parallel()

	const (
		role = `{"description": "", "permissions": ["stations.read"]`
	)

	tested := newAdmin(t)

	for body, want := range map[string]string{
		role + end:                     "everySite is missing",
		role + `, "everySite": false}`: "a list of sites",
		role + `, "everySite": false, "sites": []}`: "a list of sites",
		role + `, "everySite": false, "sites": [9]}`: "there is no such " +
			"site",
		role + `, "everySite": true, "sites": [1]}`: "no list of sites",
		`{"description": "", "permissions": ["tokens.read"],
			"everySite": false, "sites": [1]}`: "can only have",
	} {
		tested.run([]step{{newOne, body, want, wrong}})
	}
}

// A role loses a site that is gone, and never gets every site instead.
func TestAPI_DeletesASiteOfARole(t *testing.T) {
	t.Parallel()

	tested := newNorth(t, seeing)

	tested.users.role = user.RoleAdmin
	tested.run([]step{{closeSite, noBody, noBody, gone}})

	tested.users.role = northRole
	tested.run([]step{{stations, noBody, notHere, refused}})
}
