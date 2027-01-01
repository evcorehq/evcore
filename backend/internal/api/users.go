package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/evcorehq/evcore/backend/internal/password"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/user"
)

const searchFilter = "search"

type userJSON struct {
	userFieldsJSON

	CreatedAt time.Time `json:"createdAt"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	// KeycloakAdmin is always false. The contract promises it.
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

// userCall is a call that needs the users of EVCore.
type userCall func(
	request *http.Request, users *postgres.Accounts,
) (answer, error)

// withUsers answers with call when EVCore manages the users.
func (h *handler) withUsers(call userCall) http.Handler {
	return h.answer(func(request *http.Request) (answer, error) {
		if h.accounts == nil {
			return answer{}, fmt.Errorf(
				"%w: another provider signs the users in, so manage them "+
					"there", user.ErrConflict,
			)
		}

		return call(request, h.accounts)
	})
}

func (h *handler) listUsers(
	request *http.Request, users *postgres.Accounts,
) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	after, err := textOf(query, pageToken)
	if err != nil {
		return answer{}, err
	}

	search, err := textOf(query, searchFilter)
	if err != nil {
		return answer{}, err
	}

	accounts, err := users.List(request.Context(), search, after, size+more)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := h.roles.List(request.Context())
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	accounts, next := cut(accounts, size, func(last user.Account) string {
		return last.Name
	})

	return found(usersJSON{
		NextPageToken: next,
		Users: convert(accounts, func(account user.Account) userJSON {
			return newUser(account, roles)
		}),
	}), nil
}

func (h *handler) getUser(
	request *http.Request, users *postgres.Accounts,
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
	request *http.Request, users *postgres.Accounts,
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

	first := password.New()

	added, err := users.Create(ctx, profile, first)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	// Nobody can read the password again, so nothing may fail from here on.
	return created(createdUserJSON{
		Password: first, User: userOf(added, added.Roles),
	}, "/users/"+added.ID), nil
}

func (h *handler) replaceUser(
	request *http.Request, users *postgres.Accounts,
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

	err = users.Update(ctx, account.ID, profile)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	shown, err := h.userAt(ctx, users, account.ID)
	if err != nil {
		return answer{}, err
	}

	return found(shown), nil
}

func (h *handler) resetPassword(
	request *http.Request, users *postgres.Accounts,
) (answer, error) {
	account, err := h.changeable(request, users)
	if err != nil {
		return answer{}, err
	}

	next := password.New()

	err = users.SetPassword(
		request.Context(), account.ID, password.Hash(next), true,
	)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(passwordJSON{Password: next}), nil
}

func (h *handler) deleteUser(
	request *http.Request, users *postgres.Accounts,
) (answer, error) {
	account, err := h.changeable(request, users)
	if err != nil {
		return answer{}, err
	}

	err = users.Delete(request.Context(), account.ID)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return done(), nil
}

// changeable returns the user in the path when the caller may change them. A
// caller cannot change their own account, so there is always one who can manage
// the users, and cannot change a user with more rights, for example to sign in
// as them with a new password.
func (h *handler) changeable(
	request *http.Request, users *postgres.Accounts,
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

	roles, err := h.roles.List(ctx)
	if err != nil {
		return user.Account{}, err //nolint:wrapcheck // it says enough
	}

	return account, mayGive(caller, user.Held(roles, account.Roles))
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

	names, err := h.givable(ctx, fields.Roles)
	if err != nil {
		return user.Profile{}, err
	}

	return user.Profile{
		Name: "", Email: fields.Email, FirstName: fields.FirstName,
		LastName: fields.LastName, Roles: names, Enabled: *fields.Enabled,
	}, nil
}

// givable returns the names, in the order of the roles, when each one is a
// role that the caller may give.
func (h *handler) givable(
	ctx context.Context, names []string,
) ([]string, error) {
	roles, err := h.roles.List(ctx)
	if err != nil {
		return nil, err //nolint:wrapcheck // it says enough
	}

	wanted := user.Held(roles, names)
	known := namesOf(wanted)

	if unknown := without(names, known); len(unknown) > noNumber {
		return nil, fmt.Errorf(
			"%w: there are no roles %q", errBadRequest, unknown,
		)
	}

	return known, mayGive(callerOf(ctx), wanted)
}

// userAt returns a user as the API shows them.
func (h *handler) userAt(
	ctx context.Context, users *postgres.Accounts, accountID string,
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
	return userOf(from, namesOf(user.Held(roles, from.Roles)))
}

// userOf returns a user with the names of their roles.
func userOf(from user.Account, roles []string) userJSON {
	from.Roles = roles

	return userJSON{
		CreatedAt: from.CreatedAt.UTC(), ID: from.ID, Name: from.Name,
		userFieldsJSON: fieldsOf(from.Profile), KeycloakAdmin: false,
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
