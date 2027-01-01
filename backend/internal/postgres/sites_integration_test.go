//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/audit"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/site"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
)

const (
	stationID = "CP001"
	fromFirst = 0
	pageSize  = 10
)

func newSite(name string) site.Site {
	const latitude, longitude = 40.4, -3.7

	return site.Site{
		Name:       name,
		Address:    "Calle Mayor 1",
		PostalCode: "28013",
		City:       "Madrid",
		Country:    "ESP",
		TimeZone:   "Europe/Madrid",
		ID:         user.NoSite,
		Latitude:   latitude,
		Longitude:  longitude,
	}
}

// addSites stores sites, and returns them.
func addSites(t *testing.T, sites *postgres.Sites) []site.Site {
	t.Helper()

	stored := []site.Site{newSite("Depot"), newSite("Mall")}

	for index := range stored {
		siteID, err := sites.Add(t.Context(), stored[index])
		if err != nil {
			t.Fatal(err)
		}

		stored[index].ID = siteID
	}

	return stored
}

func TestSites_Set(t *testing.T) {
	t.Parallel()

	const first = 0

	sites := postgres.NewSites(testdb.Pool(t))
	stored := addSites(t, sites)
	changed := &stored[first]
	changed.Name += " 2"

	err := sites.Set(t.Context(), *changed)
	if err != nil {
		t.Fatal(err)
	}

	one, err := sites.Get(t.Context(), changed.ID)
	if err != nil || one != *changed {
		t.Errorf("Get = %+v, %v; want %+v", one, err, *changed)
	}

	got, err := sites.List(
		t.Context(), user.Everywhere(), fromFirst, pageSize,
	)
	if err != nil || !slices.Equal(got, stored) {
		t.Errorf("List = %+v, %v; want %+v", got, err, stored)
	}
}

func TestSites_Remove(t *testing.T) {
	t.Parallel()

	const first = 0

	sites := postgres.NewSites(testdb.Pool(t))
	stored := addSites(t, sites)[first]

	err := sites.Remove(t.Context(), stored.ID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = sites.Get(t.Context(), stored.ID)

	for name, err := range map[string]error{
		"Get":    err,
		"Remove": sites.Remove(t.Context(), stored.ID),
		"Set":    sites.Set(t.Context(), stored),
		"Move":   sites.Move(t.Context(), stationID, stored.ID),
	} {
		if !errors.Is(err, site.ErrNotFound) {
			t.Errorf("%s: error = %v, want ErrNotFound", name, err)
		}
	}
}

func TestSites_Move(t *testing.T) {
	t.Parallel()

	sites := postgres.NewSites(testdb.Pool(t))
	// The station leaves its site twice.
	var nowhere site.Site

	places := append(addSites(t, sites), nowhere, nowhere)

	for _, place := range places {
		siteID := place.ID

		err := sites.Move(t.Context(), stationID, siteID)
		if err != nil {
			t.Fatal(err)
		}

		got, err := sites.OfStation(
			t.Context(), strings.ToLower(stationID),
		)
		if err != nil || got != siteID {
			t.Errorf("OfStation = %d, %v; want %d", got, err, siteID)
		}
	}
}

func newChange() audit.Change {
	return audit.Change{
		Operation: "createStation", Target: "/stations",
		User: user.User{
			Subject: "7f3a", Name: accountName, Roles: nil, Granted: nil,
		},
	}
}

// listAudit returns the entries before an id, without their times.
func listAudit(t *testing.T, log *postgres.Audit, before int64) []audit.Entry {
	t.Helper()

	entries, err := log.List(t.Context(), before, pageSize)
	if err != nil {
		t.Fatal(err)
	}

	for index := range entries {
		if entries[index].At.IsZero() {
			t.Errorf("entry %d has no time", index)
		}

		entries[index].At = time.Time{}
	}

	return entries
}

func TestAudit(t *testing.T) {
	t.Parallel()

	const (
		running = 0
		done    = 201
	)

	log := postgres.NewAudit(testdb.Pool(t))
	started, finished := newChange(), newChange()
	finished.Target += "/CP001"

	first, err := log.Begin(t.Context(), started)
	if err != nil {
		t.Fatal(err)
	}

	second, err := log.Begin(t.Context(), started)
	if err != nil {
		t.Fatal(err)
	}

	err = log.Finish(t.Context(), first, finished.Target, done)
	if err != nil {
		t.Fatal(err)
	}

	newest := audit.Entry{
		Change: started, At: time.Time{}, ID: second, Status: running,
	}
	oldest := audit.Entry{
		Change: finished, At: time.Time{}, ID: first, Status: done,
	}

	got := listAudit(t, log, fromFirst)
	if !reflect.DeepEqual(got, []audit.Entry{newest, oldest}) {
		t.Errorf("List = %+v, want %+v and %+v", got, newest, oldest)
	}

	got = listAudit(t, log, second)
	if !reflect.DeepEqual(got, []audit.Entry{oldest}) {
		t.Errorf("before the second: %+v, want %+v", got, oldest)
	}
}
