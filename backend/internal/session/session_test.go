//go:build !functional && !integration

package session_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/session"
)

const (
	// refused is the answer for a text that is no reading.
	refused = "refused"
	energy  = "1500"
	decimal = 10
)

func TestWattHours(t *testing.T) {
	t.Parallel()

	// Each case is a text and an exponent.
	for test, want := range map[string]string{
		"1500 0":   energy,
		"1.5 3":    energy,
		"0.0006 3": "1",
		"2e3 0":    "2000",
		"15000 -1": energy,
		" 0":       refused,
		"12,5 0":   refused,
		"NaN 0":    refused,
		"Inf 0":    refused,
		"1 400":    refused,
		"1e16 0":   refused,
	} {
		text, power, _ := strings.Cut(test, " ")

		exponent, err := strconv.Atoi(power)
		if err != nil {
			t.Fatal(err)
		}

		got := refused
		if wattHours, ok := session.WattHours(text, exponent); ok {
			got = strconv.FormatInt(wattHours, decimal)
		}

		if got != want {
			t.Errorf("%q: energy = %s, want %s", test, got, want)
		}
	}
}

// The readings of an event can be in any order.
func TestSession_Energy(t *testing.T) {
	t.Parallel()

	const (
		first, middle, last = 100, 200, 300
		want                = last - first
	)

	var charge session.Session

	if _, ok := charge.Energy(); ok {
		t.Error("a session without readings has an energy")
	}

	for _, reading := range []int64{middle, first, last} {
		charge.AddReading(session.Reading{
			At: time.UnixMilli(reading), WattHours: reading,
		})
	}

	if got, ok := charge.Energy(); got != want || !ok {
		t.Errorf("Energy = %d, %t; want %d", got, ok, want)
	}
}
