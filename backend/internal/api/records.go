package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/evcorehq/evcore/backend/internal/audit"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// The filters of the sessions.
const (
	stationFilter = "stationId"
	openFilter    = "open"
)

type sessionJSON struct {
	StartedAt   *time.Time `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt"`
	EVSEID      *int32     `json:"evseId"`
	ConnectorID *int32     `json:"connectorId"`
	Token       *string    `json:"token"`
	StopReason  *string    `json:"stopReason"`
	EnergyWh    *int64     `json:"energyWh"`
	// SiteID is where the station is now.
	SiteID        *int64           `json:"siteId"`
	Protocol      session.Protocol `json:"protocol"`
	StationID     string           `json:"stationId"`
	TransactionID string           `json:"transactionId"`
	ID            int64            `json:"id"`
}

type sessionsJSON struct {
	NextPageToken string        `json:"nextPageToken"`
	Sessions      []sessionJSON `json:"sessions"`
}

type entryJSON struct {
	At time.Time `json:"at"`
	// Status is null while the change runs.
	Status    *int       `json:"status"`
	User      callerJSON `json:"user"`
	Operation string     `json:"operation"`
	Target    string     `json:"target"`
	ID        int64      `json:"id"`
}

type callerJSON struct {
	Subject string `json:"subject"`
	Name    string `json:"name"`
}

type auditJSON struct {
	NextPageToken string      `json:"nextPageToken"`
	Entries       []entryJSON `json:"entries"`
}

func (h *handler) listSessions(request *http.Request) (answer, error) {
	filter, err := readFilter(request)
	if err != nil {
		return answer{}, err
	}

	filter.Scope = callerOf(request.Context()).Reach(user.ReadSessions)
	size := filter.Maximum
	filter.Maximum += more

	sessions, err := h.sessions.List(request.Context(), filter)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	sessions, next := cut(
		sessions, size,
		func(last session.Session) string { return numberText(last.ID) },
	)

	return found(sessionsJSON{
		NextPageToken: next, Sessions: convert(sessions, newSession),
	}), nil
}

func readFilter(request *http.Request) (session.Filter, error) {
	var (
		query  = request.URL.Query()
		filter session.Filter
		err    error
	)

	filter.Maximum, err = sizeOf(query)
	if err != nil {
		return filter, err
	}

	filter.Before, err = idAfter(query)
	if err != nil {
		return filter, err
	}

	filter.StationID, err = textOf(query, stationFilter)
	if err != nil {
		return filter, err
	}

	filter.OnlyOpen = query.Get(openFilter) == strconv.FormatBool(true)

	return filter, nil
}

func (h *handler) listAudit(request *http.Request) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	before, err := idAfter(query)
	if err != nil {
		return answer{}, err
	}

	entries, err := h.audit.List(request.Context(), before, size+more)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	entries, next := cut(
		entries, size,
		func(last audit.Entry) string { return numberText(last.ID) },
	)

	return found(auditJSON{
		NextPageToken: next, Entries: convert(entries, newEntry),
	}), nil
}

func newSession(from session.Session) sessionJSON {
	body := sessionJSON{
		StartedAt: knownTime(from.StartedAt), EndedAt: knownTime(from.EndedAt),
		EVSEID: known(from.EVSEID), ConnectorID: known(from.ConnectorID),
		Token: known(from.Token), StopReason: known(from.StopReason),
		EnergyWh: nil, Protocol: from.Protocol, StationID: from.StationID,
		TransactionID: from.TransactionID, ID: from.ID,
		SiteID: known(from.SiteID),
	}

	energy, ok := from.Energy()
	if ok {
		body.EnergyWh = &energy
	}

	return body
}

func newEntry(from audit.Entry) entryJSON {
	return entryJSON{
		At: from.At.UTC(), Status: known(from.Status),
		User: callerJSON{
			Subject: from.User.Subject, Name: from.User.Name,
		},
		Operation: from.Operation, Target: from.Target, ID: from.ID,
	}
}
