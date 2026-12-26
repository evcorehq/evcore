package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/evcorehq/evcore/backend/internal/keycloak"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const searchFilter = "search"

type userJSON struct {
	userFieldsJSON

	CreatedAt time.Time `json:"createdAt"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	// KeycloakAdmin is a user that only the console of Keycloak changes.
	KeycloakAdmin bool `json:"keycloakAdmin"`
}

type userFieldsJSON struct {
	// Enabled has no default, because a mistake would lock a user out.
	Enabled   *bool    `json:"enabled"`
	Email     string   `json:"email"`
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Roles     []string `json:"roles"`
}

type newUserJSON struct {
	userFieldsJSON

	Name string `json:"name"`
}

type usersJSON struct {
	NextPageToken string     `json:"nextPageToken"`
	Users         []userJSON `json:"users"`
}

type createdUserJSON struct {
	Password string   `json:"password"`
	User     userJSON `json:"user"`
}

type passwordJSON struct {
	Password string `json:"password"`
}

// userCall is a call that needs the users of Keycloak.
type userCall func(
	request *http.Request, users *keycloak.Directory,
) (answer, error)

// withUsers answers with call when EVCore manages the users.
func (h *handler) withUsers(call userCall) http.Handler {
	return h.answer(func(request *http.Request) (answer, error) {
		if h.directory == nil {
			return answer{}, fmt.Errorf(
				"%w: another provider signs the users in, so manage them "+
					"there", user.ErrConflict,
			)
		}

		return call(request, h.directory)
	})
}

func (h *handler) listUsers(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	first, err := idAfter(query)
	if err != nil {
		return answer{}, err
	}

	search, err := textOf(query, searchFilter)
	if err != nil {
		return answer{}, err
	}

	accounts, err := users.List(request.Context(), search, first, size+more)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := h.roles.List(request.Context())
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	// Keycloak counts the users, so the token is the number of the next one.
	accounts, next := cut(accounts, size, func(user.Account) string {
		return numberText(first + int64(size))
	})

	return found(usersJSON{
		NextPageToken: next,
		Users: convert(accounts, func(account user.Account) userJSON {
			return newUser(account, roles)
		}),
	}), nil
}

func (h *handler) getUser(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	shown, err := h.userAt(
		request.Context(), users, request.PathValue(idParameter),
	)
	if err != nil {
		return answer{}, err
	}

	return found(shown), nil
}

func (h *handler) createUser(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	var body newUserJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	ctx := request.Context()

	profile, err := h.profileOf(ctx, body.userFieldsJSON)
	if err != nil {
		return answer{}, err
	}

	profile.Name = body.Name

	added, err := users.Create(ctx, profile)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	// Nobody can read the password again, so nothing may fail from here on.
	return created(createdUserJSON{
		Password: added.Password,
		User: userJSON{
			CreatedAt: time.Now().UTC().Truncate(time.Millisecond),
			ID:        added.ID, Name: body.Name,
			userFieldsJSON: fieldsOf(profile), KeycloakAdmin: false,
		},
	}, "/users/"+added.ID), nil
}

func (h *handler) replaceUser(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	var body userFieldsJSON

	err := decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	ctx := request.Context()

	profile, err := h.profileOf(ctx, body)
	if err != nil {
		return answer{}, err
	}

	account, err := h.changeable(request, users)
	if err != nil {
		return answer{}, err
	}

	err = h.applyProfile(ctx, users, account, profile)

	// Also after a failure: a part of the change can be there.
	err = errors.Join(err, h.logins.Recheck(ctx, account.ID))
	if err != nil {
		return answer{}, err
	}

	shown, err := h.userAt(ctx, users, account.ID)
	if err != nil {
		return answer{}, err
	}

	return found(shown), nil
}

// applyProfile changes a user, and the roles of EVCore that the user has. It
// takes roles away before it gives new ones.
func (h *handler) applyProfile(
	ctx context.Context, users *keycloak.Directory, account user.Account,
	profile user.Profile,
) error {
	roles, err := h.roles.List(ctx)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	err = users.Update(ctx, account.ID, profile)
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	has := namesOf(user.Held(roles, account.Roles))

	err = users.RemoveRoles(ctx, account.ID, without(has, profile.Roles))
	if err != nil {
		return err //nolint:wrapcheck // it says enough
	}

	//nolint:wrapcheck // it says enough
	return users.AddRoles(ctx, account.ID, without(profile.Roles, has))
}

func (h *handler) resetPassword(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	account, err := h.changeable(request, users)
	if err != nil {
		return answer{}, err
	}

	// Keycloak ends the logins there, and this ends them here.
	password, err := users.SetPassword(request.Context(), account.ID)

	recheck := h.logins.Recheck(request.Context(), account.ID)
	if err != nil {
		return answer{}, errors.Join(err, recheck)
	}

	if recheck != nil {
		h.logger.WarnContext(request.Context(), "a login stays for minutes",
			errorOf(recheck))
	}

	return found(passwordJSON{Password: password}), nil
}

func (h *handler) deleteUser(
	request *http.Request, users *keycloak.Directory,
) (answer, error) {
	account, err := h.changeable(request, users)
	if err != nil {
		return answer{}, err
	}

	err = users.Delete(request.Context(), account.ID)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return done(), h.logins.Recheck(request.Context(), account.ID)
}

// changeable returns the user in the path when the caller may change them. A
// caller cannot change their own account, so there is always one who can manage
// the users, and cannot change a user with more rights, for example to sign in
// as them with a new password.
func (h *handler) changeable(
	request *http.Request, users *keycloak.Directory,
) (user.Account, error) {
	ctx := request.Context()
	caller, accountID := callerOf(ctx), request.PathValue(idParameter)

	if accountID == caller.Subject {
		return user.Account{}, fmt.Errorf(
			"%w: nobody can change their own account here", user.ErrForbidden,
		)
	}

	account, err := users.Get(ctx, accountID)
	if err != nil {
		return user.Account{}, err //nolint:wrapcheck // it says enough
	}

	if slices.Contains(account.Effective, user.RoleKeycloakAdmin) {
		return user.Account{}, fmt.Errorf(
			"%w: manage an administrator of Keycloak in its console",
			user.ErrConflict,
		)
	}

	roles, err := h.roles.List(ctx)
	if err != nil {
		return user.Account{}, err //nolint:wrapcheck // it says enough
	}

	return account, mayGive(caller, user.Held(roles, account.Effective))
}

// profileOf returns the fields when the caller may give each of the roles.
func (h *handler) profileOf(
	ctx context.Context, fields userFieldsJSON,
) (user.Profile, error) {
	if fields.Enabled == nil {
		return user.Profile{}, fmt.Errorf(
			"%w: enabled is missing", errBadRequest,
		)
	}

	roles, err := h.roles.List(ctx)
	if err != nil {
		return user.Profile{}, err //nolint:wrapcheck // it says enough
	}

	wanted := user.Held(roles, fields.Roles)
	names := namesOf(wanted)

	if unknown := without(fields.Roles, names); len(unknown) > noNumber {
		return user.Profile{}, fmt.Errorf(
			"%w: there are no roles %q", errBadRequest, unknown,
		)
	}

	return user.Profile{
		Name: "", Email: fields.Email, FirstName: fields.FirstName,
		LastName: fields.LastName, Roles: names, Enabled: *fields.Enabled,
	}, mayGive(callerOf(ctx), wanted)
}

// userAt returns a user as the API shows them.
func (h *handler) userAt(
	ctx context.Context, users *keycloak.Directory, accountID string,
) (userJSON, error) {
	account, err := users.Get(ctx, accountID)
	if err != nil {
		return userJSON{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := h.roles.List(ctx)
	if err != nil {
		return userJSON{}, err //nolint:wrapcheck // it says enough
	}

	return newUser(account, roles), nil
}

func newUser(from user.Account, roles []user.Role) userJSON {
	keycloakAdmin := slices.Contains(from.Roles, user.RoleKeycloakAdmin)
	from.Roles = namesOf(user.Held(roles, from.Roles))

	return userJSON{
		CreatedAt: from.CreatedAt.UTC(), ID: from.ID, Name: from.Name,
		userFieldsJSON: fieldsOf(from.Profile), KeycloakAdmin: keycloakAdmin,
	}
}

func fieldsOf(from user.Profile) userFieldsJSON {
	return userFieldsJSON{
		Enabled: &from.Enabled, Email: from.Email, FirstName: from.FirstName,
		LastName: from.LastName, Roles: from.Roles,
	}
}

// without returns the names that are not in others.
func without(names, others []string) []string {
	return slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.Contains(others, name)
	})
}
