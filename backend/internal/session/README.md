# session

```go
import "github.com/evcorehq/evcore/backend/internal/session"
```

Only this module can import this package.

Package session turns what the stations report into charging sessions. A session
is one transaction, in the same form for every OCPP version.

A [Source] reads the events of one OCPP version, and a [Store] keeps the
sessions. A [Follower] moves the events from one to the other. It saves each
session together with the id of its event, so after a stop it goes on where it
was, and counts nothing twice.

The energy of a session is the difference of two readings of the energy
register, [Facts].First and [Facts].Last, in Wh.

## Example

Count the energy of a session from the readings of the station. The readings can
come in any order.

```go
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
```

Output:

```text
30000 Wh
```

## Reference

| Name | What it is |
| --- | --- |
| [`WattHours`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#WattHours) | WattHours returns the reading in text, times ten to the power of exponent, as whole Wh. |
| [`Event`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Event) | Event is one event of the engine. |
| [`Facts`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Facts) | Facts is what the events told about a session. |
| [`Filter`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Filter) | Filter selects sessions. |
| [`Follower`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Follower) | Follower keeps the sessions of one OCPP version up to date. |
| [`NewFollower`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#NewFollower) | NewFollower returns a Follower that saves the events of source in store. |
| [`Key`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Key) | Key names a session. |
| [`Protocol`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Protocol) | Protocol is the OCPP version that a session comes from. |
| [`OCPP16`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#OCPP16) | The protocols that have an adapter. |
| [`OCPP201`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#OCPP201) | The protocols that have an adapter. |
| [`Reading`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Reading) | Reading is a value of the energy register. |
| [`Session`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Session) | Session is a charge that runs or has ended. |
| [`Source`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Source) | Source is the events of the stations of one OCPP version. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Store) | Store keeps the sessions, and the last event that they hold. |
| [`Stream`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Stream) | Stream returns the next event. |
| [`Update`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Update) | Update is what one event adds to a session. |
| [`ErrRefused`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#ErrRefused) | ErrRefused reports an update that the store can never take, such as one with a text that is not valid. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Facts]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Facts
[Follower]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Follower
[Source]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Source
[Store]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session#Store
