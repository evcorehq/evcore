package testutil

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The users of the Keycloak of the tests. KeycloakBoss is also an
// administrator of Keycloak, and KeycloakProgram is a service account.
const (
	KeycloakBoss    = "id-boss"
	KeycloakAna     = "id-ana"
	KeycloakGrouped = "id-grouped"
	KeycloakProgram = "id-program"
)

const (
	keycloakRealm = "/auth/admin/realms/evcore"
	idKey         = "id"
	nameKey       = "username"
	accountKey    = "/users/{id}"
	groupedRole   = "admin"
	mappingsKey   = accountKey + "/role-mappings/realm"
	roleKey       = "/roles/{name}"
	roleNameKey   = "name"
	start         = 0
	// created is 2026-12-26 at 10:00 UTC, in milliseconds.
	created = 1_798_279_200_000
	// tokenLife is the default of Keycloak, in seconds.
	tokenLife = 300
)

// Keycloak is one that keeps its realm in memory. It knows the calls that
// EVCore makes.
type Keycloak struct {
	// Address is what [keycloak.New] takes.
	Address  string
	accounts map[string]map[string]any
	// held has the names of the roles of each user.
	held map[string][]string
	// Roles has the roles that each role of the realm includes.
	Roles map[string][]string
	// Passwords has the last password that somebody gave each user.
	Passwords map[string]string
	// Failing is the start of a call that fails, such as
	// "POST /users/id-ana/logout".
	Failing string
	lock    sync.Mutex
}

// NewKeycloak starts a Keycloak with the users of the tests.
func NewKeycloak(t *testing.T) *Keycloak {
	t.Helper()

	fake := new(Keycloak)
	fake.accounts = map[string]map[string]any{}
	fake.held = map[string][]string{
		KeycloakBoss: {"admin", "keycloak-admin"}, KeycloakAna: {"viewer"},
	}
	fake.Passwords = map[string]string{}
	fake.Roles = map[string][]string{
		"admin": nil, "operator": nil, "viewer": nil, "keycloak-admin": nil,
		"csms-api": nil,
	}

	for _, accountID := range []string{
		KeycloakBoss, KeycloakAna, KeycloakGrouped, KeycloakProgram,
	} {
		fake.accounts[accountID] = map[string]any{
			idKey: accountID, nameKey: strings.TrimPrefix(accountID, "id-"),
			"enabled": true, "createdTimestamp": int64(created),
			// An attribute that EVCore does not know.
			"locale": "es",
		}
	}

	fake.accounts[KeycloakProgram]["serviceAccountClientId"] = "billing"

	server := httptest.NewServer(fake.routes())
	t.Cleanup(server.Close)
	fake.Address = server.URL + "/auth"

	return fake
}

// Account returns what Keycloak has about a user, or nil.
func (k *Keycloak) Account(accountID string) map[string]any {
	k.lock.Lock()
	defer k.lock.Unlock()

	return maps.Clone(k.accounts[accountID])
}

func (k *Keycloak) routes() http.Handler {
	mux := http.NewServeMux()
	handle := func(method, path string, handler http.HandlerFunc) {
		mux.HandleFunc(method+" "+keycloakRealm+path, k.guard(handler))
	}

	mux.HandleFunc(
		"POST /auth/realms/evcore/protocol/openid-connect/token", signIn,
	)
	handle(http.MethodGet, "/users", k.listAccounts)
	handle(http.MethodPost, "/users", k.addAccount)
	handle(http.MethodGet, accountKey, k.getAccount)
	handle(http.MethodPut, accountKey, k.setAccount)
	handle(http.MethodDelete, accountKey, k.removeAccount)
	handle(http.MethodPost, accountKey+"/logout", empty)
	handle(http.MethodPut, accountKey+"/reset-password", k.setPassword)
	handle(http.MethodGet, mappingsKey, k.listHeld)
	handle(
		http.MethodGet, accountKey+"/role-mappings/realm/composite",
		k.listEffective,
	)
	handle(http.MethodPost, mappingsKey, k.mapRoles)
	handle(http.MethodDelete, mappingsKey, k.mapRoles)
	handle(http.MethodPost, "/roles", k.addRole)
	handle(http.MethodGet, roleKey, k.getRole)
	handle(http.MethodPut, roleKey, k.getRole)
	handle(http.MethodDelete, roleKey, k.removeRole)
	handle(http.MethodPost, roleKey+"/composites", k.extendRole)

	return mux
}

