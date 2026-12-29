# ocpp201

```go
import "github.com/evcorehq/evcore/backend/internal/session/ocpp201"
```

Only this module can import this package.

Package ocpp201 reads the charging sessions of OCPP 2.0.1 stations from the
Events API of the engine.

Each TransactionEvent starts, updates or ends a session. Build a [Source] and
give it to session.NewFollower.

## Reference

| Name | What it is |
| --- | --- |
| [`Source`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session/ocpp201#Source) | Source is the events of the OCPP 2.0.1 stations. |
| [`NewSource`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session/ocpp201#NewSource) | NewSource returns a Source that reads from client. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session/ocpp201).
This package is part of [`backend`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Source]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/session/ocpp201#Source
