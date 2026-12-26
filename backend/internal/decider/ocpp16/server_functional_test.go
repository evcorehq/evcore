//go:build !unit && !integration

package ocpp16_test

import (
	"context"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/decider"
	"github.com/evcorehq/evcore/backend/internal/decider/ocpp16"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/evcore/backend/internal/token"
	api "github.com/evcorehq/ocppapi/ocpp16/decider"
	"github.com/evcorehq/ocppapi/ocpp16/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// newServer returns a Server on the fake token table.
func newServer(isDown bool) *ocpp16.Server {
	return ocpp16.NewServer(
		testutil.Table{Down: isDown}, testutil.Signer{}, testutil.Now,
	)
}

// call is an operation that answers the idTagInfo of an idTag.
type call func(
	*ocpp16.Server, context.Context, string,
) (*types.IdTagInfo, error)

// calls returns Authorize (section 4.1), StartTransaction (section 4.8) and
// StopTransaction (section 4.10).
func calls() map[string]call {
	return map[string]call{
		"Authorize": func(
			server *ocpp16.Server, ctx context.Context, idTag string,
		) (*types.IdTagInfo, error) {
			request := new(api.AuthorizeRequest)
			request.IdTag = idTag
			answer, err := server.Authorize(ctx, request)

			return answer.GetIdTagInfo(), err
		},
		"StartTransaction": func(
			server *ocpp16.Server, ctx context.Context, idTag string,
		) (*types.IdTagInfo, error) {
			request := new(api.StartTransactionRequest)
			request.IdTag = idTag
			answer, err := server.StartTransaction(ctx, request)

			return answer.GetIdTagInfo(), err
		},
		"StopTransaction": func(
			server *ocpp16.Server, ctx context.Context, idTag string,
		) (*types.IdTagInfo, error) {
			request := new(api.StopTransactionRequest)
			request.IdTag = idTag
			answer, err := server.StopTransaction(ctx, request)

			return answer.GetIdTagInfo(), err
		},
	}
}

// Section 7.2 gives the statuses. An unknown idTag is Invalid.
func TestServer_IdTagInfo(t *testing.T) {
	t.Parallel()

	for name, call := range calls() {
		for idTag, want := range map[token.ID]types.AuthorizationStatus{
			testutil.Accepted: types.
				AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED,
			testutil.Blocked: types.
				AuthorizationStatus_AUTHORIZATION_STATUS_BLOCKED,
			testutil.Expired: types.
				AuthorizationStatus_AUTHORIZATION_STATUS_EXPIRED,
			"NOBODY": types.
				AuthorizationStatus_AUTHORIZATION_STATUS_INVALID,
		} {
			info, err := call(newServer(false), t.Context(), string(idTag))
			if err != nil || info.GetStatus() != want {
				t.Errorf("%s(%s) = %v, %v; want %v",
					name, idTag, info, err, want)
			}
		}
	}
}

func TestServer_IdTagInfoErrors(t *testing.T) {
	t.Parallel()

	for name, call := range calls() {
		_, err := call(newServer(true), t.Context(), "ACCEPTED")
		if status.Code(err) != codes.Unavailable {
			t.Errorf("%s, table down: error = %v, want Unavailable", name, err)
		}

		_, err = call(newServer(false), t.Context(), "")
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s, no idTag: error = %v, want InvalidArgument",
				name, err)
		}
	}
}

// The expiryDate and the parentIdTag come only when the token has them, and a
// parentIdTag has at most 20 characters (section 7.15).
func TestServer_IdTagInfoOptionalFields(t *testing.T) {
	t.Parallel()

	for idTag, want := range map[token.ID]struct {
		parent    string
		hasExpiry bool
	}{
		testutil.Accepted:  {"", false},
		testutil.Expired:   {"", true},
		testutil.Grouped:   {string(testutil.Group), false},
		testutil.LongGroup: {"", false},
	} {
		info, err := calls()["Authorize"](
			newServer(false), t.Context(), string(idTag),
		)
		if err != nil || info.GetParentIdTag() != want.parent ||
			(info.GetExpiryDate() != nil) != want.hasExpiry {
			t.Errorf("%s: idTagInfo = %v, %v; want %+v", idTag, info, err, want)
		}
	}
}

func TestServer_OtherAnswers(t *testing.T) {
	t.Parallel()

	server := newServer(false)

	boot, err := server.BootNotification(t.Context(), nil)
	if err != nil ||
		boot.GetInterval() != decider.HeartbeatInterval || boot.GetStatus() !=
		types.RegistrationStatus_REGISTRATION_STATUS_ACCEPTED {
		t.Errorf("BootNotification = %v, %v; want Accepted", boot, err)
	}

	data, err := server.DataTransfer(t.Context(), nil)
	if err != nil || data.GetStatus() !=
		types.DataTransferStatus_DATA_TRANSFER_STATUS_UNKNOWN_VENDOR_ID {
		t.Errorf("DataTransfer = %v, %v; want UnknownVendorId", data, err)
	}

	sign, err := server.SignCertificate(t.Context(), nil)
	if err != nil || sign.GetStatus() !=
		api.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED {
		t.Errorf("SignCertificate = %v, %v; want Rejected", sign, err)
	}
}

func TestServer_SignCertificate(t *testing.T) {
	t.Parallel()

	request := new(api.SignCertificateRequest)
	request.Csr = "a request"

	got, err := newServer(false).SignCertificate(t.Context(), request)
	if err != nil || got.GetStatus() !=
		api.GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_ACCEPTED {
		t.Errorf("SignCertificate = %v, %v; want Accepted", got, err)
	}
}
