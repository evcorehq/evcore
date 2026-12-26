package signin

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/evcorehq/evcore/backend/internal/user"
	"golang.org/x/oauth2"
)

// providerTimeout bounds each call to the provider.
const providerTimeout = 10 * time.Second

var (
	errNoIDToken    = errors.New("the provider sent no ID token")
	errWrongNonce   = errors.New("the ID token is for another sign-in")
	errOtherSubject = errors.New("the ID token is for another user")
)

// provider is the OpenID Connect provider. It reads the settings of the
// provider at the first use, because the CSMS can start before it.
type provider struct {
	client *http.Client
	found  *endpoints
	config Config
	lock   sync.Mutex
}

// endpoints is what the provider says about itself.
type endpoints struct {
	verifier *oidc.IDTokenVerifier
	// access checks the access tokens for the API.
	access *oidc.IDTokenVerifier
	oauth  oauth2.Config
	// signOutURL is empty when the provider has no page to sign out.
	signOutURL string
}

func newProvider(config Config) *provider {
	client := new(http.Client)
	client.Timeout = providerTimeout

	return &provider{
		client: client, found: nil, config: config, lock: sync.Mutex{},
	}
}

// endpoints returns what the provider says about itself.
func (p *provider) endpoints(ctx context.Context) (*endpoints, error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if p.found != nil {
		return p.found, nil
	}

	// The provider keeps this context, to read new signing keys later.
	ctx = p.context(context.WithoutCancel(ctx))
	if p.config.DiscoveryURL != p.config.Issuer {
		ctx = oidc.InsecureIssuerURLContext(ctx, p.config.Issuer)
	}

	discovered, err := oidc.NewProvider(ctx, p.config.DiscoveryURL)
	if err != nil {
		return nil, fmt.Errorf("find the provider: %w", err)
	}

	//nolint:tagliatelle // the name in the standard
	var claims struct {
		SignOutURL string `json:"end_session_endpoint"`
	}

	err = discovered.Claims(&claims)
	if err != nil {
		return nil, fmt.Errorf("read the settings of the provider: %w", err)
	}

	found := new(endpoints)
	found.signOutURL = claims.SignOutURL
	found.oauth.ClientID = p.config.ClientID
	found.oauth.ClientSecret = p.config.ClientSecret
	found.oauth.Endpoint = discovered.Endpoint()
	found.oauth.RedirectURL = p.config.PublicURL + callbackPath
	found.oauth.Scopes = []string{oidc.ScopeOpenID, "profile"}

	verify := new(oidc.Config)
	verify.ClientID = p.config.ClientID
	found.verifier = discovered.Verifier(verify)

	verifyAccess := new(oidc.Config)
	verifyAccess.ClientID = p.config.APIAudience
	found.access = discovered.Verifier(verifyAccess)
	p.found = found

	return found, nil
}

// exchange returns the login for the code that the provider gave the browser.
func (p *provider) exchange(
	ctx context.Context, code string, attempt attempt,
) (Login, error) {
	found, err := p.endpoints(ctx)
	if err != nil {
		return Login{}, err
	}

	ctx = p.context(ctx)

	tokens, err := found.oauth.Exchange(
		ctx, code, oauth2.VerifierOption(attempt.Verifier),
	)
	if err != nil {
		return Login{}, fmt.Errorf("exchange the code: %w", err)
	}

	login, nonce, err := found.read(ctx, tokens)
	if err != nil {
		return Login{}, err
	}

	if nonce != attempt.Nonce {
		return Login{}, errWrongNonce
	}

	return login, nil
}

// renew asks the provider to confirm the user of login. It returns
// [ErrSignedOut] when the provider refuses.
func (p *provider) renew(ctx context.Context, login Login) (Login, error) {
	if login.RefreshToken == "" {
		return Login{}, ErrSignedOut
	}

	found, err := p.endpoints(ctx)
	if err != nil {
		return Login{}, err
	}

	ctx = p.context(ctx)
	old := new(oauth2.Token)
	old.RefreshToken = login.RefreshToken

	tokens, err := found.oauth.TokenSource(ctx, old).Token()

	refused, ok := errors.AsType[*oauth2.RetrieveError](err)
	if ok && refused.ErrorCode == "invalid_grant" {
		return Login{}, ErrSignedOut
	}

	if err != nil {
		return Login{}, fmt.Errorf("refresh the login: %w", err)
	}

	return found.confirm(ctx, login, tokens)
}

