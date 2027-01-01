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

// me says who uses the page.
type me struct {
	// User is null when nobody is signed in.
	User *signedIn `json:"user"`
	// ManagesUsers is false when another provider signs the users in.
	ManagesUsers bool `json:"managesUsers"`
}

type signedIn struct {
	Name   string  `json:"name"`
	Grants []grant `json:"grants"`
}

// grant is what one role allows, and where.
type grant struct {
	Permissions user.Permissions `json:"permissions"`
	Sites       []int64          `json:"sites"`
	EverySite   bool             `json:"everySite"`
}

func grantsOf(roles []user.Role) []grant {
	grants := make([]grant, len(roles))
	for index, role := range roles {
		grants[index] = grant{
			Permissions: role.Permissions, EverySite: role.Scope.Every,
			// An empty list in JSON, not null.
			Sites: append([]int64{}, role.Scope.Sites...),
		}
	}

	return grants
}

// newMe tells the page who is signed in.
func newMe(users Users, managesUsers bool) http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		writer.Header().Set(cacheControl, "no-store")

		answer := me{User: nil, ManagesUsers: managesUsers}
		found, err := users.User(request)

		if err != nil && !errors.Is(err, signin.ErrSignedOut) {
			writer.WriteHeader(http.StatusServiceUnavailable)

			return
		}

		if err == nil {
			answer.User = &signedIn{
				Name: found.Name, Grants: grantsOf(found.Granted),
			}
		}

		writer.Header().Set("Content-Type", "application/json")

		_ = json.NewEncoder(writer).Encode(answer)
	})
}
