// Package ocpp16 answers the engine for stations of OCPP 1.6.
//
// A [Server] answers Authorize, StartTransaction and StopTransaction from the
// status of the token. It accepts every BootNotification, because the engine
// asks only for stations that the operator created. OCPP 1.6 has no word for a
// group of more than 20 characters, so the answer leaves such a group out.
package ocpp16

import (
	"context"
	"errors"
	"time"

	"github.com/evcorehq/evcore/backend/internal/decider"
	"github.com/evcorehq/evcore/backend/internal/token"
	api "github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/ocppapi/ocpp16/types"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// maxIDTag is the longest parentIdTag (CiString20Type, section 7.15).
const maxIDTag = 20

// Server is the DeciderService of OCPP 1.6. Build it with [NewServer].
type Server struct {
	api.UnimplementedDeciderServiceServer

	tokens decider.Tokens
	signer decider.Signer
	now    decider.Clock
}

var _ api.DeciderServiceServer = (*Server)(nil)

// NewServer returns a Server that answers from tokens at the time of now, and
// has signer sign the requests for certificates.
func NewServer(
	tokens decider.Tokens, signer decider.Signer, now decider.Clock,
) *Server {
	return &Server{
		UnimplementedDeciderServiceServer: api.
			UnimplementedDeciderServiceServer{},
		tokens: tokens,
		signer: signer,
		now:    now,
	}
}

// BootNotification accepts the station: the engine asks only for a station
// that the operator created.
func (*Server) BootNotification(
	context.Context, *api.BootNotificationRequest,
) (*api.BootNotificationResponse, error) {
	return &api.BootNotificationResponse{
		Status:   types.RegistrationStatus_REGISTRATION_STATUS_ACCEPTED,
		Interval: decider.HeartbeatInterval,
	}, nil
}

// Authorize answers the idTagInfo of the idTag.
func (s *Server) Authorize(
	ctx context.Context, request *api.AuthorizeRequest,
) (*api.AuthorizeResponse, error) {
	info, err := s.idTagInfo(ctx, request.GetIdTag())
	if err != nil {
		return nil, err
	}

	return &api.AuthorizeResponse{IdTagInfo: info}, nil
}

// StartTransaction answers the idTagInfo of the idTag that starts the
// transaction.
func (s *Server) StartTransaction(
	ctx context.Context, request *api.StartTransactionRequest,
) (*api.StartTransactionResponse, error) {
	info, err := s.idTagInfo(ctx, request.GetIdTag())
	if err != nil {
		return nil, err
	}

	return &api.StartTransactionResponse{IdTagInfo: info}, nil
}

// StopTransaction answers the idTagInfo of the idTag that stops the
// transaction.
func (s *Server) StopTransaction(
	ctx context.Context, request *api.StopTransactionRequest,
) (*api.StopTransactionResponse, error) {
	info, err := s.idTagInfo(ctx, request.GetIdTag())
	if err != nil {
		return nil, err
	}

	return &api.StopTransactionResponse{IdTagInfo: info}, nil
}

// DataTransfer answers UnknownVendorId: the CSMS knows no vendor extension
// (section 4.3).
func (*Server) DataTransfer(
	context.Context, *api.DataTransferRequest,
) (*api.DataTransferResponse, error) {
	return &api.DataTransferResponse{
		Status: types.DataTransferStatus_DATA_TRANSFER_STATUS_UNKNOWN_VENDOR_ID,
		Data:   nil,
	}, nil
}

// SignCertificate answers Accepted when the CSMS signs the request, and sends
// the certificate later (Security Whitepaper, A02.FR.11 and A02.FR.12).
func (s *Server) SignCertificate(
	ctx context.Context, request *api.SignCertificateRequest,
) (*api.SignCertificateResponse, error) {
	answer := new(api.SignCertificateResponse)
	answer.Status = api.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_ACCEPTED

	err := s.signer.SignCertificate(
		ctx, request.GetStationId(), request.GetCsr(),
	)
	if err != nil {
		answer.Status = api.
			GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED
	}

	return answer, nil
}

// idTagInfo returns the idTagInfo of the idTag. OCPP 1.6 has no status for an
// unknown idTag, so that one is Invalid (section 7.2).
func (s *Server) idTagInfo(
	ctx context.Context, idTag string,
) (*types.IdTagInfo, error) {
	id, err := token.NewID(idTag)
	if err != nil {
		return nil, decider.ErrBadToken
	}

	found, err := s.tokens.Get(ctx, id)
	if errors.Is(err, token.ErrNotFound) {
		return &types.IdTagInfo{
			ExpiryDate:  nil,
			ParentIdTag: nil,
			Status:      types.AuthorizationStatus_AUTHORIZATION_STATUS_INVALID,
		}, nil
	}

	if err != nil {
		return nil, decider.ErrStore
	}

	return &types.IdTagInfo{
		ExpiryDate:  expiryDate(found.ExpiresAt),
		ParentIdTag: parentIDTag(found.GroupID),
		Status:      authorizationStatus(found.Status(s.now())),
	}, nil
}

// expiryDate returns the expiryDate, or nil for a token that never expires.
func expiryDate(expiresAt time.Time) *timestamppb.Timestamp {
	if expiresAt.IsZero() {
		return nil
	}

	return timestamppb.New(expiresAt)
}

// parentIDTag returns the parentIdTag of a group, or nil for no group. A group
// that is too long for OCPP 1.6 counts as none.
func parentIDTag(group token.ID) *string {
	if group == "" || len(group) > maxIDTag {
		return nil
	}

	return new(string(group))
}

// authorizationStatus returns the AuthorizationStatus (section 7.2).
func authorizationStatus(status token.Status) types.AuthorizationStatus {
	switch status {
	case token.StatusAccepted:
		return types.AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED
	case token.StatusBlocked:
		return types.AuthorizationStatus_AUTHORIZATION_STATUS_BLOCKED
	case token.StatusExpired:
		return types.AuthorizationStatus_AUTHORIZATION_STATUS_EXPIRED
	default:
		return types.AuthorizationStatus_AUTHORIZATION_STATUS_INVALID
	}
}
