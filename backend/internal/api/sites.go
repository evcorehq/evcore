package api

import (
	"fmt"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/site"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// more is how many items a list reads beyond the page, to know whether there
// is a next one.
const more = 1

type siteJSON struct {
	siteFieldsJSON

	ID int64 `json:"id"`
}

type siteFieldsJSON struct {
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
	Name       string   `json:"name"`
	Address    string   `json:"address"`
	PostalCode string   `json:"postalCode"`
	City       string   `json:"city"`
	Country    string   `json:"country"`
	TimeZone   string   `json:"timeZone"`
}

type sitesJSON struct {
	NextPageToken string     `json:"nextPageToken"`
	Sites         []siteJSON `json:"sites"`
}

func (h *handler) listSites(request *http.Request) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	after, err := idAfter(query)
	if err != nil {
		return answer{}, err
	}

	ctx := request.Context()

	sites, err := h.sites.List(
		ctx, callerOf(ctx).Reach(user.ReadSites), after, size+more,
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	sites, next := cut(
		sites, size, func(last site.Site) string { return numberText(last.ID) },
	)

	return found(sitesJSON{
		NextPageToken: next, Sites: convert(sites, newSite),
	}), nil
}

func (h *handler) createSite(request *http.Request) (answer, error) {
	added, err := readSite(request)
	if err != nil {
		return answer{}, err
	}

	added.ID, err = h.sites.Add(request.Context(), added)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return created(newSite(added), "/sites/"+numberText(added.ID)), nil
}

func (h *handler) getSite(request *http.Request) (answer, error) {
	siteID, err := parseID(idParameter, request.PathValue(idParameter))
	if err != nil {
		return answer{}, err
	}

	got, err := h.sites.Get(request.Context(), siteID)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(newSite(got)), nil
}

func (h *handler) replaceSite(request *http.Request) (answer, error) {
	siteID, err := parseID(idParameter, request.PathValue(idParameter))
	if err != nil {
		return answer{}, err
	}

	changed, err := readSite(request)
	if err != nil {
		return answer{}, err
	}

	changed.ID = siteID

	err = h.sites.Set(request.Context(), changed)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(newSite(changed)), nil
}

func (h *handler) deleteSite(request *http.Request) (answer, error) {
	siteID, err := parseID(idParameter, request.PathValue(idParameter))
	if err != nil {
		return answer{}, err
	}

	err = h.sites.Remove(request.Context(), siteID)

	return done(), err
}

// readSite returns the site in the body, without an id.
func readSite(request *http.Request) (site.Site, error) {
	var body siteFieldsJSON

	err := decode(request, &body)
	if err != nil {
		return site.Site{}, err
	}

	// 0, 0 is a place, so a missing coordinate must not become 0.
	if body.Latitude == nil || body.Longitude == nil {
		return site.Site{}, fmt.Errorf(
			"%w: latitude and longitude are required", errBadRequest,
		)
	}

	read := site.Site{
		Name: body.Name, Address: body.Address, PostalCode: body.PostalCode,
		City: body.City, Country: body.Country, TimeZone: body.TimeZone,
		ID: noNumber, Latitude: *body.Latitude, Longitude: *body.Longitude,
	}

	return read, read.Validate() //nolint:wrapcheck // it says enough
}

func newSite(from site.Site) siteJSON {
	return siteJSON{ID: from.ID, siteFieldsJSON: siteFieldsJSON{
		Latitude: &from.Latitude, Longitude: &from.Longitude,
		Name: from.Name, Address: from.Address, PostalCode: from.PostalCode,
		City: from.City, Country: from.Country, TimeZone: from.TimeZone,
	}}
}
