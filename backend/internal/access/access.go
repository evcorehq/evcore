// Package access says what the user who sends a request may do.
//
// The sign-in knows who the user is and the names of their roles. EVCore keeps
// what each role allows. A [Service] puts the two together, at each request,
// so a change of a role counts at once. The package signin has the [SignIn],
// and the package postgres has the [Roles].
package access

import (
	"context"
	"fmt"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// SignIn says who sends a request, and has the pages to sign in and out.
type SignIn interface {
	// User returns the user without permissions, or an error that is
	// [signin.ErrSignedOut] when nobody is signed in.
	User(request *http.Request) (user.User, error)
	Register(mux *http.ServeMux)
}

// Roles are the roles that EVCore knows.
type Roles interface {
	List(ctx context.Context) ([]user.Role, error)
}

// Service is a [SignIn] that also knows the permissions. Build it with [New].
type Service struct {
	SignIn

	roles Roles
}

// New returns a service that finds the permissions of a user in roles.
func New(signIn SignIn, roles Roles) *Service {
	return &Service{SignIn: signIn, roles: roles}
}

// User returns who sends the request, with their permissions. It reads the
// roles at each request, so a change of a role counts at once.
func (s *Service) User(request *http.Request) (user.User, error) {
	found, err := s.SignIn.User(request)
	if err != nil {
		return user.User{}, err //nolint:wrapcheck // it says enough
	}

	roles, err := s.roles.List(request.Context())
	if err != nil {
		return user.User{}, fmt.Errorf("find the permissions: %w", err)
	}

	found.Permissions = user.PermissionsOf(user.Held(roles, found.Roles))

	return found, nil
}
