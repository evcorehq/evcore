package session

import "github.com/evcorehq/evcore/backend/internal/user"

// Filter selects sessions.
type Filter struct {
	// Scope selects the sites where the stations are now.
	Scope user.Scope
	// StationID selects one station. Empty selects all.
	StationID string
	// Before selects the sessions with a smaller ID. 0 selects all.
	Before  int64
	Maximum int32
	// OnlyOpen selects the sessions without an end.
	OnlyOpen bool
}
