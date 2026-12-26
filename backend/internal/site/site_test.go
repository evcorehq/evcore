//go:build !functional && !integration

package site_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/site"
)

// noID is the ID of a site that is not stored.
const noID = 0

func depot() site.Site {
	const latitude, longitude = 40.4, -3.7

	return site.Site{
		Name: "Depot", Address: "Calle Mayor 1", PostalCode: "", City: "Madrid",
		Country: "ESP", TimeZone: "Europe/Madrid", ID: noID,
		Latitude: latitude, Longitude: longitude,
	}
}

func TestSite_Validate(t *testing.T) {
	t.Parallel()

	err := depot().Validate()
	if err != nil {
		t.Errorf("a good site: %v", err)
	}

	const (
		tooLong = 256
		north   = 90.1
		west    = 180.1
	)

	for name, spoil := range map[string]func(*site.Site){
		"name":    func(s *site.Site) { s.Name = "" },
		"address": func(s *site.Site) { s.Address = "" },
		"city":    func(s *site.Site) { s.City = "" },
		"postalCode": func(s *site.Site) {
			s.PostalCode = strings.Repeat("1", tooLong)
		},
		"country":       func(s *site.Site) { s.Country = "ES" },
		"timeZone":      func(s *site.Site) { s.TimeZone = "Mars/Olympus" },
		"timeZone n":    func(s *site.Site) { s.TimeZone = "" },
		"timeZone l":    func(s *site.Site) { s.TimeZone = "Local" },
		"coordinates":   func(s *site.Site) { s.Latitude = north },
		"coordinates w": func(s *site.Site) { s.Longitude = -west },
	} {
		spoiled := depot()
		spoil(&spoiled)

		field, _, _ := strings.Cut(name, " ")

		err := spoiled.Validate()
		if !errors.Is(err, site.ErrInvalid) ||
			!strings.Contains(err.Error(), field) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

// JSON has no such number, but another caller can have one.
func TestSite_Validate_NotANumber(t *testing.T) {
	t.Parallel()

	spoiled := depot()
	spoiled.Latitude = math.NaN()

	err := spoiled.Validate()
	if !errors.Is(err, site.ErrInvalid) {
		t.Errorf("error = %v", err)
	}
}
