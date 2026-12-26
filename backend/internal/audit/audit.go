// Package audit holds the record of who changed what.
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
