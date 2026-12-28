// Package site holds the places where the stations are.
//
// A [Site] has the fields that OCPI needs of a location: a full address, the
// coordinates and the time zone. [Site.Validate] checks them, so that a site
// can later go to a roaming partner as it is.
package site

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"time"
)

// maxText is the longest name, address, postal code or city.
const maxText = 255

// The largest latitude and longitude, in degrees.
const (
	maxLatitude  = 90
	maxLongitude = 180
)

var (
	// ErrNotFound reports that no site has the given id.
	ErrNotFound = errors.New("site not found")
	// ErrInvalid reports a site that breaks a rule.
	ErrInvalid = errors.New("invalid site")
)

// alpha3 is the form of a country in ISO 3166-1 alpha-3, as OCPI needs it.
var alpha3 = regexp.MustCompile(`^[A-Z]{3}$`)

// Site is a place with stations. It has what OCPI needs of a location.
type Site struct {
	Name       string
	Address    string
	PostalCode string
	City       string
	// Country is in ISO 3166-1 alpha-3, such as ESP.
	Country string
	// TimeZone is a name of the IANA time zone database, such as
	// Europe/Madrid.
	TimeZone  string
	ID        int64
	Latitude  float64
	Longitude float64
}

// Validate returns an [ErrInvalid] that names the first wrong field. The
// postal code is optional.
func (s Site) Validate() error {
	for _, field := range []struct {
		name, text string
		optional   bool
	}{
		{name: "name", text: s.Name, optional: false},
		{name: "address", text: s.Address, optional: false},
		{name: "postalCode", text: s.PostalCode, optional: true},
		{name: "city", text: s.City, optional: false},
	} {
		if (field.text == "" && !field.optional) || len(field.text) > maxText {
			return fmt.Errorf("%w: %s needs 1 to %d bytes",
				ErrInvalid, field.name, maxText)
		}
	}

	if !alpha3.MatchString(s.Country) {
		return fmt.Errorf(
			"%w: country needs three capital letters, such as ESP", ErrInvalid,
		)
	}

	return s.validatePlace()
}

// validatePlace checks where on Earth the site is.
func (s Site) validatePlace() error {
	// Written so that a value that is not a number is refused too.
	if !(math.Abs(s.Latitude) <= maxLatitude) ||
		!(math.Abs(s.Longitude) <= maxLongitude) {
		return fmt.Errorf("%w: the coordinates are not on Earth", ErrInvalid)
	}

	_, err := time.LoadLocation(s.TimeZone)
	if err != nil || s.TimeZone == "" || s.TimeZone == "Local" {
		return fmt.Errorf(
			"%w: timeZone needs a name such as Europe/Madrid", ErrInvalid,
		)
	}

	return nil
}
