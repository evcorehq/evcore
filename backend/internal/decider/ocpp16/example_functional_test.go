//go:build !unit && !integration

package ocpp16_test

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
func ExampleServer_Authorize() {
	server := ocpp16.NewServer(oneCard{}, decider.NoSigner{}, time.Now)

	request := new(api.AuthorizeRequest)
	request.IdTag = "FLEET-7"

	answer, err := server.Authorize(context.Background(), request)
	fmt.Println(answer.GetIdTagInfo().GetStatus(), err)
	// Output:
	// AUTHORIZATION_STATUS_BLOCKED <nil>
}