// signIn gives a token to the program csms, for the administration only.
func signIn(writer http.ResponseWriter, request *http.Request) {
	client, secret, _ := request.BasicAuth()
	if client != "csms" || secret != "secret" ||
		request.FormValue("scope") != "kc-admin-api" {
		reply(writer, http.StatusUnauthorized, nil)

		return
	}

	reply(writer, http.StatusOK, map[string]any{
		"access_token": "admin-token", "token_type": "Bearer",
		"expires_in": tokenLife,
	})
}

// guard refuses a call without the token, and the one that has to fail.
func (k *Keycloak) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		k.lock.Lock()
		defer k.lock.Unlock()

		line := request.Method + " " +
			strings.TrimPrefix(request.URL.Path, keycloakRealm)

		switch {
		case request.Header.Get("Authorization") != "Bearer admin-token":
			reply(writer, http.StatusUnauthorized, nil)
		case k.Failing != "" && strings.HasPrefix(line, k.Failing):
			reply(writer, http.StatusInternalServerError, nil)
		case request.PathValue(idKey) != "" &&
			k.accounts[request.PathValue(idKey)] == nil:
			reply(writer, http.StatusNotFound, nil)
		default:
			next(writer, request)
		}
	}
}

func (k *Keycloak) listAccounts(
	writer http.ResponseWriter, request *http.Request,
) {
	search := strings.Trim(request.FormValue("search"), "*")
	first, _ := strconv.Atoi(request.FormValue("first"))
	maximum, _ := strconv.Atoi(request.FormValue("max"))

	accounts := []map[string]any{}

	for _, accountID := range slices.Sorted(maps.Keys(k.accounts)) {
		if accountID != KeycloakProgram && strings.Contains(accountID, search) {
			accounts = append(accounts, k.accounts[accountID])
		}
	}

	accounts = accounts[min(first, len(accounts)):]

	reply(writer, http.StatusOK, accounts[:min(maximum, len(accounts))])
}

// credential is a password in a call.
type credential struct {
	Value string
}

type newAccount struct {
	Username    string
	Credentials []credential
}

func (k *Keycloak) addAccount(
	writer http.ResponseWriter, request *http.Request,
) {
	var body newAccount

	text := map[string]any{}
	receive(request, &text, &body)

	accountID := "id-" + body.Username

	switch {
	case body.Username == "":
		reply(writer, http.StatusBadRequest, map[string]any{
			"errorMessage": "User name is missing",
		})
	case k.accounts[accountID] != nil:
		reply(writer, http.StatusConflict, map[string]any{
			"errorMessage": "User exists with same username",
		})
	default:
		delete(text, "credentials")

		text[idKey] = accountID
		k.accounts[accountID] = text
		k.Passwords[accountID] = body.Credentials[start].Value
		writer.Header().Set("Location", "https://any/users/"+accountID)
		reply(writer, http.StatusCreated, nil)
	}
}

func (k *Keycloak) getAccount(
	writer http.ResponseWriter, request *http.Request,
) {
	reply(writer, http.StatusOK, k.accounts[request.PathValue(idKey)])
}

func (k *Keycloak) setAccount(
	writer http.ResponseWriter, request *http.Request,
) {
	account := map[string]any{}
	receive(request, &account)

	k.accounts[request.PathValue(idKey)] = account

	empty(writer, request)
}

func (k *Keycloak) removeAccount(
	writer http.ResponseWriter, request *http.Request,
) {
	delete(k.accounts, request.PathValue(idKey))
	empty(writer, request)
}

