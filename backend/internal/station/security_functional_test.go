//go:build !unit && !integration

package station_test

import (
	"reflect"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/station"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const withCertificate = 3

func TestDirectory_Secure(t *testing.T) {
	t.Parallel()

	stations := station.NewDirectory(testutil.DialEngine(t))
	subject := &station.Subject{SerialNumber: "S2", Organization: vendor}

	got, password, err := stations.Secure(t.Context(), "CS001",
		station.Security{
			Subject: subject, Profile: withCertificate, NewPassword: false,
		})
	if err != nil || password.AuthorizationKey != "" ||
		password.BasicAuthPassword != "" {
		t.Fatalf("Secure = %+v, %v; want no password", password, err)
	}

	if got.SecurityProfile != withCertificate || got.Boot == nil ||
		!reflect.DeepEqual(got.Subject, subject) {
		t.Errorf("station = %+v", got)
	}
}

func TestDirectory_SecureMakesAPassword(t *testing.T) {
	t.Parallel()

	got, password, err := station.NewDirectory(testutil.DialEngine(t)).
		Secure(t.Context(), "CP001", station.Security{
			Subject: nil, Profile: withPassword, NewPassword: true,
		})
	if err != nil || password != madePassword() ||
		got.SecurityProfile != withPassword {
		t.Errorf("Secure = %+v, %+v, %v", got, password, err)
	}
}

// The caller can read the gRPC code of each error.
func TestDirectory_SecureKeepsTheCode(t *testing.T) {
	t.Parallel()

	stations := station.NewDirectory(testutil.DialEngine(t))
	unknown := station.Security{
		Subject: new(station.Subject), Profile: withCertificate,
		NewPassword: false,
	}

	_, _, err := stations.Secure(t.Context(), nobody, unknown)
	if status.Code(err) != codes.NotFound {
		t.Errorf("unknown station: %v", err)
	}

	unnamed := station.Security{
		Subject: nil, Profile: withCertificate, NewPassword: false,
	}

	_, _, err = stations.Secure(t.Context(), "CP001", unnamed)
	if status.Code(err) != codes.FailedPrecondition {
		t.Errorf("station without a subject: %v", err)
	}
}