// confirm returns login with what the provider says about its user now.
func (e *endpoints) confirm(
	ctx context.Context, login Login, tokens *oauth2.Token,
) (Login, error) {
	// The standard lets a provider leave the ID token out here.
	if tokens.Extra(idTokenField) == nil {
		login.RefreshToken = tokens.RefreshToken
		login.CheckedUntil = tokens.Expiry

		return login, nil
	}

	renewed, _, err := e.read(ctx, tokens)
	if err != nil {
		return Login{}, err
	}

	if renewed.User.Subject != login.User.Subject {
		return Login{}, errOtherSubject
	}

	return renewed, nil
}

// bearer returns the user of an access token for the API. It returns
// [ErrSignedOut] with the reason when the token is not valid.
func (p *provider) bearer(
	ctx context.Context, accessToken string,
) (user.User, error) {
	found, err := p.endpoints(ctx)
	if err != nil {
		return user.User{}, err
	}

	// The check is the one of an ID token: the signature, the issuer, the
	// audience and the expiry.
	checked, err := found.access.Verify(p.context(ctx), accessToken)
	if err != nil {
		return user.User{}, fmt.Errorf("%w: %w", ErrSignedOut, err)
	}

	return userOf(checked)
}

// signOutURL returns the page of the provider that signs the user out, or an
// empty text when it has none.
func (p *provider) signOutURL(
	ctx context.Context, login Login,
) (string, error) {
	found, err := p.endpoints(ctx)
	if err != nil || found.signOutURL == "" {
		return "", err
	}

	return addQuery(found.signOutURL, map[string]string{
		"client_id":                p.config.ClientID,
		"id_token_hint":            login.IDToken,
		"post_logout_redirect_uri": p.config.PublicURL + signedOutPath,
	})
}

// context returns ctx with the HTTP client for the libraries.
func (p *provider) context(ctx context.Context) context.Context {
	return oidc.ClientContext(ctx, p.client)
}

// idTokenField is the name of the ID token in the answer of the provider.
const idTokenField = "id_token"

// read checks the ID token in tokens, and returns its login and its nonce.
func (e *endpoints) read(
	ctx context.Context, tokens *oauth2.Token,
) (Login, string, error) {
	text, ok := tokens.Extra(idTokenField).(string)
	if !ok {
		return Login{}, "", errNoIDToken
	}

	idToken, err := e.verifier.Verify(ctx, text)
	if err != nil {
		return Login{}, "", fmt.Errorf("check the ID token: %w", err)
	}

	found, err := userOf(idToken)
	if err != nil {
		return Login{}, "", err
	}

	return Login{
		CheckedUntil: tokens.Expiry,
		User:         found,
		RefreshToken: tokens.RefreshToken,
		IDToken:      text,
	}, idToken.Nonce, nil
}

// userOf returns the user of a token that is checked. The roles are in the
// claim roles, or in realm_access, where Keycloak puts them in access tokens.
func userOf(checked *oidc.IDToken) (user.User, error) {
	type rolesClaim struct {
		Roles []string `json:"roles"`
	}

	//nolint:tagliatelle // the names in the standard and in Keycloak
	var claims struct {
		rolesClaim

		Name  string     `json:"preferred_username"`
		Realm rolesClaim `json:"realm_access"`
	}

	err := checked.Claims(&claims)
	if err != nil {
		return user.User{}, fmt.Errorf("read the token: %w", err)
	}

	return user.User{
		Subject:     checked.Subject,
		Name:        cmp.Or(claims.Name, checked.Subject),
		Roles:       slices.Concat(claims.Roles, claims.Realm.Roles),
		Permissions: nil,
	}, nil
}
