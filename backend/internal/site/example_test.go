//go:build !functional && !integration

package site_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/site"
)

// Check a site before it is stored. The error names the first wrong field.
func ExampleSite_Validate() {
	const latitude, longitude = 40.4168, -3.7038

	var depot site.Site

	depot.Name = "Depot"
	depot.Address = "Calle Mayor 1"
	depot.PostalCode = "28013"
	depot.City = "Madrid"
	depot.Country = "ESP"
	depot.TimeZone = "Europe/Madrid"
	depot.Latitude = latitude
	depot.Longitude = longitude
	fmt.Println(depot.Validate())

	depot.Country = "Spain"
	err := depot.Validate()
	fmt.Println(errors.Is(err, site.ErrInvalid), err)
	// Output:
	// <nil>
	// true invalid site: country needs three capital letters, such as ESP
}
