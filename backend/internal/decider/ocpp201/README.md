# ocpp201

```go
import "github.com/evcorehq/evcore/backend/internal/decider/ocpp201"
```

Only this module can import this package.

Package ocpp201 answers the engine for stations of OCPP 2.0.1.

A [Server] answers Authorize and TransactionEvent from the status of the token.
It accepts every BootNotification, because the engine asks only for stations
that the operator created. It signs no V2GCertificate: the CSMS does not serve
ISO 15118.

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
    "github.com/evcorehq/evcore/backend/internal/decider/ocpp201"
    "github.com/evcorehq/evcore/backend/internal/token"
    api "github.com/evcorehq/ocppapi/ocpp201/decider"
    "github.com/evcorehq/ocppapi/ocpp201/messages"
    "github.com/evcorehq/ocppapi/ocpp201/types"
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
    server := ocpp201.NewServer(oneCard{}, decider.NoSigner{}, time.Now)

    card := new(types.IdTokenType)
    card.IdToken = "FLEET-7"
    card.Type = types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443

    request := new(api.AuthorizeRequest)
    request.Request = new(messages.AuthorizeRequest)
    request.Request.IdToken = card

    answer, err := server.Authorize(context.Background(), request)
    fmt.Println(answer.GetResponse().GetIdTokenInfo().GetStatus(), err)
}
```

Output:

```text
AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED <nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Server`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp201#Server) | Server is the DeciderService of OCPP 2.0.1. |
| [`NewServer`](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp201#NewServer) | NewServer returns a Server that answers from tokens at the time of now, and has signer sign the requests for certificates. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp201).
This package is part of [`backend`](../../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Server]: https://pkg.go.dev/github.com/evcorehq/evcore/backend/internal/decider/ocpp201#Server
