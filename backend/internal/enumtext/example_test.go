//go:build !functional && !integration

package enumtext_test

import (
	"fmt"

	"github.com/evcorehq/evcore/backend/internal/enumtext"
	"github.com/evcorehq/ocppapi/ocpp201/types"
)

// Show the reason that a station gave.
func ExampleOf() {
	fmt.Println(enumtext.Of(
		types.ReasonEnumType_REASON_ENUM_TYPE_EV_DISCONNECTED,
	))
	// Output:
	// EVDisconnected
}
