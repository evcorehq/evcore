//go:build !unit && !integration

package signin_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
)

const (
	clientID     = "csms"
	clientSecret = "secret"
	audience     = "csms-api"
	keyID        = "key"
	subject      = "7f3a"
	goodCode     = "good"
	tokenLife    = 5 * time.Minute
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
	// refuses makes it refuse every refresh token.
	refuses bool
	// noIDToken makes it leave the ID token out of a refresh.
	noIDToken bool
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
	fake.roles = []string{"offline_access", "operator"}

	keys := new(oidctest.Server)
	keys.PublicKeys = []oidctest.PublicKey{{
		PublicKey: key.Public(), KeyID: keyID, Algorithm: oidc.ES256,
	}}

	mux := http.NewServeMux()
	mux.Handle("GET /keys", keys)
	mux.HandleFunc("POST /token", fake.token)
	mux.HandleFunc("GET /.well-known/openid-configuration", fake.discover)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	keys.SetIssuer(server.URL)
	fake.address = server.URL

	return fake
}

func (p *provider) discover(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, map[string]any{
		"issuer":                                p.address,
		"authorization_endpoint":                p.address + "/auth",
		"token_endpoint":                        p.address + "/token",
		"jwks_uri":                              p.address + "/keys",
		"end_session_endpoint":                  p.address + "/logout",
		"id_token_signing_alg_values_supported": []string{oidc.ES256},
	})
}

// token gives the tokens for a code or for a refresh token.
func (p *provider) token(writer http.ResponseWriter, request *http.Request) {
	refresh := request.FormValue("grant_type") == "refresh_token"
	client, secret, _ := request.BasicAuth()

	allowed := request.FormValue("code") == goodCode &&
		request.FormValue("code_verifier") != ""
	if refresh {
		allowed = !p.refuses
	}

	writer.Header().Set("Content-Type", "application/json")

	if !allowed || client != clientID || secret != clientSecret {
		writer.WriteHeader(http.StatusBadRequest)

		writeJSON(writer, map[string]any{"error": "invalid_grant"})

		return
	}

	answer := map[string]any{
		"access_token": "access", "token_type": "Bearer",
		"refresh_token": "refresh", "expires_in": tokenLife.Seconds(),
	}
	if !refresh || !p.noIDToken {
		answer["id_token"] = p.idToken()
	}

	writeJSON(writer, answer)
}

func (p *provider) idToken() string {
	return p.sign(map[string]any{
		"nonce": p.nonce, "preferred_username": anaName, "roles": p.roles,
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
