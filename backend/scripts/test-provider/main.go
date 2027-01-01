// Command test-provider is an OpenID Connect provider for the package test. It
// asks for no password, so it is not in the package.
//
//	PUT /user   {"name":"ana","roles":["admin"]}  the user of the next sign-in
//	POST /token/program  the same                 a token for the API
//
// usage: test-provider [-listen address]
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
)

const (
	readTimeout = 5 * time.Second
	keyID       = "key"
	tokenLife   = 5 * time.Minute
	// callback is where EVCore waits for the browser.
	callback = "http://localhost:8081/auth/csms/callback"
)

// account is a user or a program.
type account struct {
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
}

type provider struct {
	issuer string
	key    *ecdsa.PrivateKey

	mutex sync.Mutex
	user  account
	nonce string
}

func main() {
	address := flag.String("listen", "127.0.0.1:8090", "the listen address")

	flag.Parse()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}

	test := new(provider)
	test.issuer = "http://" + *address
	test.key = key

	keys := new(oidctest.Server)
	keys.PublicKeys = []oidctest.PublicKey{
		{PublicKey: key.Public(), KeyID: keyID, Algorithm: oidc.ES256},
	}
	keys.Algorithms = []string{oidc.ES256}
	keys.SetIssuer(test.issuer)

	mux := http.NewServeMux()
	mux.Handle("GET /", keys)
	mux.HandleFunc("GET /auth", test.authorize)
	mux.HandleFunc("POST /token", test.token)
	mux.HandleFunc("PUT /user", test.setUser)
	mux.HandleFunc("POST /token/program", test.program)

	server := new(http.Server)
	server.Addr = *address
	server.Handler = mux
	server.ReadHeaderTimeout = readTimeout

	log.Fatal(server.ListenAndServe())
}

// authorize sends the browser back at once.
func (p *provider) authorize(
	writer http.ResponseWriter, request *http.Request,
) {
	query := request.URL.Query()

	p.mutex.Lock()
	p.nonce = query.Get("nonce")
	p.mutex.Unlock()

	back := url.Values{"code": {"code"}, "state": {query.Get("state")}}
	http.Redirect(writer, request,
		callback+"?"+back.Encode(), http.StatusFound)
}

// token answers for the code and for a refresh token.
func (p *provider) token(writer http.ResponseWriter, request *http.Request) {
	client, _, _ := request.BasicAuth()

	p.mutex.Lock()
	claims := p.claims(p.user, client)
	claims["nonce"] = p.nonce
	p.mutex.Unlock()

	writer.Header().Set("Content-Type", "application/json")
	answer(writer, map[string]any{
		"access_token": "access", "token_type": "Bearer",
		"refresh_token": "refresh", "expires_in": tokenLife.Seconds(),
		"id_token": p.sign(claims),
	})
}

func (p *provider) setUser(writer http.ResponseWriter, request *http.Request) {
	user, ok := read(writer, request)
	if !ok {
		return
	}

	p.mutex.Lock()
	p.user = user
	p.mutex.Unlock()
}

func (p *provider) program(writer http.ResponseWriter, request *http.Request) {
	program, ok := read(writer, request)
	if ok {
		_, err := fmt.Fprint(writer, p.sign(p.claims(program, "csms-api")))
		if err != nil {
			log.Print(err)
		}
	}
}

func (p *provider) claims(who account, audience string) map[string]any {
	return map[string]any{
		"iss": p.issuer, "aud": audience, "sub": who.Name,
		"exp":                time.Now().Add(tokenLife).Unix(),
		"preferred_username": who.Name, "roles": who.Roles,
	}
}

func (p *provider) sign(claims map[string]any) string {
	text, err := json.Marshal(claims)
	if err != nil {
		return err.Error()
	}

	return oidctest.SignIDToken(p.key, keyID, oidc.ES256, string(text))
}

func read(writer http.ResponseWriter, request *http.Request) (account, bool) {
	var who account

	err := json.NewDecoder(request.Body).Decode(&who)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
	}

	return who, err == nil
}

func answer(writer http.ResponseWriter, value map[string]any) {
	err := json.NewEncoder(writer).Encode(value)
	if err != nil {
		log.Print(err)
	}
}
