// Package certificate gives the stations their certificates, for the OCPP
// security profile 3. The authority that signs them is the one of the package
// ([Create]), or one of the operator.
//
// A station asks for its certificate itself (OCPP 1.6 Security Whitepaper and
// OCPP 2.0.1 Part 2, use cases A02 and A03). The [Issuer] checks the request
// and answers it, and asks each station for a new request before its
// certificate ends.
package certificate

import (
	"context"
	"time"
)

// certificateBlock is the PEM type of a certificate.
const certificateBlock = "CERTIFICATE"

// Protocol is the subprotocol of an OCPP version.
type Protocol string

// The versions with stations that ask for a certificate.
const (
	OCPP16  Protocol = "ocpp1.6"
	OCPP201 Protocol = "ocpp2.0.1"
)

// Certificate is what the CSMS keeps of a certificate that a station accepted.
type Certificate struct {
	ExpiresAt time.Time
	StationID string
	Protocol  Protocol
}

// Store keeps the last certificate of each station.
type Store interface {
	// Set stores the certificate in place of the last one of its station.
	Set(ctx context.Context, issued Certificate) error
	// EndingBefore returns the certificates that end before a moment.
	EndingBefore(ctx context.Context, moment time.Time) ([]Certificate, error)
}
