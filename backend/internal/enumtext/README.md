# enumtext

```go
import "github.com/evcorehq/evcore/backend/internal/enumtext"
```

Only this module can import this package.

Package enumtext returns the words that the OCPP 2.0.1 specification uses for
the values of its enumerations.

The API of the engine has its own names, such as
REASON_ENUM_TYPE_EV_DISCONNECTED. A person, and a report, needs the word of the
specification: EVDisconnected.

## Example

Show the reason that a station gave.

```go
fmt.Println(enumtext.Of(
    types.ReasonEnumType_REASON_ENUM_TYPE_EV_DISCONNECTED,
))
```

Output:

```text
EVDisconnected
```

## Reference

| Name | What it is |
| --- | --- |
| [`Of`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/enumtext#Of) | Of returns the word of the specification for value, or an empty text when it has none. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/enumtext).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
