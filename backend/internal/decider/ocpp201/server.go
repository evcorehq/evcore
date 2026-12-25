// Package ocpp201 answers the engine for stations of OCPP 2.0.1.
package ocpp201

import (
	"context"
	"errors"

	"github.com/evcorehq/evcore/backend/internal/decider"
	"github.com/evcorehq/evcore/backend/internal/token"
	api "github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// The statuses that the Server answers.
const (
	accepted = types.
			AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
	blocked = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED
	expired = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_EXPIRED
	invalid = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_INVALID
	unknown = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
	bootAccepted = types.
			RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_ACCEPTED
	signRejected = types.
			GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED
)

// unknownVendor is the answer to every DataTransferRequest.
const unknownVendor = types.
	DataTransferStatusEnumType_DATA_TRANSFER_STATUS_ENUM_TYPE_UNKNOWN_VENDOR_ID

// Server is the DeciderService of OCPP 2.0.1. Build it with [NewServer].
type Server struct {
	api.UnimplementedDeciderServiceServer

	tokens decider.Tokens
	now    decider.Clock
}

var _ api.DeciderServiceServer = (*Server)(nil)

// NewServer returns a Server that answers from tokens at the time of now.
func NewServer(tokens decider.Tokens, now decider.Clock) *Server {
	return &Server{
		UnimplementedDeciderServiceServer: api.
			UnimplementedDeciderServiceServer{},
		tokens: tokens,
		now:    now,
	}
}

// BootNotification accepts the station: the engine asks only for a station
// that the operator created.
func (*Server) BootNotification(
	context.Context, *api.BootNotificationRequest,
) (*api.BootNotificationResponse, error) {
	return &api.BootNotificationResponse{
		Status:     bootAccepted,
		Interval:   decider.HeartbeatInterval,
		StatusInfo: nil,
	}, nil
}

// Authorize answers the idTokenInfo of the idToken (C01.FR.02).
func (s *Server) Authorize(
	ctx context.Context, request *api.AuthorizeRequest,
) (*api.AuthorizeResponse, error) {
	info, err := s.idTokenInfo(ctx, request.GetRequest().GetIdToken())
	if err != nil {
		return nil, err
	}

	answer := new(messages.AuthorizeResponse)
	answer.IdTokenInfo = info

	return &api.AuthorizeResponse{Response: answer}, nil
}

// TransactionEvent answers the idTokenInfo of the idToken, when the event has
// one (E01.FR.12).
func (s *Server) TransactionEvent(
	ctx context.Context, request *api.TransactionEventRequest,
) (*api.TransactionEventResponse, error) {
	answer := new(messages.TransactionEventResponse)

	if idToken := request.GetRequest().GetIdToken(); idToken != nil {
		info, err := s.idTokenInfo(ctx, idToken)
		if err != nil {
			return nil, err
		}

		answer.IdTokenInfo = info
	}

	return &api.TransactionEventResponse{Response: answer}, nil
}

// DataTransfer answers UnknownVendorId: the CSMS knows no vendor extension
// (P02.FR.06).
func (*Server) DataTransfer(
	context.Context, *api.DataTransferRequest,
) (*api.DataTransferResponse, error) {
	answer := new(messages.DataTransferResponse)
	answer.Status = unknownVendor

	return &api.DataTransferResponse{Response: answer}, nil
}

// SignCertificate answers Rejected: the CSMS has no Certificate Authority
// (A02.FR.12).
func (*Server) SignCertificate(
	context.Context, *api.SignCertificateRequest,
) (*api.SignCertificateResponse, error) {
	answer := new(messages.SignCertificateResponse)
	answer.Status = signRejected

	return &api.SignCertificateResponse{Response: answer}, nil
}

// idTokenInfo returns the idTokenInfo of the idToken. One of type
// NoAuthorization is always Accepted (C02.FR.02).
func (s *Server) idTokenInfo(
	ctx context.Context, idToken *types.IdTokenType,
) (*types.IdTokenInfoType, error) {
	info := new(types.IdTokenInfoType)

	if idToken.GetType() ==
		types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_NO_AUTHORIZATION {
		info.Status = accepted

		return info, nil
	}

	id, err := token.NewID(idToken.GetIdToken())
	if err != nil {
		return nil, decider.ErrBadToken
	}

	found, err := s.tokens.Get(ctx, id)
	if errors.Is(err, token.ErrNotFound) {
		info.Status = unknown

		return info, nil
	}

	if err != nil {
		return nil, decider.ErrStore
	}

	info.Status = authorizationStatus(found.Status(s.now()))
	info.GroupIdToken = groupIDToken(found.GroupID)

	if !found.ExpiresAt.IsZero() {
		info.CacheExpiryDateTime = timestamppb.New(found.ExpiresAt)
	}

	return info, nil
}

// groupIDToken returns the groupIdToken of a group, or nil for no group. Its
// type is Central: the CSMS makes the group ids.
func groupIDToken(group token.ID) *types.IdTokenType {
	if group == "" {
		return nil
	}

	idToken := new(types.IdTokenType)
	idToken.IdToken = string(group)
	idToken.Type = types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_CENTRAL

	return idToken
}

// authorizationStatus returns the AuthorizationStatusEnumType.
func authorizationStatus(
	status token.Status,
) types.AuthorizationStatusEnumType {
	switch status {
	case token.StatusAccepted:
		return accepted
	case token.StatusBlocked:
		return blocked
	case token.StatusExpired:
		return expired
	default:
		return invalid
	}
}
