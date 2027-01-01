//go:build !unit && !functional

package api_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/access"
	"github.com/evcorehq/evcore/backend/internal/api"
	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/session"
	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/evcorehq/testkit/testdb"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"google.golang.org/grpc"
)

const (
	siteBody = `{"name": "Depot", "address": "Calle Mayor 1",
		"city": "Madrid", "country": "ESP", "latitude": 40.4,
		"longitude": -3.7, "timeZone": "Europe/Madrid"}`
	siteAnswer = `{"id": 1, "name": "Depot", "address": "Calle Mayor 1",
		"postalCode": "", "city": "Madrid", "country": "ESP",
		"latitude": 40.4, "longitude": -3.7, "timeZone": "Europe/Madrid"}`
	noBody = ""
	noRole = ""
	none   = 0
)

// The calls that the tests make most.
const (
	stations  = "GET /stations"
	addOne    = "POST /stations"
	moveOne   = "PUT /stations/CS001/site"
	resetOne  = "POST /stations/CP001/commands/Reset"
	addSite   = "POST /sites"
	sites     = "GET /sites"
	closeSite = "DELETE /sites/1"
	editSite  = "PUT /sites/1"
	firstSite = "GET /sites/1"
	soft      = `{"type": "Soft"}`
)

// The messages for something that is not there.
const (
	noSite    = "site not found"
	noStation = "no such station"
)

// The statuses, in the words of the tests.
const (
	okay     = http.StatusOK
	made     = http.StatusCreated
	gone     = http.StatusNoContent
	missing  = http.StatusNotFound
	wrong    = http.StatusBadRequest
	conflict = http.StatusConflict
	away     = http.StatusServiceUnavailable
)

// The subject of the caller in most tests.
const callerID = "7f3a"

// caller signs every request in as one user. Without a role, nobody is signed
// in.
type caller struct {
	subject string
	role    string
	// other is a second role, if any.
	other string
}

func (c *caller) User(*http.Request) (user.User, error) {
	if c.role == noRole {
		return user.User{}, signin.ErrSignedOut
	}

	return user.User{
		Subject: c.subject, Name: "ana", Roles: []string{c.role, c.other},
		Granted: nil,
	}, nil
}

func (*caller) Register(*http.ServeMux) {}

// client calls the API, and checks each answer against the contract.
type client struct {
	t        *testing.T
	contract routers.Router
	conn     *sql.DB
	users    *caller
	handler  http.Handler
}

func newClient(t *testing.T) *client {
	t.Helper()

	text, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	document, err := openapi3.NewLoader().LoadFromData(text)
	if err != nil {
		t.Fatal(err)
	}

	contract, err := gorillamux.NewRouter(document)
	if err != nil {
		t.Fatal(err)
	}

	tested := &client{
		t:        t,
		contract: contract,
		conn:     testdb.Pool(t),
		users: &caller{
			subject: callerID,
			role:    user.RoleOperator,
			other:   noRole,
		},
		handler: nil,
	}
	tested.handler = tested.newHandler(testutil.DialEngine(t))

	return tested
}

func (c *client) newHandler(engine grpc.ClientConnInterface) http.Handler {
	c.t.Helper()

	return api.NewHandler(
		access.New(c.users, postgres.NewRoles(c.conn)), c.conn, engine,
		slog.New(slog.NewTextHandler(c.t.Output(), nil)),
	)
}

