// Package keycloak manages the users of EVCore in the Keycloak of the package.
// It signs in as the program csms, which may manage users and roles, but is no
// administrator of Keycloak.
//
// Keycloak keeps the users, their passwords and the names of their roles.
// EVCore keeps what each role allows, in the package user. A [Directory]
// therefore creates a role in Keycloak without its permissions.
package keycloak

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"time"

	"github.com/evcorehq/evcore/backend/internal/user"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	// callTimeout bounds each call to Keycloak.
	callTimeout = 10 * time.Second
	// adminScope lets an access token open the administration of the realm.
	adminScope = "kc-admin-api"

	decimal = 10

	usersPath = "/users"
	rolesPath = "/roles"
	// mappingsPath has the roles of the realm that a user has.
	mappingsPath = "/role-mappings/realm"
)

// Directory is the users of a realm. Build it with [New]. It is safe for
// concurrent use. Its errors are the ones of package user when the caller can
// do something about them.
type Directory struct {
	client *http.Client
	// realm is the address of the administration of the realm.
	realm string
}

// New returns the users of the realm evcore in the Keycloak at address, such as
// http://127.0.0.1:8083/auth. The client needs a service account.
func New(address, clientID, clientSecret string) *Directory {
	const realm = "/realms/evcore"

	config := new(clientcredentials.Config)
	config.ClientID = clientID
	config.ClientSecret = clientSecret
	config.TokenURL = address + realm + "/protocol/openid-connect/token"
	config.Scopes = []string{adminScope}

	client := config.Client(context.Background())
	client.Timeout = callTimeout

	return &Directory{client: client, realm: address + "/admin" + realm}
}

// accountJSON is a user in Keycloak.
type accountJSON struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	// Program is the client of a service account, which is no person.
	Program   string `json:"serviceAccountClientId"`
	CreatedAt int64  `json:"createdTimestamp"`
	Enabled   bool   `json:"enabled"`
}

// credentialJSON is a password that the user has to change.
type credentialJSON struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Temporary bool   `json:"temporary"`
}

// newPassword returns a random password. It meets the policy of the realm.
func newPassword() credentialJSON {
	return credentialJSON{
		Type: "password", Value: rand.Text(), Temporary: true,
	}
}

// List returns at most maximum users, ordered by their names, after the first
// ones. With search, it returns only the ones that have it in a name or in the
// email address.
func (d *Directory) List(
	ctx context.Context, search string, first int64, maximum int32,
) ([]user.Account, error) {
	query := url.Values{}
	query.Set("first", strconv.FormatInt(first, decimal))
	query.Set("max", strconv.Itoa(int(maximum)))

	if search != "" {
		query.Set("search", "*"+search+"*")
	}

	var found []accountJSON

	_, err := d.call(
		ctx, http.MethodGet, usersPath+"?"+query.Encode(), nil, &found,
	)
	if err != nil {
		return nil, err
	}

	accounts := make([]user.Account, len(found))

	for index, one := range found {
		accounts[index] = one.account()

		accounts[index].Roles, err = d.rolesAt(ctx, one.ID, mappingsPath)
		if err != nil {
			return nil, err
		}
	}

	return accounts, nil
}

// Get returns the user with the ID, or [user.ErrNotFound].
func (d *Directory) Get(
	ctx context.Context, accountID string,
) (user.Account, error) {
	var found accountJSON

	_, err := d.call(ctx, http.MethodGet, pathOf(accountID), nil, &found)
	if err != nil {
		return user.Account{}, err
	}

	if found.Program != "" {
		return user.Account{}, user.ErrNotFound
	}

	account := found.account()

	account.Roles, err = d.rolesAt(ctx, accountID, mappingsPath)
	if err != nil {
		return user.Account{}, err
	}

	account.Effective, err = d.rolesAt(
		ctx, accountID, mappingsPath+"/composite",
	)

	return account, err
}

// Created is a new user.
type Created struct {
	ID string
	// Password is the first one. Nobody can read it again.
	Password string
}

// Create adds a user with the roles in profile.
func (d *Directory) Create(
	ctx context.Context, profile user.Profile,
) (Created, error) {
	password := newPassword()

	header, err := d.call(ctx, http.MethodPost, usersPath, map[string]any{
		"username": profile.Name, "email": profile.Email,
		"firstName": profile.FirstName, "lastName": profile.LastName,
		"enabled":     profile.Enabled,
		"credentials": []credentialJSON{password},
	}, nil)
	if err != nil {
		return Created{}, err
	}

	accountID := path.Base(header.Get("Location"))

	err = d.AddRoles(ctx, accountID, profile.Roles)
	if err != nil {
		// Nobody knows the password, so the user would be of no use.
		return Created{}, errors.Join(
			err, d.Delete(context.WithoutCancel(ctx), accountID),
		)
	}

	return Created{ID: accountID, Password: password.Value}, nil
}

// Update changes a user. It leaves the name and the roles as they are.
func (d *Directory) Update(
	ctx context.Context, accountID string, profile user.Profile,
) error {
	// Keycloak deletes the attributes that are not in the request.
	all := map[string]any{}

	_, err := d.call(ctx, http.MethodGet, pathOf(accountID), nil, &all)
	if err != nil {
		return err
	}

	all["email"] = profile.Email
	all["firstName"] = profile.FirstName
	all["lastName"] = profile.LastName
	all["enabled"] = profile.Enabled

	_, err = d.call(ctx, http.MethodPut, pathOf(accountID), all, nil)

	return err
}

// SetPassword gives a user a new password and returns it. The user has to
// change it at the next sign-in. It signs the user out everywhere.
func (d *Directory) SetPassword(
	ctx context.Context, accountID string,
) (string, error) {
	_, err := d.call(
		ctx, http.MethodPost, pathOf(accountID)+"/logout", nil, nil,
	)
	if err != nil {
		return "", err
	}

	password := newPassword()

	_, err = d.call(
		ctx, http.MethodPut, pathOf(accountID)+"/reset-password", password,
		nil,
	)
	if err != nil {
		return "", err
	}

	return password.Value, nil
}

// Delete removes a user.
func (d *Directory) Delete(ctx context.Context, accountID string) error {
	_, err := d.call(ctx, http.MethodDelete, pathOf(accountID), nil, nil)

	return err
}

func pathOf(accountID string) string {
	return usersPath + "/" + url.PathEscape(accountID)
}

func (a accountJSON) account() user.Account {
	return user.Account{
		CreatedAt: time.UnixMilli(a.CreatedAt), ID: a.ID,
		Profile: user.Profile{
			Name: a.Username, Email: a.Email, FirstName: a.FirstName,
			LastName: a.LastName, Roles: nil, Enabled: a.Enabled,
		},
		Effective: nil,
	}
}
