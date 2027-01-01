package signin

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/evcorehq/evcore/backend/internal/user"
	"golang.org/x/oauth2"
)

const (
	// providerTimeout bounds each call to the provider.
	providerTimeout = 10 * time.Second
	// confirmTime is how long a login is good before the provider confirms it
	// again. The tokens of some providers are good for a day.
	confirmTime = 5 * time.Minute
	// defaultScopes give the claims of a user.
	defaultScopes = oidc.ScopeOpenID + " profile"
)

var (
	errNoProvider   = errors.New("no provider signs the users in")
	errNoIDToken    = errors.New("the provider sent no ID token")
	errWrongNonce   = errors.New("the ID token is for another sign-in")
	errOtherSubject = errors.New("the ID token is for another user")
	errIsIDToken    = errors.New("an ID token does not open the API")
	errRoles        = errors.New("the claim has no list and no object of roles")
)

// provider is the OpenID Connect provider. It reads the settings of the
// provider at the first use, because the CSMS can start before it.
type provider struct {
	client *http.Client
	found  *endpoints
	now    func() time.Time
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

func newProvider(config Config, now func() time.Time) *provider {
	client := new(http.Client)
	client.Timeout = providerTimeout

	if config.ProviderAddress != "" {
		client.Transport = nearby{
			issuer: origin(config.Issuer), address: config.ProviderAddress,
		}
	}

	return &provider{
		client: client, found: nil, now: now, config: config,
		lock: sync.Mutex{},
	}
}

// nearby reaches a provider on this host. The provider answers as if the
// request came through its public address, which this host may not reach.
type nearby struct{ issuer, address string }

// origin is the part of an address before the path. A provider can have some
// of its pages outside the path of the issuer.
func origin(address string) string {
	scheme, rest, _ := strings.Cut(address, "://")
	host, _, _ := strings.Cut(rest, home)

	return scheme + "://" + host
}

// RoundTrip sends a request for the host of the issuer to the address.
func (n nearby) RoundTrip(request *http.Request) (*http.Response, error) {
	if origin(request.URL.String()) == n.issuer {
		request = request.Clone(request.Context())
		request.Host = request.URL.Host
		request.URL.Scheme, request.URL.Host = "http", n.address
	}

	//nolint:wrapcheck // the caller gets the error of the standard library
	return http.DefaultTransport.RoundTrip(request)
}

// endpoints returns what the provider says about itself.
func (p *provider) endpoints(ctx context.Context) (*endpoints, error) {
	p.lock.Lock()
	defer p.lock.Unlock()

	if p.found != nil {
		return p.found, nil
	}

	if p.config.Issuer == "" {
		return nil, errNoProvider
	}

	// The provider keeps this context, to read new signing keys later.
	ctx = p.context(context.WithoutCancel(ctx))

	discovered, err := oidc.NewProvider(ctx, p.config.Issuer)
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
	found.oauth.Scopes = strings.Fields(
		cmp.Or(p.config.Scopes, defaultScopes),
	)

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

	login, nonce, err := p.read(ctx, found, tokens)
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

	if isRefusal(err) {
		return Login{}, ErrSignedOut
	}

	if err != nil {
		return Login{}, fmt.Errorf("refresh the login: %w", err)
	}

	return p.confirm(ctx, found, login, tokens)
}

// isRefusal reports whether err is the answer of a provider that no longer
// accepts the user. The standard has invalid_grant for it (RFC 6749, section
// 5.2), and Zitadel says invalid_request about a user that an admin disabled.
func isRefusal(err error) bool {
	answer, ok := errors.AsType[*oauth2.RetrieveError](err)

	return ok && (answer.ErrorCode == "invalid_grant" ||
		answer.ErrorCode == "invalid_request")
}

// confirm returns login with what the provider says about its user now.
func (p *provider) confirm(
	ctx context.Context, found *endpoints, login Login, tokens *oauth2.Token,
) (Login, error) {
	// The standard lets a provider leave the ID token out here.
	if tokens.Extra(idTokenField) == nil {
		login.RefreshToken = tokens.RefreshToken
		login.CheckedUntil = p.checkedUntil(tokens)

		return login, nil
	}

	renewed, _, err := p.read(ctx, found, tokens)
	if err != nil {
		return Login{}, err
	}

	if renewed.User.Subject != login.User.Subject {
		return Login{}, errOtherSubject
	}

	return renewed, nil
}

// checkedUntil returns when the provider has to confirm the user again. Without
// a refresh token it cannot, so the login is as good as its token.
func (p *provider) checkedUntil(tokens *oauth2.Token) time.Time {
	limit := p.now().Add(confirmTime)
	if tokens.RefreshToken == "" ||
		(!tokens.Expiry.IsZero() && tokens.Expiry.Before(limit)) {
		return tokens.Expiry
	}

	return limit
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

	// An ID token names the program that it is for in its audience (OpenID
	// Connect Core, section 2). Some providers give it the audience of the API
	// too. The other two claims are only in the ID tokens of any program.
	if slices.Contains(checked.Audience, p.config.ClientID) ||
		checked.Nonce != "" || checked.AccessTokenHash != "" {
		return user.User{}, fmt.Errorf("%w: %w", ErrSignedOut, errIsIDToken)
	}

	return p.userOf(checked)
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
func (p *provider) read(
	ctx context.Context, from *endpoints, tokens *oauth2.Token,
) (Login, string, error) {
	text, ok := tokens.Extra(idTokenField).(string)
	if !ok {
		return Login{}, "", errNoIDToken
	}

	idToken, err := from.verifier.Verify(ctx, text)
	if err != nil {
		return Login{}, "", fmt.Errorf("check the ID token: %w", err)
	}

	found, err := p.userOf(idToken)
	if err != nil {
		return Login{}, "", err
	}

	return Login{
		CheckedUntil: p.checkedUntil(tokens),
		User:         found,
		RefreshToken: tokens.RefreshToken,
		IDToken:      text,
	}, idToken.Nonce, nil
}

// userOf returns the user of a token that is checked.
func (p *provider) userOf(checked *oidc.IDToken) (user.User, error) {
	//nolint:tagliatelle // the name in the standard
	var named struct {
		Name string `json:"preferred_username"`
	}

	var claims map[string]json.RawMessage

	err := errors.Join(checked.Claims(&named), checked.Claims(&claims))
	if err != nil {
		return user.User{}, fmt.Errorf("read the token: %w", err)
	}

	roles, err := p.rolesIn(claims)
	if err != nil {
		return user.User{}, err
	}

	return user.User{
		Subject: checked.Subject,
		Name:    cmp.Or(named.Name, checked.Subject),
		Roles:   roles,
		Granted: nil,
	}, nil
}

// The claims with the roles when no setting names one.
const (
	defaultRolesClaim = "roles"
	// realmClaim is where Keycloak puts the roles in an access token.
	realmClaim = "realm_access"
)

// rolesIn returns the names of the roles in the claims of a token.
func (p *provider) rolesIn(
	claims map[string]json.RawMessage,
) ([]string, error) {
	if p.config.RolesClaim != "" {
		return readRoles(p.config.RolesClaim, claims[p.config.RolesClaim])
	}

	roles, err := readRoles(defaultRolesClaim, claims[defaultRolesClaim])
	if err != nil || claims[realmClaim] == nil {
		return roles, err
	}

	var realm struct {
		Roles []string `json:"roles"`
	}

	err = json.Unmarshal(claims[realmClaim], &realm)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", errRoles, realmClaim, err)
	}

	return append(roles, realm.Roles...), nil
}

// readRoles returns the roles in a claim: the items of a list, or the names in
// an object, which is what Zitadel sends. A token without the claim has none.
func readRoles(name string, claim json.RawMessage) ([]string, error) {
	if claim == nil {
		return nil, nil
	}

	var list []string

	err := json.Unmarshal(claim, &list)
	if err == nil {
		return list, nil
	}

	var object map[string]json.RawMessage

	err = json.Unmarshal(claim, &object)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: %w", errRoles, name, err)
	}

	return slices.Sorted(maps.Keys(object)), nil
}
