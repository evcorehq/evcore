//go:build !functional && !integration

package token_test

import (
	"fmt"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
)

// Ask whether a token may charge. A block of the operator counts before the
// expiry.
func ExampleToken_Status() {
	end := time.Now()

	card, err := token.NewID("04A2B3C4")
	if err != nil {
		fmt.Println(err)

		return
	}

	badge := token.Token{
		ExpiresAt: end, ID: card, GroupID: "", Holder: "Ana", Blocked: false,
	}
	fmt.Println(badge.Status(end.Add(-time.Minute)))
	fmt.Println(badge.Status(end))

	badge.Blocked = true
	fmt.Println(badge.Status(end))
	// Output:
	// Accepted
	// Expired
	// Blocked
}
