// Package session turns what the stations report into charging sessions. A
// session is one transaction, in the same form for every OCPP version.
//
// A [Source] reads the events of one OCPP version, and a [Store] keeps the
// sessions. A [Follower] moves the events from one to the other. It saves each
// session together with the id of its event, so after a stop it goes on where
// it was, and counts nothing twice.
//
// The energy of a session is the difference of two readings of the energy
// register, [Facts].First and [Facts].Last, in Wh.
package session

import (
	"errors"
	"math"
	"strconv"
	"time"
)

// Protocol is the OCPP version that a session comes from. The transaction ids
// of two versions can be the same.
type Protocol string

// The protocols that have an adapter.
const (
	OCPP16  Protocol = "ocpp1.6"
	OCPP201 Protocol = "ocpp2.0.1"
)

// ErrRefused reports an update that the store can never take, such as one
// with a text that is not valid.
var ErrRefused = errors.New("the store refuses the session")

// Key names a session.
type Key struct {
	Protocol      Protocol
	StationID     string
	TransactionID string
}

// Facts is what the events told about a session. A field with its zero value
// is not known.
type Facts struct {
	StartedAt time.Time
	EndedAt   time.Time
	// First and Last are readings of the energy register, which only counts
	// up.
	First *Reading
	Last  *Reading
	// Token is the identifier that charges, as the station sent it.
	Token string
	// StopReason is the reason in the words of the OCPP version.
	StopReason string
	// EVSEID is not known in OCPP 1.6, which has connectors only.
	EVSEID      int32
	ConnectorID int32
}

// Reading is a value of the energy register.
type Reading struct {
	At        time.Time
	WattHours int64
}

// noEnergy stands beside false, for a value that is not known.
const noEnergy = 0

// Session is a charge that runs or has ended.
type Session struct {
	Facts

	Key

	// ID counts the sessions in the order in which the CSMS heard of them.
	ID int64
	// SiteID is where the station is now, or [user.NoSite].
	SiteID int64
}

// Energy returns the energy of the session so far, in Wh, and whether the
// station reported it.
func (s Session) Energy() (int64, bool) {
	if s.First == nil || s.Last == nil {
		return noEnergy, false
	}

	return s.Last.WattHours - s.First.WattHours, true
}

// Update is what one event adds to a session.
type Update struct {
	Facts

	Key

	// OnlyExisting ignores the update when there is no such session. In OCPP
	// 1.6 the engine gives a transaction its id at the start, so another id
	// is an error of the station.
	OnlyExisting bool
}

const (
	// floatBits is the size of the numbers that hold a reading.
	floatBits = 64
	// maxWattHours bounds a reading. No meter counts so far, and a float64
	// holds every whole number up to there.
	maxWattHours = 1e15
)

// WattHours returns the reading in text, times ten to the power of exponent,
// as whole Wh. It reports false for a text that is no reading.
func WattHours(text string, exponent int) (int64, bool) {
	value, err := strconv.ParseFloat(text, floatBits)
	value = math.Round(value * math.Pow10(exponent))

	// The comparison is false for NaN too.
	if err != nil || !(math.Abs(value) <= maxWattHours) {
		return noEnergy, false
	}

	return int64(value), true
}

// AddReading adds a reading to the first and the last one of the facts.
func (f *Facts) AddReading(reading Reading) {
	if f.First == nil || reading.At.Before(f.First.At) {
		f.First = &reading
	}

	if f.Last == nil || !reading.At.Before(f.Last.At) {
		f.Last = &reading
	}
}
