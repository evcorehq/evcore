// Package token holds the tokens that drivers present to charge: idTag in OCPP
// 1.6, idToken in OCPP 2.0.1 and 2.1.
//
// [NewID] checks the identifier, and [Token.Status] says whether the token may
// charge. The packages of the Deciders turn the status into the answer of each
// OCPP version. The package postgres stores the tokens.
package token

import (
	"errors"
	"fmt"
	"time"
)

// maxIDLength is the longest idToken of the versions: identifierString[0..255]
// in OCPP 2.1 (Part 2, IdTokenType). The engine enforces the shorter limits of
// OCPP 1.6 and 2.0.1.
const maxIDLength = 255

// The printable ASCII characters, the only ones an [ID] may hold.
const (
	firstPrintable = ' '
	lastPrintable  = '~'
)

var (
	// ErrInvalidID reports a text that cannot be an [ID].
	ErrInvalidID = errors.New("invalid token id")
	// ErrNotFound reports that no token has the given [ID].
	ErrNotFound = errors.New("token not found")
)

// ID identifies a token. It is case insensitive (OCPP 1.6 section 7.28,
// OCPP 2.0.1 Part 2, IdTokenType).
type ID string

// NewID returns text as an ID: 1 to 255 printable ASCII characters. For any
// other text it returns [ErrInvalidID].
func NewID(text string) (ID, error) {
	if text == "" || len(text) > maxIDLength {
		return "", fmt.Errorf(
			"%w: it has %d characters, and needs 1 to %d",
			ErrInvalidID, len(text), maxIDLength,
		)
	}

	const first = 1 // the operator counts characters from 1

	for index := range len(text) {
		if text[index] < firstPrintable || text[index] > lastPrintable {
			return "", fmt.Errorf(
				"%w: character %d is not printable ASCII",
				ErrInvalidID, first+index,
			)
		}
	}

	return ID(text), nil
}

// Status says whether a token may charge.
type Status string

// The statuses of a token.
const (
	StatusAccepted Status = "Accepted"
	StatusBlocked  Status = "Blocked"
	StatusExpired  Status = "Expired"
)

// Token is what the operator knows about a token.
type Token struct {
	// ExpiresAt is the moment from which the token may not charge. The zero
	// time means that it never expires.
	ExpiresAt time.Time
	// ID is the identifier that the driver presents.
	ID ID
	// GroupID is the group of the token: parentIdTag in OCPP 1.6,
	// groupIdToken in OCPP 2.x. A token can stop a transaction of its group.
	// Empty means no group.
	GroupID ID
	// Holder names who has the token, for the operator only.
	Holder string
	// Blocked says that the operator blocked the token.
	Blocked bool
}

// Status returns whether the token may charge at now. A block counts before
// the expiry.
func (t Token) Status(now time.Time) Status {
	switch {
	case t.Blocked:
		return StatusBlocked
	case !t.ExpiresAt.IsZero() && !now.Before(t.ExpiresAt):
		return StatusExpired
	default:
		return StatusAccepted
	}
}