// send makes the call that line names, such as sites.
func (c *client) send(line, body string) *httptest.ResponseRecorder {
	c.t.Helper()

	method, path, _ := strings.Cut(line, " ")
	request := httptest.NewRequestWithContext(
		c.t.Context(), method, api.Prefix+path, strings.NewReader(body),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	c.check(line, request, recorder)

	return recorder
}

// check compares an answer with the contract.
func (c *client) check(
	line string, request *http.Request, recorder *httptest.ResponseRecorder,
) {
	c.t.Helper()

	route, parameters, err := c.contract.FindRoute(request)
	if err != nil {
		c.t.Fatalf("%s is not in the contract: %v", line, err)
	}

	asked := new(openapi3filter.RequestValidationInput)
	asked.Request, asked.Route = request, route
	asked.PathParams = parameters

	answered := new(openapi3filter.ResponseValidationInput)
	answered.RequestValidationInput = asked
	answered.Status = recorder.Code
	answered.Header = recorder.Header()
	answered.Body = io.NopCloser(bytes.NewReader(recorder.Body.Bytes()))
	answered.Options = new(openapi3filter.Options)
	answered.Options.IncludeResponseStatus = true

	err = openapi3filter.ValidateResponse(c.t.Context(), answered)
	if err != nil {
		c.t.Errorf("%s breaks the contract: %v", line, err)
	}
}

// step is a call and what it must answer.
type step struct {
	line string
	body string
	// want is the JSON of the answer. For an error, it is a part of the
	// message.
	want   string
	status int
}

// run makes the calls one after the other.
func (c *client) run(steps []step) {
	c.t.Helper()

	for _, next := range steps {
		answer := c.send(next.line, next.body)
		if answer.Code != next.status {
			c.t.Fatalf("%s: %d %s, want %d",
				next.line, answer.Code, answer.Body, next.status)
		}

		if !next.matches(c.t, answer.Body.String()) {
			c.t.Errorf("%s: %s, want %s", next.line, answer.Body, next.want)
		}
	}
}

// matches reports whether got is the body that the step wants.
func (s step) matches(t *testing.T, got string) bool {
	t.Helper()

	if s.status >= http.StatusBadRequest {
		return strings.Contains(got, s.want)
	}

	return compact(t, got) == compact(t, s.want)
}

// compact returns JSON with its keys in order and without spaces.
func compact(t *testing.T, text string) string {
	t.Helper()

	if text == noBody {
		return text
	}

	var value any

	err := json.Unmarshal([]byte(text), &value)
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}

	sorted, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}

	return string(sorted)
}

func TestAPI_Sites(t *testing.T) {
	t.Parallel()

	renamed := strings.ReplaceAll(siteBody, "Depot", "Mall")
	changed := strings.ReplaceAll(siteAnswer, "Depot", "Mall")
	second := strings.ReplaceAll(siteAnswer, `"id": 1`, `"id": 2`)

	newClient(t).run([]step{
		{sites, noBody, `{"sites": [], "nextPageToken": ""}`, okay},
		{addSite, siteBody, siteAnswer, made},
		{addSite, siteBody, second, made},
		{
			"GET /sites?pageSize=1", noBody,
			`{"sites": [` + siteAnswer + `], "nextPageToken": "1"}`, okay,
		},
		{
			"GET /sites?pageSize=1&pageToken=1", noBody,
			`{"sites": [` + second + `], "nextPageToken": ""}`, okay,
		},
		{editSite, renamed, changed, okay},
		{firstSite, noBody, changed, okay},
		{"PUT /sites/9", renamed, noSite, missing},
		{closeSite, noBody, noBody, gone},
		{closeSite, noBody, noSite, missing},
		{firstSite, noBody, noSite, missing},
	})
}

