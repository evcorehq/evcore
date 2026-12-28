// Package audit holds the record of who changed what.
//
// The API writes an [Entry] before it runs a [Change], and adds the status of
// the answer after it. An entry with status 0 thus has no known end: the
// CSMS still works on the change, or it stopped before it could write the
// status. The change itself can be complete. The package postgres stores the
// entries.
package audit

import (
	"time"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// Change is what a user asked for.
type Change struct {
	// Operation is the name in the API contract, such as createStation.
	Operation string
	// Target is the path of what changed, such as /stations/CP001.
	Target string
	User   user.User
}

// Entry is a change in the record.
type Entry struct {
	Change

	At time.Time
	ID int64
	// Status is the HTTP status of the answer, or 0 when the CSMS did not
	// answer yet, or stopped before it.
	Status int
}
