//go:build !functional && !integration

package session_test

import (
	"fmt"
	"time"

	"github.com/evcorehq/evcore/backend/internal/session"
)

// Count the energy of a session from the readings of the station. The readings
// can come in any order.
func ExampleFacts_AddReading() {
	const kilo = 3 // The station sends kWh.

	start := time.Now()

	var facts session.Facts

	for minutes, text := range []string{"1500.0", "1512.5", "1530.0"} {
		energy, valid := session.WattHours(text, kilo)
		if !valid {
			continue
		}

		facts.AddReading(session.Reading{
			At:        start.Add(time.Duration(minutes) * time.Minute),
			WattHours: energy,
		})
	}

	fmt.Println(facts.Last.WattHours-facts.First.WattHours, "Wh")
	// Output:
	// 30000 Wh
}