func TestAPI_Stations(t *testing.T) {
	t.Parallel()

	const (
		first = `{"stationId": "CP001", "siteId": null,
			"certificateSubject": null, "certificateExpiresAt": null,
			"protocol": "ocpp1.6", "connected": true, "securityProfile": 0,
			"boot": {"vendor": "Acme", "model": "One", "serialNumber": "S1",
				"firmware": null},
			"connectors": [{"evseId": null, "connectorId": 1,
				"status": "SuspendedEV",
				"reportedAt": "2026-12-26T10:00:00Z"}]}`
		second = `{"stationId": "CS001", "siteId": null,
			"certificateSubject": {"serialNumber": "S2",
				"organization": "Acme"}, "certificateExpiresAt": null,
			"protocol": "ocpp2.0.1", "connected": false, "securityProfile": 1,
			"boot": {"vendor": "Acme", "model": "Two", "serialNumber": null,
				"firmware": "1.2"},
			"connectors": [{"evseId": 1, "connectorId": 2,
				"status": "Occupied",
				"reportedAt": "2026-12-26T10:00:00Z"}]}`
		third = `{"stationId": "CS002", "siteId": null,
			"certificateSubject": null, "certificateExpiresAt": null,
			"protocol": "ocpp2.0.1", "connected": false, "securityProfile": 0,
			"boot": null, "connectors": []}`
		last = `{"stationId": "NEW", "siteId": null, "protocol": null,
			"certificateSubject": null, "certificateExpiresAt": null,
			"connected": false, "securityProfile": 0, "boot": null,
			"connectors": []}`
	)

	moved := strings.ReplaceAll(second, `"siteId": null`, `"siteId": 1`)

	newClient(t).run([]step{
		{
			stations, noBody, `{"nextPageToken": "more", "stations": [` +
				strings.Join([]string{first, second, third, last}, ",") + `]}`,
			okay,
		},
		{addSite, siteBody, siteAnswer, made},
		{"PUT /stations/cs001/site", `{"siteId": 1}`, moved, okay},
		{"GET /stations/CS001", noBody, moved, okay},
		{moveOne, `{"siteId": 9}`, noSite, missing},
		{moveOne, `{"siteId": 0}`, "siteId", wrong},
		{"PUT /stations/none/site", `{"siteId": 1}`, noStation, missing},
		{closeSite, noBody, noBody, gone},
		{"GET /stations/CS001", noBody, second, okay},
		{moveOne, `{"siteId": null}`, second, okay},
		{"DELETE /stations/CS001", noBody, noBody, gone},
		{"DELETE /stations/none", noBody, noStation, missing},
		{"GET /stations/none", noBody, noStation, missing},
	})
}

func TestAPI_SecureStation(t *testing.T) {
	t.Parallel()

	const (
		secured = `{"authorizationKey": %s, "basicAuthPassword": %s,
			"station": {
			"stationId": "CS001", "siteId": null, "protocol": "ocpp2.0.1",
			"certificateSubject": {"serialNumber": "S2",
				"organization": "Acme"},
			"certificateExpiresAt": "2027-12-26T10:00:00Z",
			"connected": false, "securityProfile": %d,
			"boot": {"vendor": "Acme", "model": "Two", "serialNumber": null,
				"firmware": "1.2"},
			"connectors": [{"evseId": 1, "connectorId": 2,
				"status": "Occupied",
				"reportedAt": "2026-12-26T10:00:00Z"}]}}`
		withPassword, withCertificate = 1, 3
	)

	tested := newClient(t)

	issued := new(certificate.Certificate)
	issued.StationID = "cs001"

	err := issued.ExpiresAt.UnmarshalText([]byte("2027-12-26T10:00:00Z"))
	if err != nil {
		t.Fatal(err)
	}

	err = postgres.NewCertificates(tested.conn).Set(t.Context(), *issued)
	if err != nil {
		t.Fatal(err)
	}

	tested.run([]step{
		{
			"PUT /stations/CS001/security", `{"securityProfile": 3,
				"certificateSubject": {"serialNumber": "S2",
					"organization": "Acme"}}`,
			fmt.Sprintf(secured, "null", "null", withCertificate), okay,
		},
		{
			"PUT /stations/CS001/security",
			`{"securityProfile": 1, "newPassword": true}`,
			fmt.Sprintf(
				secured, strconv.Quote(testutil.MadeAuthorizationKey),
				strconv.Quote(testutil.MadeBasicAuthPassword), withPassword,
			), okay,
		},
		{
			"PUT /stations/CP001/security", `{"securityProfile": 3}`,
			"no subject", conflict,
		},
		{
			"PUT /stations/none/security", `{"securityProfile": 0}`,
			noStation, missing,
		},
		{"PUT /stations/CP001/security", `{"profile": 0}`, "profile", wrong},
	})
}

// Profile 0 lets a station connect without a password, so a caller that forgot
// the profile gets an error.
func TestAPI_SecureStation_NeedsAProfile(t *testing.T) {
	t.Parallel()

	const secure = "PUT /stations/CP001/security"

	newClient(t).run([]step{
		{secure, "{ }", "securityProfile is missing", wrong},
		{
			secure, `{"securityProfile": null}`,
			"securityProfile is missing", wrong,
		},
	})
}

