// Package testutil has a token table in memory and an OCPP engine, for the
// tests.
//
// [DialEngine] starts the engine with some stations, [NewKeycloak] starts a
// Keycloak with some users, and a [Table] holds one token of each kind.
// Nothing here needs Docker. The integration tests use a real PostgreSQL
// instead.
package testutil

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
)

// ErrDown is the error of a failing table.
var ErrDown = errors.New("table down")

// The tokens that every [Table] holds.
const (
	Accepted token.ID = "ACCEPTED"
	Blocked  token.ID = "BLOCKED"
	Expired  token.ID = "EXPIRED"
	Grouped  token.ID = "GROUPED"
	// LongGroup has a group of 21 characters, one too many for OCPP 1.6.
	LongGroup token.ID = "LONGGROUP"
)

// The groups of [Grouped] and [LongGroup].
const (
	Group     token.ID = "FLEET"
	GroupOf21 token.ID = "FLEET-OF-21-CHARACTER"
)

// Now returns the time of the tests.
func Now() time.Time {
	const noon = 1_798_200_000_000 // 25 December 2026, 12:00 UTC

	return time.UnixMilli(noon).UTC()
}

// Signer signs the requests of the stations that are not empty.
type Signer struct{}

// SignCertificate implements the Signer of the Deciders.
func (Signer) SignCertificate(_ context.Context, _, csr string) error {
	if csr == "" {
		return ErrDown
	}

	return nil
}

// Table is a token table.
type Table struct {
	// Down makes each call fail.
	Down bool
}

// Get returns one of the tokens of the package, or [token.ErrNotFound].
func (t Table) Get(
	_ context.Context, tokenID token.ID,
) (token.Token, error) {
	if t.Down {
		return token.Token{}, ErrDown
	}

	found := new(token.Token)
	found.ID = token.ID(strings.ToUpper(string(tokenID)))

	switch found.ID {
	case Accepted:
	case Blocked:
		found.Blocked = true
	case Expired:
		found.ExpiresAt = Now()
	case Grouped:
		found.GroupID = Group
	case LongGroup:
		found.GroupID = GroupOf21
	default:
		return token.Token{}, token.ErrNotFound
	}

	return *found, nil
}
