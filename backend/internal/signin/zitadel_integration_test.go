//go:build !unit && !functional

package signin_test

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	zitadelImage    = "ghcr.io/zitadel/zitadel:v4.23.0"
	zitadelDatabase = "postgres:16"
	zitadelPort     = "8080/tcp"
	// patPath and patMode are of the file that Zitadel writes its first token
	// to. It may not create one.
	patPath  = "/pat"
	patMode  = 0o666
	projects = "/management/v1/projects"
	accounts = "/management/v1/users/"
)

// zitadelSettings has one setting in each line.
//
//go:embed testdata/zitadel.env
var zitadelSettings string

// realZitadel is a Zitadel with the project EVCore.
type realZitadel struct {
	admin     console
	projectID string
	personID  string
	// grantID is the role of the person in the project.
	grantID string
	program credentials
}

// created is the answer to a new object.
type created struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	UserGrantID string `json:"userGrantId"`
}

// credentials are the ones of a program or of the CSMS.
type credentials struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

func startZitadel(t *testing.T) *realZitadel {
	t.Helper()

	entry := newGate(t)
	container := runZitadel(t, entry.port())
	entry.open(t, container)

	file, err := container.CopyFileFromContainer(t.Context(), patPath)
	if err != nil {
		t.Fatal(err)
	}

	token, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}

	zitadel := new(realZitadel)
	zitadel.admin.address = entry.address()
	zitadel.admin.token = strings.TrimSpace(string(token))
	zitadel.waitForTheAPI(t)

	return zitadel
}

// runZitadel starts Zitadel and its database. The port is the one that the
// browser sees.
func runZitadel(t *testing.T, port string) *testcontainers.DockerContainer {
	t.Helper()
	needDocker(t)

	private, err := network.New(t.Context())
	testcontainers.CleanupNetwork(t, private)

	if err != nil {
		t.Fatal(err)
	}

	start(
		t, zitadelDatabase,
		network.WithNetwork([]string{"database"}, private),
		testcontainers.WithEnv(map[string]string{
			"POSTGRES_PASSWORD": "secret",
		}),
		testcontainers.WithWaitStrategyAndDeadline(
			startLimit, wait.ForExec([]string{
				"pg_isready", "--host=127.0.0.1", "--username=postgres",
			}),
		),
	)

	settings := map[string]string{"ZITADEL_EXTERNALPORT": port}

	for line := range strings.Lines(zitadelSettings) {
		name, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok {
			settings[name] = value
		}
	}

	return start(
		t, zitadelImage,
		network.WithNetwork([]string{"zitadel"}, private),
		testcontainers.WithExposedPorts(zitadelPort),
		testcontainers.WithCmd("start-from-init", "--masterkeyFromEnv"),
		testcontainers.WithEnv(settings),
		testcontainers.WithFiles(testcontainers.ContainerFile{
			HostFilePath: "", Reader: strings.NewReader("\n"),
			ContainerFilePath: patPath, FileMode: patMode,
		}),
		testcontainers.WithWaitStrategyAndDeadline(
			startLimit, wait.ForHTTP("/debug/ready").WithPort(zitadelPort),
		),
	)
}

// waitForTheAPI waits for the part of Zitadel that is ready last.
func (z *realZitadel) waitForTheAPI(t *testing.T) {
	t.Helper()

	const pause = 200 * time.Millisecond

	deadline := time.Now().Add(startLimit)
	for ; time.Now().Before(deadline); <-time.After(pause) {
		request, err := http.NewRequestWithContext(
			t.Context(), http.MethodGet,
			z.admin.address+"/management/v1/healthz", http.NoBody,
		)
		if err != nil {
			t.Fatal(err)
		}

		response, err := http.DefaultClient.Do(request)
		if err != nil {
			continue
		}

		_ = response.Body.Close()

		if response.StatusCode == http.StatusOK {
			return
		}
	}

	t.Fatal("the API of Zitadel does not answer")
}

