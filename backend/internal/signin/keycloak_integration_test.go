//go:build !unit && !functional

package signin_test

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	keycloakImage  = "keycloak/keycloak:26.8.4"
	keycloakPort   = "8080/tcp"
	keycloakSecret = "secret"
	keycloakAdmin  = "root"
	realmPath      = "/realms/evcore"
	tokenPath      = "/protocol/openid-connect/token"
)

// keycloakRealm is the realm evcore, for a CSMS at ADDRESS.
//
//go:embed testdata/keycloak-realm.json
var keycloakRealm string

// realKeycloak is a Keycloak with the realm evcore.
type realKeycloak struct {
	address string
}

func startKeycloak(t *testing.T) *realKeycloak {
	t.Helper()

	entry := newGate(t)
	entry.open(t, start(
		t, keycloakImage,
		testcontainers.WithCmd("start-dev"),
		testcontainers.WithExposedPorts(keycloakPort),
		testcontainers.WithEnv(map[string]string{
			"KC_BOOTSTRAP_ADMIN_USERNAME": keycloakAdmin,
			"KC_BOOTSTRAP_ADMIN_PASSWORD": personPassword,
		}),
		testcontainers.WithWaitStrategyAndDeadline(
			startLimit, wait.ForHTTP("/realms/master").WithPort(keycloakPort),
		),
	))

	return &realKeycloak{address: entry.address()}
}

// admin returns the console with a new token, because one is good for a minute.
func (k *realKeycloak) admin(t *testing.T) console {
	t.Helper()

	return console{
		address: k.address + "/admin",
		token: grant(
			t, k.address+"/realms/master"+tokenPath, "", "", url.Values{
				grantType: {passwordField}, "client_id": {"admin-cli"},
				"username": {keycloakAdmin}, passwordField: {personPassword},
			},
		),
	}
}

func (k *realKeycloak) config(t *testing.T, address string) signin.Config {
	t.Helper()

	k.admin(t).call(
		t, http.MethodPost, "/realms",
		strings.ReplaceAll(keycloakRealm, "ADDRESS", address), nil,
	)

	return signin.Config{
		PublicURL: address, Issuer: k.address + realmPath,
		DiscoveryURL: k.address + realmPath,
		ClientID:     "csms", ClientSecret: keycloakSecret,
		APIAudience: "csms-api", RolesClaim: "", Scopes: "",
	}
}

// personPath returns the path of the person in the console.
func (*realKeycloak) personPath(t *testing.T, admin console) string {
	t.Helper()

	var found []created

	admin.call(
		t, http.MethodGet, realmPath+"/users?exact=true&username="+person, "",
		&found,
	)

	for _, one := range found {
		return realmPath + "/users/" + one.ID
	}

	t.Fatal("Keycloak does not know the person")

	return ""
}

func (k *realKeycloak) setRole(t *testing.T, role string) {
	t.Helper()

	admin := k.admin(t)
	path := k.personPath(t, admin) + "/role-mappings/realm"

	var held, next json.RawMessage

	admin.call(t, http.MethodGet, path, "", &held)
	admin.call(t, http.MethodDelete, path, string(held), nil)
	admin.call(t, http.MethodGet, realmPath+"/roles/"+role, "", &next)
	admin.call(t, http.MethodPost, path, "["+string(next)+"]", nil)
}

func (k *realKeycloak) block(t *testing.T) {
	t.Helper()

	admin := k.admin(t)
	admin.call(
		t, http.MethodPut, k.personPath(t, admin),
		`{"username": "`+person+`", "enabled": false}`, nil,
	)
}

func (k *realKeycloak) programToken(t *testing.T) string {
	t.Helper()

	return grant(
		t, k.address+realmPath+tokenPath, program, keycloakSecret,
		url.Values{grantType: {clientCredentials}},
	)
}