func TestAPI_CreateStation(t *testing.T) {
	t.Parallel()

	const fields = `"siteId": null, "protocol": null, "connected": false,
		"boot": null, "connectors": [], "certificateExpiresAt": null`

	tested := newClient(t)
	tested.run([]step{
		{
			addOne, `{"stationId": "A 1", "securityProfile": 1}`,
			`{"authorizationKey": "` + testutil.MadeAuthorizationKey + `",
				"basicAuthPassword": "` + testutil.MadeBasicAuthPassword + `",
				"station": {
				"stationId": "A 1", "securityProfile": 1,
				"certificateSubject": null, ` + fields + `}}`,
			made,
		},
		{
			addOne, `{"stationId": "A2", "securityProfile": 3,
			"certificateSubject": {"serialNumber": "S1",
				"organization": "Acme"}}`,
			`{"authorizationKey": null, "basicAuthPassword": null,
				"station": {
				"stationId": "A2", "securityProfile": 3,
				"certificateSubject": {"serialNumber": "S1",
					"organization": "Acme"}, ` + fields + `}}`,
			made,
		},
		{addOne, `{"stationId": "CP001"}`, "the station exists", conflict},
	})

	location := tested.send(addOne, `{"stationId": "A 1"}`).
		Header().Get("Location")
	if location != "/api/v1/stations/A%201" {
		t.Errorf("Location = %q", location)
	}
}

func TestAPI_Commands(t *testing.T) {
	t.Parallel()

	newClient(t).run([]step{
		{
			resetOne, soft,
			`{"status": "Accepted"}`, okay,
		},
		{"POST /stations/none/commands/Reset", soft, "", away},
		{"POST /stations/CP001/commands/Dance", `{}`, "", missing},
		{resetOne, `{"type": "Wet"}`, "", wrong},
	})
}

func TestAPI_Tokens(t *testing.T) {
	t.Parallel()

	const (
		card = `{"id": "CARD-1/A", "groupId": "FLEET", "holder": "Ana",
			"blocked": false, "expiresAt": "2020-01-31T00:00:00Z",
			"status": "Expired"}`
		blocked = `{"id": "CARD-2", "groupId": "", "holder": "",
			"blocked": true, "expiresAt": null, "status": "Blocked"}`
	)

	newClient(t).run([]step{
		{"PUT /tokens/CARD-1%2FA", `{"groupId": "FLEET", "holder": "Ana",
			"expiresAt": "2020-01-31T01:00:00+01:00"}`, card, okay},
		{"PUT /tokens/CARD-2", `{"blocked": true}`, blocked, okay},
		{"GET /tokens/card-1%2FA", noBody, card, okay},
		{
			"GET /tokens?pageSize=1", noBody,
			`{"tokens": [` + card + `], "nextPageToken": "CARD-1/A"}`, okay,
		},
		{
			"GET /tokens?pageToken=CARD-1/A", noBody,
			`{"tokens": [` + blocked + `], "nextPageToken": ""}`, okay,
		},
		{"DELETE /tokens/CARD-2", noBody, noBody, gone},
		{"DELETE /tokens/CARD-2", noBody, "token not found", missing},
		{"GET /tokens/CARD-2", noBody, "token not found", missing},
	})
}

