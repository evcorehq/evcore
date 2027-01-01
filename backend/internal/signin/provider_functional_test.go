//go:build !unit && !integration

package signin_test

import (
	"cmp"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	clientID     = "csms"
	clientSecret = "secret"
	audience     = "csms-api"
	keyID        = "key"
	subject      = "7f3a"
	goodCode     = "good"
	refreshToken = "refresh_token"
	tokenLife    = 5 * time.Minute
	// issuerPath is where the issuer can be. The other pages stay outside.
	issuerPath = "/oidc"
)

// provider is an OpenID Connect provider with one user.
type provider struct {
	key *ecdsa.PrivateKey
	// address is the issuer.
	address string
	// nonce is the one of the last sign-in.
	nonce string
	// subject and roles are the ones of the user.
	subject string
	roles   []string
	// refusal is its error for every refresh token, when there is one.
	refusal string
	// noIDToken makes it leave the ID token out of a refresh.
	noIDToken bool
	// noRefreshToken makes it give none.
	noRefreshToken bool
	// tokenLife is how long its tokens are good.
	tokenLife time.Duration
}

// newProvider starts a provider for one test.
func newProvider(t *testing.T) *provider {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	fake := new(provider)
	fake.key = key
	fake.subject = subject
	fake.tokenLife = tokenLife
	fake.roles = []string{"offline_access", user.RoleOperator}

	keys := new(oidctest.Server)
	keys.PublicKeys = []oidctest.PublicKey{{
		PublicKey: key.Public(), KeyID: keyID, Algorithm: oidc.ES256,
	}}

	mux := http.NewServeMux()
	mux.Handle("GET /keys", keys)
	mux.HandleFunc("POST /token", fake.token)
	mux.HandleFunc("GET /.well-known/openid-configuration", fake.discover)
	mux.HandleFunc(
		"GET "+issuerPath+"/.well-known/openid-configuration", fake.discover,
	)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	keys.SetIssuer(server.URL)
	fake.address = server.URL

	return fake
}

func (p *provider) discover(writer http.ResponseWriter, _ *http.Request) {
	host := strings.TrimSuffix(p.address, issuerPath)

	writeJSON(writer, map[string]any{
		"issuer":                                p.address,
		"authorization_endpoint":                host + "/auth",
		"token_endpoint":                        host + "/token",
		"jwks_uri":                              host + "/keys",
		"end_session_endpoint":                  host + "/logout",
		"id_token_signing_alg_values_supported": []string{oidc.ES256},
	})
}

// token gives the tokens for a code or for a refresh token.
func (p *provider) token(writer http.ResponseWriter, request *http.Request) {
	refresh := request.FormValue("grant_type") == refreshToken
	client, secret, _ := request.BasicAuth()

	allowed := request.FormValue("code") == goodCode &&
		request.FormValue("code_verifier") != ""
	if refresh {
		allowed = p.refusal == ""
	}

	writer.Header().Set("Content-Type", "application/json")

	if !allowed || client != clientID || secret != clientSecret {
		writer.WriteHeader(http.StatusBadRequest)

		writeJSON(writer, map[string]any{
			"error": cmp.Or(p.refusal, "invalid_grant"),
		})

		return
	}

	answer := map[string]any{
		"access_token": "access", "token_type": "Bearer",
		refreshToken: "refresh", "expires_in": p.tokenLife.Seconds(),
	}
	if p.noRefreshToken {
		delete(answer, refreshToken)
	}

	if !refresh || !p.noIDToken {
		answer["id_token"] = p.idToken()
	}

	writeJSON(writer, answer)
}

func (p *provider) idToken() string {
	return p.sign(map[string]any{
		"nonce": p.nonce, "preferred_username": "ana", rolesClaim: p.roles,
	})
}

// sign returns a token with claims. They replace the ones of an ID token.
func (p *provider) sign(claims map[string]any) string {
	all := map[string]any{
		"iss": p.address, "aud": clientID, "sub": p.subject,
		"exp": time.Now().Add(time.Hour).Unix(),
	}
	maps.Copy(all, claims)

	text, err := json.Marshal(all)
	if err != nil {
		return err.Error()
	}

	return oidctest.SignIDToken(p.key, keyID, oidc.ES256, string(text))
}

func writeJSON(writer http.ResponseWriter, value map[string]any) {
	err := json.NewEncoder(writer).Encode(value)
	if err != nil {
		panic(err)
	}
}
