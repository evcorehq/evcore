//go:build !unit && !integration

package ocpp201_test

import (
	"context"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/decider"
	"github.com/evcorehq/evcore/backend/internal/decider/ocpp201"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/token"
	api "github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	"github.com/evcorehq/ocppapi/ocpp201/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	iso14443        = types.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443
	noAuthorization = types.
			IdTokenEnumType_ID_TOKEN_ENUM_TYPE_NO_AUTHORIZATION

	accepted = types.
			AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED
	blocked = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_BLOCKED
	expired = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_EXPIRED
	unknown = types.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_UNKNOWN
)

const unknownVendor = types.
	DataTransferStatusEnumType_DATA_TRANSFER_STATUS_ENUM_TYPE_UNKNOWN_VENDOR_ID

// newServer returns a Server on the fake token table.
func newServer(isDown bool) *ocpp201.Server {
	return ocpp201.NewServer(
		testutil.Table{Down: isDown}, testutil.Signer{}, testutil.Now,
	)
}

// newIDToken returns an idToken.
func newIDToken(id string, kind types.IdTokenEnumType) *types.IdTokenType {
	idToken := new(types.IdTokenType)
	idToken.IdToken = id
	idToken.Type = kind

	return idToken
}

// call is an operation that answers the idTokenInfo of an idToken.
type call func(
	*ocpp201.Server, context.Context, *types.IdTokenType,
) (*types.IdTokenInfoType, error)

// calls returns Authorize (C01) and TransactionEvent (E01).
func calls() map[string]call {
	return map[string]call{
		"Authorize": func(
			server *ocpp201.Server, ctx context.Context,
			idToken *types.IdTokenType,
		) (*types.IdTokenInfoType, error) {
			request := new(messages.AuthorizeRequest)
			request.IdToken = idToken
			answer, err := server.Authorize(ctx, &api.AuthorizeRequest{
				StationId: "CS001", Request: request,
			})

			return answer.GetResponse().GetIdTokenInfo(), err
		},
		"TransactionEvent": func(
			server *ocpp201.Server, ctx context.Context,
			idToken *types.IdTokenType,
		) (*types.IdTokenInfoType, error) {
			request := new(messages.TransactionEventRequest)
			request.IdToken = idToken
			answer, err := server.TransactionEvent(
				ctx, &api.TransactionEventRequest{
					StationId: "CS001", Request: request,
				},
			)

			return answer.GetResponse().GetIdTokenInfo(), err
		},
	}
}

func TestServer_IdTokenInfo(t *testing.T) {
	t.Parallel()

	for name, call := range calls() {
		for tokenID, want := range map[string]types.
			AuthorizationStatusEnumType{
			string(testutil.Accepted): accepted,
			string(testutil.Blocked):  blocked,
			string(testutil.Expired):  expired,
			"NOBODY":                  unknown,
		} {
			info, err := call(
				newServer(false), t.Context(), newIDToken(tokenID, iso14443),
			)
			if err != nil || info.GetStatus() != want {
				t.Errorf("%s(%s) = %v, %v; want %v",
					name, tokenID, info, err, want)
			}
		}
	}
}

// An idToken of type NoAuthorization has no identifier, and is Accepted
// (C02.FR.02).
func TestServer_NoAuthorization(t *testing.T) {
	t.Parallel()

	for name, call := range calls() {
		info, err := call(
			newServer(true), t.Context(), newIDToken("", noAuthorization),
		)
		if err != nil || info.GetStatus() != accepted {
			t.Errorf("%s = %v, %v; want Accepted", name, info, err)
		}
	}
}

func TestServer_IdTokenInfoErrors(t *testing.T) {
	t.Parallel()

	for name, call := range calls() {
		_, err := call(
			newServer(true), t.Context(), newIDToken("ACCEPTED", iso14443),
		)
		if status.Code(err) != codes.Unavailable {
			t.Errorf("%s, table down: error = %v, want Unavailable", name, err)
		}

		_, err = call(newServer(false), t.Context(), newIDToken("", iso14443))
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s, no idToken: error = %v, want InvalidArgument",
				name, err)
		}
	}
}

func TestServer_IdTokenInfoOptionalFields(t *testing.T) {
	t.Parallel()

	for tokenID, want := range map[token.ID]struct {
		group     token.ID
		hasExpiry bool
	}{
		testutil.Accepted:  {"", false},
		testutil.Expired:   {"", true},
		testutil.Grouped:   {testutil.Group, false},
		testutil.LongGroup: {testutil.GroupOf21, false},
	} {
		info, err := calls()["Authorize"](
			newServer(false), t.Context(),
			newIDToken(string(tokenID), iso14443),
		)
		if err != nil ||
			info.GetGroupIdToken().GetIdToken() != string(want.group) ||
			(info.GetCacheExpiryDateTime() != nil) != want.hasExpiry {
			t.Errorf("%s: idTokenInfo = %v, %v; want %+v",
				tokenID, info, err, want)
		}
	}
}

// An event without an idToken gets no idTokenInfo (E01.FR.12).
func TestServer_TransactionEventWithoutIdToken(t *testing.T) {
	t.Parallel()

	info, err := calls()["TransactionEvent"](newServer(true), t.Context(), nil)
	if err != nil || info != nil {
		t.Errorf("idTokenInfo = %v, %v; want none", info, err)
	}
}

func TestServer_OtherAnswers(t *testing.T) {
	t.Parallel()

	server := newServer(false)

	boot, err := server.BootNotification(t.Context(), nil)
	if err != nil ||
		boot.GetInterval() != decider.HeartbeatInterval ||
		boot.GetStatus() != types.
			RegistrationStatusEnumType_REGISTRATION_STATUS_ENUM_TYPE_ACCEPTED {
		t.Errorf("BootNotification = %v, %v; want Accepted", boot, err)
	}

	data, err := server.DataTransfer(t.Context(), nil)
	if err != nil || data.GetResponse().GetStatus() != unknownVendor {
		t.Errorf("DataTransfer = %v, %v; want UnknownVendorId", data, err)
	}

	sign, err := server.SignCertificate(t.Context(), nil)
	if err != nil || sign.GetResponse().GetStatus() !=
		types.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED {
		t.Errorf("SignCertificate = %v, %v; want Rejected", sign, err)
	}
}

func TestServer_SignCertificate(t *testing.T) {
	t.Parallel()

	const (
		station  = types.CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_CHARGING_STATION_CERTIFICATE //nolint:lll,revive // a generated name
		car      = types.CertificateSigningUseEnumType_CERTIFICATE_SIGNING_USE_ENUM_TYPE_V2_G_CERTIFICATE             //nolint:lll,revive // a generated name
		rejected = types.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED
		signed   = types.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_ACCEPTED
	)

	for use, want := range map[types.CertificateSigningUseEnumType]types.
		GenericStatusEnumType{station: signed, car: rejected} {
		request := new(api.SignCertificateRequest)
		request.Request = new(messages.SignCertificateRequest)
		request.Request.Csr = "a request"
		request.Request.CertificateType = use

		got, err := newServer(false).SignCertificate(t.Context(), request)
		if err != nil || got.GetResponse().GetStatus() != want {
			t.Errorf("SignCertificate for %v = %v, %v; want %v",
				use, got, err, want)
		}
	}
}
