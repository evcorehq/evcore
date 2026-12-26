package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/station"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// idParameter is the id in a path.
const idParameter = "id"

type stationJSON struct {
	CertificateSubject *subjectJSON `json:"certificateSubject"`
	// CertificateExpiresAt is null without a certificate of this CSMS.
	CertificateExpiresAt *time.Time `json:"certificateExpiresAt"`

	SiteID          *int64          `json:"siteId"`
	Protocol        *string         `json:"protocol"`
	Boot            *bootJSON       `json:"boot"`
	StationID       string          `json:"stationId"`
	Connectors      []connectorJSON `json:"connectors"`
	SecurityProfile int32           `json:"securityProfile"`
	Connected       bool            `json:"connected"`
}

type bootJSON struct {
	SerialNumber *string `json:"serialNumber"`
	Firmware     *string `json:"firmware"`
	Vendor       string  `json:"vendor"`
	Model        string  `json:"model"`
}

type connectorJSON struct {
	ReportedAt  time.Time `json:"reportedAt"`
	EVSEID      *int32    `json:"evseId"`
	Status      string    `json:"status"`
	ConnectorID int32     `json:"connectorId"`
}

type stationsJSON struct {
	NextPageToken string        `json:"nextPageToken"`
	Stations      []stationJSON `json:"stations"`
}

type newStationJSON struct {
	CertificateSubject *subjectJSON `json:"certificateSubject"`
	AuthorizationKey   *string      `json:"authorizationKey"`
	StationID          string       `json:"stationId"`
	SecurityProfile    int32        `json:"securityProfile"`
}

type subjectJSON struct {
	SerialNumber string `json:"serialNumber"`
	Organization string `json:"organization"`
}

// toStation returns the subject, or nil for none.
func (s *subjectJSON) toStation() *station.Subject {
	if s == nil {
		return nil
	}

	return &station.Subject{
		SerialNumber: s.SerialNumber, Organization: s.Organization,
	}
}

type securityJSON struct {
	CertificateSubject *subjectJSON `json:"certificateSubject"`
	SecurityProfile    int32        `json:"securityProfile"`
	NewPassword        bool         `json:"newPassword"`
}

type createdStationJSON struct {
	AuthorizationKey *string     `json:"authorizationKey"`
	Station          stationJSON `json:"station"`
}

type stationSiteJSON struct {
	SiteID *int64 `json:"siteId"`
}

func (h *handler) listStations(request *http.Request) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	page, err := h.stations.List(
		request.Context(), query.Get(pageToken), size,
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	body := stationsJSON{
		NextPageToken: page.Next,
		Stations:      make([]stationJSON, len(page.Stations)),
	}

	for index, listed := range page.Stations {
		body.Stations[index], err = h.toStation(request.Context(), listed)
		if err != nil {
			return answer{}, err
		}
	}

	return found(body), nil
}