// addSession stores what a station told about a transaction.
func addSession(t *testing.T, conn *sql.DB, update *session.Update) {
	t.Helper()

	event := session.Event{Update: update, ID: update.TransactionID}

	err := postgres.NewSessions(conn).Apply(
		t.Context(), update.Protocol, event,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestAPI_Sessions(t *testing.T) {
	t.Parallel()

	const (
		first = `{"id": 1, "protocol": "ocpp1.6", "stationId": "CP001",
			"siteId": null,
			"transactionId": "7", "evseId": null, "connectorId": 2,
			"token": "CARD-1", "startedAt": "2026-12-26T10:00:00Z",
			"endedAt": "2026-12-26T10:00:00Z", "stopReason": "Local",
			"energyWh": 1500}`
		second = `{"id": 2, "protocol": "ocpp1.6", "stationId": "CP002",
			"siteId": null,
			"transactionId": "8", "evseId": null, "connectorId": null,
			"token": null, "startedAt": null, "endedAt": null,
			"stopReason": null, "energyWh": null}`
		start, end = 1000, 2500
		connector  = 2
	)

	moment, err := time.Parse(time.RFC3339, "2026-12-26T10:00:00Z")
	if err != nil {
		t.Fatal(err)
	}

	ended := new(session.Update)
	ended.Protocol, ended.StationID = session.OCPP16, "CP001"
	ended.TransactionID = "7"
	ended.ConnectorID, ended.Token = connector, "CARD-1"
	ended.StartedAt, ended.EndedAt = moment, moment
	ended.StopReason = "Local"
	ended.First = &session.Reading{At: moment, WattHours: start}
	ended.Last = &session.Reading{At: moment, WattHours: end}

	open := new(session.Update)
	open.Protocol, open.StationID = session.OCPP16, "CP002"
	open.TransactionID = "8"

	tested := newClient(t)
	addSession(t, tested.conn, ended)
	addSession(t, tested.conn, open)

	page := func(items, next string) string {
		return `{"sessions": [` + items + `], "nextPageToken": "` + next + `"}`
	}

	tested.run([]step{
		{"GET /sessions", noBody, page(second+","+first, ""), okay},
		{"GET /sessions?pageSize=1", noBody, page(second, "2"), okay},
		{"GET /sessions?pageToken=2", noBody, page(first, ""), okay},
		{"GET /sessions?stationId=cp001", noBody, page(first, ""), okay},
		{"GET /sessions?open=true", noBody, page(second, ""), okay},
	})
}

// audited is a page of the audit log.
type audited struct {
	Entries []auditedChange `json:"entries"`
}

type auditedChange struct {
	Status    *int      `json:"status"`
	At        time.Time `json:"at"`
	User      any       `json:"user"`
	Operation string    `json:"operation"`
	Target    string    `json:"target"`
}

// text returns the change as JSON, without its time.
func (a auditedChange) text(t *testing.T) string {
	t.Helper()

	if time.Since(a.At).Abs() > time.Hour {
		t.Errorf("the time of %+v is wrong", a)
	}

	line, err := json.Marshal([]any{a.User, a.Operation, a.Target, a.Status})
	if err != nil {
		t.Fatal(err)
	}

	return string(line)
}

// The log has the changes that work and the ones that fail, and no reads.
func TestAPI_Audit(t *testing.T) {
	t.Parallel()

	tested := newClient(t)
	tested.send(addOne, `{"stationId": "A 1"}`)
	tested.send("DELETE /sites/9", noBody)
	tested.send(sites, noBody)

	tested.users.role = user.RoleViewer
	tested.send("DELETE /tokens/CARD-1", noBody)

	var page audited

	err := json.Unmarshal(
		tested.send("GET /audit", noBody).Body.Bytes(), &page,
	)
	if err != nil {
		t.Fatal(err)
	}

	got := make([]string, len(page.Entries))
	for index, entry := range page.Entries {
		got[index] = entry.text(t)
	}

	const ana = `[{"name":"ana","subject":"7f3a"},`

	want := ana + `"deleteSite","/sites/9",404]` + "\n" +
		ana + `"createStation","/stations/A%201",201]`
	if strings.Join(got, "\n") != want {
		t.Errorf("audit = %q, want %q", got, want)
	}
}

// Without its entry in the audit log, a change does not happen.
func TestAPI_ChangesNothingWithoutTheAuditLog(t *testing.T) {
	t.Parallel()

	tested := newClient(t)

	_, err := tested.conn.ExecContext(
		t.Context(), "ALTER TABLE csms.audit RENAME TO away",
	)
	if err != nil {
		t.Fatal(err)
	}

	tested.run([]step{
		{addSite, siteBody, "its log has the reason", away},
		{sites, noBody, `{"sites": [], "nextPageToken": ""}`, okay},
	})
}

func TestAPI_ChecksThePermission(t *testing.T) {
	t.Parallel()

	const (
		guest  = "guest" // a role that a provider made up
		helper = "helper"
		start  = "POST /stations/CP001/commands/RequestStartTransaction"
	)

	reads := []string{stations, "GET /audit"}
	changes := []string{
		addSite, "PUT /tokens/CARD-1", "DELETE /stations/CP001", resetOne,
	}
	people := []string{"GET /roles", "DELETE /roles/helper"}
	tested := newClient(t)

	tested.users.role = user.RoleAdmin
	tested.run([]step{{
		"PUT /roles/" + helper,
		`{"description": "", "everySite": true,
			"permissions": ["charging.control"]}`,
		`{"name": "helper", "description": "", "builtIn": false,
			"everySite": true, "sites": [],
			"permissions": ["stations.read", "charging.control"]}`, okay,
	}})

	for _, test := range []struct {
		role   string
		lines  []string
		status int
	}{
		{noRole, reads, http.StatusUnauthorized},
		{noRole, changes, http.StatusUnauthorized},
		{guest, reads, http.StatusForbidden},
		{user.RoleViewer, reads, okay},
		{user.RoleViewer, changes, http.StatusForbidden},
		{user.RoleOperator, people, http.StatusForbidden},
		{helper, []string{stations}, okay},
		{helper, []string{start}, wrong}, // the body is no such command
		{helper, changes, http.StatusForbidden},
	} {
		tested.users.role = test.role

		for _, line := range test.lines {
			answer := tested.send(line, siteBody)
			if answer.Code != test.status {
				t.Errorf("%q: %s: %d %s, want %d", test.role, line,
					answer.Code, answer.Body, test.status)
			}
		}
	}
}

func TestAPI_RefusesWrongRequests(t *testing.T) {
	t.Parallel()

	const tooMuch = 100_000

	tested := newClient(t)

	//nolint:gosec // the tokens are cards of drivers, and no secrets
	for line, body := range map[string]string{
		"GET /sites?pageSize=0":       noBody,
		"GET /tokens?pageSize=101":    noBody,
		"GET /stations?pageSize=x":    noBody,
		"GET /audit?pageSize=x":       noBody,
		"GET /sites?pageToken=x":      noBody,
		"GET /audit?pageToken=-1":     noBody,
		"GET /sessions?pageToken=x":   noBody,
		"GET /sessions?pageSize=x":    noBody,
		"GET /sessions?stationId=%00": noBody,
		"GET /sessions?stationId=%ff": noBody,
		"GET /tokens?pageToken=%00":   noBody,
		"GET /tokens/%00":             noBody,
		"DELETE /tokens/%C3%B1":       noBody,
		"DELETE /sites/x":             noBody,
		"GET /sites/x":                noBody,
		"PUT /sites/x":                siteBody,
		"PUT /tokens/%01":             `{}`,
		"PUT /tokens/CARD-1":          `{"holder": "\u0000"}`,
		"PUT /tokens/CARD-2":          `{"groupId": "ñ"}`,
		"PUT /tokens/CARD-3":          `{"owner": "Ana"}`,
		"PUT /tokens/CARD-4":          `{} {}`,
		editSite:                      `{"name": "Depot"}`,
		"PUT /stations/CP001/site":    noBody,
		addOne:                        `[]`,
		addSite:                       strings.Repeat(" ", tooMuch) + "{}",
	} {
		if code := tested.send(line, body).Code; code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", line, code)
		}
	}
}

func TestAPI_SaysThatTheEngineIsAway(t *testing.T) {
	t.Parallel()

	tested := newClient(t)
	// Nothing listens there.
	tested.handler = tested.newHandler(testutil.Dial(t, "127.0.0.1:1"))

	tested.run([]step{
		{stations, noBody, "the engine is away", away},
	})
}

// Everybody may read the contract, and an unknown path gets JSON too.
func TestAPI_WithoutASignIn(t *testing.T) {
	t.Parallel()

	tested := newClient(t)
	tested.users.role = noRole

	for path, want := range map[string]string{
		"/openapi.yaml": "openapi: 3.0.3",
		"/nothing":      `{"error":"there is no such call"}`,
	} {
		recorder := httptest.NewRecorder()
		tested.handler.ServeHTTP(recorder, httptest.NewRequestWithContext(
			t.Context(), http.MethodGet, api.Prefix+path, http.NoBody,
		))

		if len(recorder.Body.String()) == none ||
			!strings.HasPrefix(recorder.Body.String(), want) {
			t.Errorf("%s: %d %s", path, recorder.Code, recorder.Body)
		}
	}
}