func (z *realZitadel) config(t *testing.T, address string) signin.Config {
	t.Helper()

	var project created

	z.admin.call(
		t, http.MethodPost, projects,
		`{"name": "EVCore", "projectRoleAssertion": true}`, &project,
	)
	z.projectID = project.ID

	for _, role := range []string{user.RoleOperator, user.RoleViewer} {
		z.admin.call(
			t, http.MethodPost, projects+"/"+z.projectID+"/roles",
			fmt.Sprintf(`{"roleKey": %q, "displayName": %q}`, role, role), nil,
		)
	}

	z.addPerson(t)
	z.addProgram(t)

	var client credentials

	// The mode for development allows an address without TLS.
	z.admin.call(
		t, http.MethodPost, projects+"/"+z.projectID+"/apps/oidc",
		strings.ReplaceAll(`{
			"name": "csms",
			"redirectUris": ["ADDRESS/auth/csms/callback"],
			"postLogoutRedirectUris": ["ADDRESS/auth/csms/signed-out"],
			"responseTypes": ["OIDC_RESPONSE_TYPE_CODE"],
			"grantTypes": [
				"OIDC_GRANT_TYPE_AUTHORIZATION_CODE",
				"OIDC_GRANT_TYPE_REFRESH_TOKEN"
			],
			"appType": "OIDC_APP_TYPE_WEB",
			"authMethodType": "OIDC_AUTH_METHOD_TYPE_BASIC",
			"idTokenRoleAssertion": true,
			"idTokenUserinfoAssertion": true,
			"devMode": true
		}`, "ADDRESS", address), &client,
	)

	return signin.Config{
		PublicURL: address, Issuer: z.admin.address,
		DiscoveryURL: z.admin.address,
		ClientID:     client.ClientID, ClientSecret: client.ClientSecret,
		APIAudience: z.projectID,
		RolesClaim:  "urn:zitadel:iam:org:project:" + z.projectID + ":roles",
		Scopes:      "openid profile offline_access",
	}
}

func (z *realZitadel) addPerson(t *testing.T) {
	t.Helper()

	var made created

	z.admin.call(t, http.MethodPost, "/v2/users/human", fmt.Sprintf(`{
		"username": %q,
		"profile": {"givenName": "Ana", "familyName": "Lopez"},
		"email": {"email": "ana@example.com", "isVerified": true},
		"password": {"password": %q, "changeRequired": false}
	}`, person, personPassword), &made)

	z.personID = made.UserID
	z.grantID = z.give(t, made.UserID)
}

func (z *realZitadel) addProgram(t *testing.T) {
	t.Helper()

	var made created

	z.admin.call(t, http.MethodPost, accounts+"machine", fmt.Sprintf(`{
		"userName": %q, "name": %q,
		"accessTokenType": "ACCESS_TOKEN_TYPE_JWT"
	}`, program, program), &made)
	z.give(t, made.UserID)
	z.admin.call(
		t, http.MethodPut, accounts+made.UserID+"/secret", "{}", &z.program,
	)
}

// give gives a user the role operator, and returns the ID of that.
func (z *realZitadel) give(t *testing.T, userID string) string {
	t.Helper()

	var made created

	z.admin.call(t, http.MethodPost, accounts+userID+"/grants", fmt.Sprintf(
		`{"projectId": %q, "roleKeys": [%q]}`, z.projectID, user.RoleOperator,
	), &made)

	return made.UserGrantID
}

func (z *realZitadel) setRole(t *testing.T, role string) {
	t.Helper()

	z.admin.call(
		t, http.MethodPut, accounts+z.personID+"/grants/"+z.grantID,
		fmt.Sprintf(`{"roleKeys": [%q]}`, role), nil,
	)
}

func (z *realZitadel) block(t *testing.T) {
	t.Helper()

	z.admin.call(
		t, http.MethodPost, "/v2/users/"+z.personID+"/deactivate", "{}", nil,
	)
}

func (z *realZitadel) programToken(t *testing.T) string {
	t.Helper()

	return grant(
		t, z.admin.address+"/oauth/v2/token", z.program.ClientID,
		z.program.ClientSecret, url.Values{
			grantType: {clientCredentials},
			"scope": {
				"openid urn:zitadel:iam:org:project:id:" + z.projectID +
					":aud urn:zitadel:iam:org:projects:roles",
			},
		},
	)
}
