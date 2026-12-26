//go:build !functional && !integration

package session_test

import (
	"testing"

	"github.com/evcorehq/evcore/backend/internal/session"
)

// No text gives a reading that a meter cannot have.
func FuzzWattHours(f *testing.F) {
	const maxReading = 1_000_000_000_000_000

	for _, text := range []string{energy, "1.5", "-2e3", "NaN", ""} {
		f.Add(text, decimal)
	}

	f.Fuzz(func(t *testing.T, text string, exponent int) {
		got, _ := session.WattHours(text, exponent)
		if got > maxReading || got < -maxReading {
			t.Errorf("WattHours(%q, %d) = %d", text, exponent, got)
		}
	})
}
