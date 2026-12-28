# ocpp16

```go
import "github.com/evcorehq/evcore/backend/internal/decider/ocpp16"
```

Only this module can import this package.

Package ocpp16 answers the engine for stations of OCPP 1.6.

A [Server] answers Authorize, StartTransaction and StopTransaction from the
status of the token. It accepts every BootNotification, because the engine asks
only for stations that the operator created. OCPP 1.6 has no word for a group of
more than 20 characters, so the answer leaves such a group out.

## Example

Answer the engine when a driver presents a card that the operator blocked. The
program csms serves the same Server over gRPC.

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/evcorehq/evcore/backend/internal/decider"
    "github.com/evcorehq/evcore/backend/internal/decider/ocpp16"
    "github.com/evcorehq/evcore/backend/internal/token"
    api "github.com/evcorehq/ocppapi/ocpp16/decider"
)

// oneCard is a token table with one token.
type oneCard struct{}

func (oneCard) Get(_ context.Context, card token.ID) (token.Token, error) {
    if card != "FLEET-7" {
        return token.Token{}, token.ErrNotFound
    }

    return token.Token{
        ExpiresAt: time.Time{}, ID: card, GroupID: "", Holder: "",
        Blocked: true,
    }, nil
}

// Answer the engine when a driver presents a card that the operator blocked.
// The program csms serves the same Server over gRPC.
func main() {
    server := ocpp16.NewServer(oneCard{}, decider.NoSigner{}, time.Now)

    request := new(api.AuthorizeRequest)
    request.IdTag = "FLEET-7"

    answer, err := server.Authorize(context.Background(), request)
    fmt.Println(answer.GetIdTagInfo().GetStatus(), err)
}
```

Output:

```text
AUTHORIZATION_STATUS_BLOCKED <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp16#Server) | Server is the DeciderService of OCPP 1.6. |
| [`NewServer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp16#NewServer) | NewServer returns a Server that answers from tokens at the time of now, and has signer sign the requests for certificates. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp16).
This package is part of [`backend`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Server]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp16#Server
