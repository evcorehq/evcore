package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/signin"
	"github.com/evcorehq/evcore/backend/internal/user"
)

// Users says who sends a request.
type Users interface {
	// User returns the user, or [signin.ErrSignedOut].
	User(request *http.Request) (user.User, error)
}

// me is the user in the JSON API.
type me struct {
	Name string    `json:"name"`
	Role user.Role `json:"role"`
	// UsersPage is where an admin manages the users. It is empty for the
	// other roles, and when this program does not know the page.
	UsersPage string `json:"usersPage"`
}

// newMe tells the page who is signed in: null when nobody is.
func newMe(users Users, usersPage string) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		writer.Header().Set(cacheControl, "no-store")

		found, err := users.User(request)

		switch {
		case errors.Is(err, signin.ErrSignedOut):
			writeJSON(writer, nil)
		case err != nil:
			writer.WriteHeader(http.StatusServiceUnavailable)
		default:
			answer := me{Name: found.Name, Role: found.Role, UsersPage: ""}
			if found.Role == user.RoleAdmin {
				answer.UsersPage = usersPage
			}

			writeJSON(writer, &answer)
		}
	})
}

// writeJSON answers with value. A browser that went away needs no answer.
func writeJSON(writer http.ResponseWriter, value *me) {
	writer.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(writer).Encode(value) //nolint:errchkjson // no reader
}
