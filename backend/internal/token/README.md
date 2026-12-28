# token

```go
import "github.com/evcorehq/evcore/backend/internal/token"
```

Only this module can import this package.

Package token holds the tokens that drivers present to charge: idTag in OCPP
1.6, idToken in OCPP 2.0.1 and 2.1.

[NewID] checks the identifier, and [Token.Status] says whether the token may
charge. The packages of the Deciders turn the status into the answer of each
OCPP version. The package postgres stores the tokens.

## Example

Ask whether a token may charge. A block of the operator counts before the
expiry.

```go
end := time.Now()

card, err := token.NewID("04A2B3C4")
if err != nil {
    fmt.Println(err)

    return
}

badge := token.Token{
    ExpiresAt: end, ID: card, GroupID: "", Holder: "Ana", Blocked: false,
}
fmt.Println(badge.Status(end.Add(-time.Minute)))
fmt.Println(badge.Status(end))

badge.Blocked = true
fmt.Println(badge.Status(end))
```

Output:

```text
Accepted
Expired
Blocked
```

## Reference

| Name | What it is |
| --- | --- |
| [`ID`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#ID) | ID identifies a token. |
| [`NewID`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#NewID) | NewID returns text as an ID: 1 to 255 printable ASCII characters. |
| [`Status`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#Status) | Status says whether a token may charge. |
| [`StatusAccepted`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#StatusAccepted) | The statuses of a token. |
| [`StatusBlocked`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#StatusBlocked) | The statuses of a token. |
| [`StatusExpired`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#StatusExpired) | The statuses of a token. |
| [`Token`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#Token) | Token is what the operator knows about a token. |
| [`ErrInvalidID`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#ErrInvalidID) | ErrInvalidID reports a text that cannot be an ID. |
| [`ErrNotFound`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#ErrNotFound) | ErrNotFound reports that no token has the given ID. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token).
This package is part of [`backend`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[NewID]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#NewID
[Token.Status]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/token#Token.Status