func (k *Keycloak) setPassword(
	writer http.ResponseWriter, request *http.Request,
) {
	var body credential

	receive(request, &body)

	k.Passwords[request.PathValue(idKey)] = body.Value

	empty(writer, request)
}

// namedRole is a role in a call.
type namedRole struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func newNamedRole(name string) namedRole {
	return namedRole{ID: "role-" + name, Name: name}
}

func (k *Keycloak) listHeld(writer http.ResponseWriter, request *http.Request) {
	reply(writer, http.StatusOK, namedRoles(append(
		slices.Clone(k.held[request.PathValue(idKey)]),
		"default-roles-evcore",
	)))
}

// listEffective adds what comes with a group.
func (k *Keycloak) listEffective(
	writer http.ResponseWriter, request *http.Request,
) {
	accountID := request.PathValue(idKey)
	names := append(slices.Clone(k.held[accountID]), "offline_access")

	if accountID == KeycloakGrouped {
		names = append(names, groupedRole)
	}

	reply(writer, http.StatusOK, namedRoles(names))
}

func namedRoles(names []string) []namedRole {
	roles := make([]namedRole, len(names))
	for index, name := range names {
		roles[index] = newNamedRole(name)
	}

	return roles
}

// mapRoles gives or takes roles. Keycloak finds a role by its ID and name.
func (k *Keycloak) mapRoles(writer http.ResponseWriter, request *http.Request) {
	var roles []namedRole

	receive(request, &roles)

	accountID := request.PathValue(idKey)

	for _, role := range roles {
		if role != newNamedRole(role.Name) {
			reply(writer, http.StatusNotFound, nil)

			return
		}

		k.held[accountID] = slices.DeleteFunc(
			k.held[accountID],
			func(name string) bool { return name == role.Name },
		)

		if request.Method == http.MethodPost {
			k.held[accountID] = append(k.held[accountID], role.Name)
		}
	}

	empty(writer, request)
}

func (k *Keycloak) addRole(writer http.ResponseWriter, request *http.Request) {
	var role namedRole

	receive(request, &role)

	if _, found := k.Roles[role.Name]; found {
		reply(writer, http.StatusConflict, nil)

		return
	}

	k.Roles[role.Name] = nil

	reply(writer, http.StatusCreated, nil)
}

func (k *Keycloak) getRole(writer http.ResponseWriter, request *http.Request) {
	name := request.PathValue(roleNameKey)
	if _, found := k.Roles[name]; !found {
		reply(writer, http.StatusNotFound, nil)

		return
	}

	reply(writer, http.StatusOK, newNamedRole(name))
}

// removeRole also takes the role from every user, as Keycloak does.
func (k *Keycloak) removeRole(
	writer http.ResponseWriter, request *http.Request,
) {
	name := request.PathValue(roleNameKey)
	if _, found := k.Roles[name]; !found {
		reply(writer, http.StatusNotFound, nil)

		return
	}

	delete(k.Roles, name)

	for accountID, names := range k.held {
		k.held[accountID] = slices.DeleteFunc(
			names, func(other string) bool { return other == name },
		)
	}

	empty(writer, request)
}

func (k *Keycloak) extendRole(
	writer http.ResponseWriter, request *http.Request,
) {
	var parts []namedRole

	receive(request, &parts)

	name := request.PathValue(roleNameKey)
	for _, part := range parts {
		k.Roles[name] = append(k.Roles[name], part.Name)
	}

	empty(writer, request)
}

func empty(writer http.ResponseWriter, _ *http.Request) {
	writer.WriteHeader(http.StatusNoContent)
}

// receive reads the body into each target. A body that is no JSON leaves them
// empty.
func receive(request *http.Request, targets ...any) {
	var body json.RawMessage

	_ = json.NewDecoder(request.Body).Decode(&body)

	for _, target := range targets {
		_ = json.Unmarshal(body, target)
	}
}

func reply(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)

	if body != nil {
		_ = json.NewEncoder(writer).Encode(body) //nolint:errchkjson // a test
	}
}
