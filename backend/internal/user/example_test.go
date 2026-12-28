//go:build !functional && !integration

package user_test

import (
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/user"
)

// Give the permissions of a role. Who changes the sites has to read them, so
// that permission comes with it.
func ExampleNewPermissions() {
	allowed, err := user.NewPermissions([]string{"sites.write"})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(allowed)
	fmt.Println(allowed.Include(user.ReadSites))
	fmt.Println(allowed.Include(user.ReadStations))
	// Output:
	// [sites.read sites.write]
	// true
	// false
}
