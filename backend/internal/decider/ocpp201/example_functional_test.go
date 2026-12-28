//go:build !unit && !integration

package ocpp201_test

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
func ExampleServer_Authorize() {
	server := ocpp201.NewServer(oneCard{}, decider.NoSigner{}, time.Now)

	card := new(types.IdTokenType)
	card.IdToken = "FLEET-7"
	card.Type = types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443

	request := new(api.AuthorizeRequest)
	request.Request = new(messages.AuthorizeRequest)
	request.Request.IdToken = card

	answer, err := server.Authorize(context.Background(), request)
	fmt.Println(answer.GetResponse().GetIdTokenInfo().GetStatus(), err)
	// Output:
	// AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED <nil>
}
