// Package decider holds what the Deciders of every OCPP version share. The
// engine asks the Decider of its CSMS for each business answer: may this token
// charge.
//
// The packages ocpp16 and ocpp201 below this one have the Decider of each
// version. They read the tokens from a [Tokens], and give the request of a
// station for a certificate to a [Signer]. When the token table fails they
// answer [ErrStore], and the engine uses the answer that the specification
// gives for that case.
package decider

import (
	"context"
	"errors"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HeartbeatInterval is how often, in seconds, a station that says nothing else
// sends a Heartbeat.
const HeartbeatInterval = 60

// Tokens is the token table.
type Tokens interface {
	// Get returns the token with the ID, or [token.ErrNotFound].
	Get(ctx context.Context, id token.ID) (token.Token, error)
}

// Signer has the requests of the stations for a certificate signed.
type Signer interface {
	// SignCertificate accepts the request, in PEM. An error rejects it.
	SignCertificate(ctx context.Context, stationID, csr string) error
}

// NoSigner rejects every request: the CSMS has no certificate authority.
type NoSigner struct{}

// SignCertificate implements [Signer].
func (NoSigner) SignCertificate(context.Context, string, string) error {
	return errNoAuthority
}

// Clock returns the time now.
type Clock func() time.Time

var (
	// ErrStore is the answer for a token table that fails. The engine then
	// sends the fallback of the spec, so nobody guesses a status.
	ErrStore = status.Error(codes.Unavailable, "the token table failed")
	// ErrBadToken is the answer for an identifier that is no token ID.
	ErrBadToken = status.Error(codes.InvalidArgument, "not a token id")

	errNoAuthority = errors.New("the CSMS has no certificate authority")
)
