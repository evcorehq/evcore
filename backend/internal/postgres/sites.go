package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
	"github.com/evcorehq/evcore/backend/internal/site"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/jackc/pgx/v5/pgconn"
)

// Sites is the table of the sites, and of the stations in them. Build it with
// [NewSites]. It is safe for concurrent use.
type Sites struct {
	queries *gen.Queries
}

// NewSites returns the sites of conn. Run [Migrate] first.
func NewSites(conn *sql.DB) *Sites {
	return &Sites{queries: gen.New(conn)}
}

// Add stores a new site and returns its id.
func (s *Sites) Add(ctx context.Context, added site.Site) (int64, error) {
	siteID, err := s.queries.AddSite(ctx, gen.AddSiteParams{
		Name: added.Name, Address: added.Address,
		PostalCode: added.PostalCode, City: added.City,
		Country: added.Country, Latitude: added.Latitude,
		Longitude: added.Longitude, TimeZone: added.TimeZone,
	})
	if err != nil {
		return user.NoSite, fmt.Errorf("postgres: add site: %w", err)
	}

	return siteID, nil
}

// Set replaces the site with the same id, or returns [site.ErrNotFound].
func (s *Sites) Set(ctx context.Context, changed site.Site) error {
	count, err := s.queries.SetSite(ctx, gen.SetSiteParams{
		Name: changed.Name, Address: changed.Address,
		PostalCode: changed.PostalCode, City: changed.City,
		Country: changed.Country, Latitude: changed.Latitude,
		Longitude: changed.Longitude, TimeZone: changed.TimeZone,
		ID: changed.ID,
	})

	return siteChange("set", count, err)
}

// Get returns the site with the id, or [site.ErrNotFound].
func (s *Sites) Get(ctx context.Context, siteID int64) (site.Site, error) {
	row, err := s.queries.GetSite(ctx, siteID)
	if errors.Is(err, sql.ErrNoRows) {
		return site.Site{}, site.ErrNotFound
	}

	if err != nil {
		return site.Site{}, fmt.Errorf("postgres: get site: %w", err)
	}

	return fromSiteRow(row), nil
}

// List returns at most maximum sites in scope with an id after the given one.
func (s *Sites) List(
	ctx context.Context, scope user.Scope, after int64, maximum int32,
) ([]site.Site, error) {
	wanted, err := toList(scope.Sites)
	if err != nil {
		return nil, err
	}

	rows, err := s.queries.ListSites(ctx, gen.ListSitesParams{
		After: after, Maximum: maximum, EverySite: scope.Every, Sites: wanted,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list sites: %w", err)
	}

	sites := make([]site.Site, len(rows))
	for index, row := range rows {
		sites[index] = fromSiteRow(row)
	}

	return sites, nil
}

// Remove deletes the site with the id, or returns [site.ErrNotFound]. Its
// stations then have no site.
func (s *Sites) Remove(ctx context.Context, siteID int64) error {
	count, err := s.queries.RemoveSite(ctx, siteID)

	return siteChange("remove", count, err)
}

// OfStation returns the id of the site of a station, or [user.NoSite].
func (s *Sites) OfStation(
	ctx context.Context, stationID string,
) (int64, error) {
	siteID, err := s.queries.GetStationSite(ctx, stationID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return user.NoSite, fmt.Errorf("postgres: get site of station: %w", err)
	}

	return siteID, nil
}

// StationsIn returns at most maximum stations of the sites, ordered by their
// ids, after the given one. The ids are in lower case.
func (s *Sites) StationsIn(
	ctx context.Context, sites []int64, after string, maximum int32,
) ([]string, error) {
	wanted, err := toList(sites)
	if err != nil {
		return nil, err
	}

	stations, err := s.queries.ListStations(ctx, gen.ListStationsParams{
		After: after, Sites: wanted, Maximum: maximum,
	})
	if err != nil {
		return nil, fmt.Errorf("postgres: list stations of sites: %w", err)
	}

	return stations, nil
}

// Move puts a station in a site, or in none for [user.NoSite]. It returns
// [site.ErrNotFound] when there is no such site.
func (s *Sites) Move(
	ctx context.Context, stationID string, siteID int64,
) error {
	var err error
	if siteID == user.NoSite {
		err = s.queries.RemoveStationSite(ctx, stationID)
	} else {
		err = s.queries.SetStationSite(ctx, gen.SetStationSiteParams{
			StationID: stationID, SiteID: siteID,
		})
	}

	if isMissing(err) {
		return site.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("postgres: move station: %w", err)
	}

	return nil
}

// isMissing reports whether err is about a row that another one names and that
// is not there.
func isMissing(err error) bool {
	const foreignKeyViolation = "23503"

	refused, ok := errors.AsType[*pgconn.PgError](err)

	return ok && refused.Code == foreignKeyViolation
}

// siteChange returns the error of a statement that changes one site.
func siteChange(change string, count int64, err error) error {
	if err != nil {
		return fmt.Errorf("postgres: %s site: %w", change, err)
	}

	if count == noRows {
		return site.ErrNotFound
	}

	return nil
}

func fromSiteRow(row gen.CsmsSite) site.Site {
	return site.Site{
		Name: row.Name, Address: row.Address, PostalCode: row.PostalCode,
		City: row.City, Country: row.Country, TimeZone: row.TimeZone,
		ID: row.ID, Latitude: row.Latitude, Longitude: row.Longitude,
	}
}