func (h *handler) getStation(request *http.Request) (answer, error) {
	got, err := h.stations.Get(
		request.Context(), request.PathValue(idParameter),
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	body, err := h.toStation(request.Context(), got)
	if err != nil {
		return answer{}, err
	}

	return found(body), nil
}

func (h *handler) createStation(request *http.Request) (answer, error) {
	var body newStationJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	wanted := new(admin.CreateStationRequest)
	wanted.StationId = body.StationID
	wanted.SecurityProfile = body.SecurityProfile
	wanted.AuthorizationKey = body.AuthorizationKey

	wanted.CertificateSubject = body.CertificateSubject.toStation().ToEngine()

	added, key, err := h.stations.Create(request.Context(), wanted)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	// The engine tells the key only once, so nothing may fail from here on.
	return created(createdStationJSON{
		AuthorizationKey: known(key),
		Station: newStation(added, owned{
			siteID: postgres.NoSite, expiresAt: time.Time{},
		}),
	}, "/stations/"+url.PathEscape(added.ID)), nil
}

// deleteStation also forgets what the CSMS keeps of a station that the engine
// does not have, so a second try completes one that failed halfway.
func (h *handler) deleteStation(request *http.Request) (answer, error) {
	ctx, stationID := request.Context(), request.PathValue(idParameter)

	refused := h.stations.Delete(ctx, stationID)
	if refused != nil && status.Code(refused) != codes.NotFound {
		return answer{}, refused //nolint:wrapcheck // it says enough
	}

	err := errors.Join(
		h.sites.Move(ctx, stationID, postgres.NoSite),
		h.certificates.Forget(ctx, stationID),
	)
	if err != nil {
		return answer{}, err
	}

	return done(), refused
}

func (h *handler) setStationSite(request *http.Request) (answer, error) {
	var body stationSiteJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	siteID := int64(postgres.NoSite)

	if body.SiteID != nil {
		siteID = *body.SiteID
		if siteID < firstID {
			return answer{}, fmt.Errorf(
				"%w: siteId is not valid", errBadRequest,
			)
		}
	}

	ctx := request.Context()

	moved, err := h.stations.Get(ctx, request.PathValue(idParameter))
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	err = h.sites.Move(ctx, moved.ID, siteID)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	after, err := h.toStation(ctx, moved)
	if err != nil {
		return answer{}, err
	}

	return found(after), nil
}

func (h *handler) secureStation(request *http.Request) (answer, error) {
	var body securityJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	stationID := request.PathValue(idParameter)

	// This comes first, because nothing may fail after the new password.
	mine, err := h.ownedOf(request.Context(), stationID)
	if err != nil {
		return answer{}, err
	}

	changed, key, err := h.stations.Secure(
		request.Context(), stationID, station.Security{
			Subject:     body.CertificateSubject.toStation(),
			Profile:     body.SecurityProfile,
			NewPassword: body.NewPassword,
		},
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(createdStationJSON{
		AuthorizationKey: known(key), Station: newStation(changed, mine),
	}), nil
}

// owned is what the CSMS itself keeps about a station.
type owned struct {
	// expiresAt is when its certificate ends.
	expiresAt time.Time
	siteID    int64
}

func (h *handler) ownedOf(
	ctx context.Context, stationID string,
) (owned, error) {
	siteID, err := h.sites.OfStation(ctx, stationID)
	if err != nil {
		return owned{}, err //nolint:wrapcheck // it says enough
	}

	expiresAt, err := h.certificates.ExpiryOf(ctx, stationID)
	if err != nil {
		return owned{}, err //nolint:wrapcheck // it says enough
	}

	return owned{expiresAt: expiresAt, siteID: siteID}, nil
}

// toStation returns the station with what the CSMS keeps about it.
func (h *handler) toStation(
	ctx context.Context, from station.Station,
) (stationJSON, error) {
	mine, err := h.ownedOf(ctx, from.ID)
	if err != nil {
		return stationJSON{}, err
	}

	return newStation(from, mine), nil
}

func newStation(from station.Station, mine owned) stationJSON {
	body := stationJSON{
		CertificateSubject:   nil,
		CertificateExpiresAt: knownTime(mine.expiresAt),

		SiteID: known(mine.siteID), Protocol: known(from.Protocol), Boot: nil,
		StationID: from.ID, SecurityProfile: from.SecurityProfile,
		Connected: from.Connected,
		Connectors: convert(
			from.Connectors, func(reported station.Connector) connectorJSON {
				return connectorJSON{
					ReportedAt: reported.ReportedAt.UTC(),
					EVSEID:     known(reported.EVSEID), Status: reported.Status,
					ConnectorID: reported.ConnectorID,
				}
			},
		),
	}

	if from.Subject != nil {
		body.CertificateSubject = &subjectJSON{
			SerialNumber: from.Subject.SerialNumber,
			Organization: from.Subject.Organization,
		}
	}

	if from.Boot != nil {
		body.Boot = &bootJSON{
			SerialNumber: known(from.Boot.SerialNumber),
			Firmware:     known(from.Boot.Firmware),
			Vendor:       from.Boot.Vendor, Model: from.Boot.Model,
		}
	}

	return body
}
