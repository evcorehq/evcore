# testutil

```go
import "github.com/evcorehq/evcore/backend/internal/testutil"
```

Only this module can import this package.

Package testutil has a token table in memory and an OCPP engine, for the tests.

[DialEngine] starts the engine with some stations, and a [Table] holds one token
of each kind. Nothing here needs Docker. The integration tests use a real
PostgreSQL instead.

## Reference

| Name | What it is |
| --- | --- |
| [`Dial`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Dial) | Dial returns a connection to address that closes when the test ends. |
| [`DialEngine`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#DialEngine) | DialEngine starts an engine with four stations, and returns a connection to it: CP001 of OCPP 1.6, CS001 and CS002 of OCPP 2.0.1, and NEW, which never connected. |
| [`Now`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Now) | Now returns the time of the tests. |
| [`Logins`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Logins) | Logins is a store of the sign-in that keeps its logins in memory. |
| [`NewLogins`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#NewLogins) | NewLogins returns a store without a login. |
| [`Signer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Signer) | Signer signs the requests of the stations that are not empty. |
| [`Table`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Table) | Table is a token table. |
| [`MadeAuthorizationKey`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#MadeAuthorizationKey) | The password that the engine of the tests makes for each new station with security profile 1: the hexadecimal digits for OCPP 1.6, and the same bytes as a text for OCPP 2.0.1 and 2.1. |
| [`MadeBasicAuthPassword`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#MadeBasicAuthPassword) | The password that the engine of the tests makes for each new station with security profile 1: the hexadecimal digits for OCPP 1.6, and the same bytes as a text for OCPP 2.0.1 and 2.1. |
| [`Accepted`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Accepted) | The tokens that every Table holds. |
| [`Blocked`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Blocked) | The tokens that every Table holds. |
| [`Expired`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Expired) | The tokens that every Table holds. |
| [`Grouped`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Grouped) | The tokens that every Table holds. |
| [`LongGroup`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#LongGroup) | LongGroup has a group of 21 characters, one too many for OCPP 1.6. |
| [`Group`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Group) | The groups of Grouped and LongGroup. |
| [`GroupOf21`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#GroupOf21) | The groups of Grouped and LongGroup. |
| [`ErrDown`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#ErrDown) | ErrDown is the error of a failing table. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[DialEngine]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#DialEngine
[Table]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/testutil#Table
