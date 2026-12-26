//go:build !functional && !integration

package station

import (
	"testing"

	"github.com/evcorehq/ocppapi/ocpp16/types"
)

// Every status of OCPP 1.6 has its word.
func TestStatusText(t *testing.T) {
	t.Parallel()

	const unspecified = 0

	for number, name := range types.ChargePointStatus_name {
		text := statusText(types.ChargePointStatus(number))
		if number != unspecified && text == "" {
			t.Errorf("%s has no text", name)
		}
	}
}
