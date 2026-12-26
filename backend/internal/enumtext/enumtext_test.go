//go:build !functional && !integration

package enumtext_test

import (
	"testing"

	"github.com/evcorehq/evcore/backend/internal/enumtext"
	"github.com/evcorehq/ocppapi/ocpp201/types"
)

func TestOf(t *testing.T) {
	t.Parallel()

	const unknown = 9999

	for reason, want := range map[types.ReasonEnumType]string{
		types.ReasonEnumType_REASON_ENUM_TYPE_EV_DISCONNECTED: "EVDisconnected",
		types.ReasonEnumType_REASON_ENUM_TYPE_UNSPECIFIED:     "",
		unknown: "",
	} {
		if got := enumtext.Of(reason); got != want {
			t.Errorf("Of(%v) = %q, want %q", reason, got, want)
		}
	}
}
