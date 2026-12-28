# decider

```go
import "github.com/evcorehq/evcore/backend/internal/decider"
```

Only this module can import this package.

Package decider holds what the Deciders of every OCPP version share. The engine
asks the Decider of its CSMS for each business answer: may this token charge.

The packages ocpp16 and ocpp201 below this one have the Decider of each version.
They read the tokens from a [Tokens], and give the request of a station for a
certificate to a [Signer]. When the token table fails they answer [ErrStore],
and the engine uses the answer that the specification gives for that case.

## Reference

| Name | What it is |
| --- | --- |
| [`Clock`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#Clock) | Clock returns the time now. |
| [`NoSigner`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#NoSigner) | NoSigner rejects every request: the CSMS has no certificate authority. |
| [`Signer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#Signer) | Signer has the requests of the stations for a certificate signed. |
| [`Tokens`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#Tokens) | Tokens is the token table. |
| [`HeartbeatInterval`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#HeartbeatInterval) | HeartbeatInterval is how often, in seconds, a station that says nothing else sends a Heartbeat. |
| [`ErrStore`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#ErrStore) | ErrStore is the answer for a token table that fails. |
| [`ErrBadToken`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#ErrBadToken) | ErrBadToken is the answer for an identifier that is no token ID. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[ErrStore]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#ErrStore
[Signer]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#Signer
[Tokens]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider#Tokens
