//go:build !unit && !functional

package postgres_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	"github.com/evcorehq/testkit/testdb"
)

// checkExpiry compares when the certificate of a station ends.
func checkExpiry(
	t *testing.T, stored *postgres.Certificates, name string, want time.Time,
) {
	t.Helper()

	got, err := stored.ExpiryOf(t.Context(), name)
	if err != nil || !got.Equal(want) {
		t.Errorf("ExpiryOf(%q) = %v, %v; want %v", name, got, err, want)
	}
}

func TestCertificates_KeepsTheLastOne(t *testing.T) {
	t.Parallel()

	const year = 365 * 24 * time.Hour

	stored := postgres.NewCertificates(testdb.Pool(t))
	first := certificate.Certificate{
		ExpiresAt: testutil.Now(),
		StationID: stationID, Protocol: certificate.OCPP16,
	}
	next := first
	next.ExpiresAt = first.ExpiresAt.Add(year)
	next.Protocol = certificate.OCPP201

	for _, issued := range []certificate.Certificate{first, next} {
		err := stored.Set(t.Context(), issued)
		if err != nil {
			t.Fatal(err)
		}
	}

	// The identities of the stations are case insensitive.
	checkExpiry(t, stored, "cp001", next.ExpiresAt)

	err := stored.Forget(t.Context(), stationID)
	if err != nil {
		t.Fatal(err)
	}

	checkExpiry(t, stored, stationID, time.Time{})
}

func TestCertificates_EndingBefore(t *testing.T) {
	t.Parallel()

	stored := postgres.NewCertificates(testdb.Pool(t))
	moment := testutil.Now()
	want := []certificate.Certificate{
		{
			ExpiresAt: moment.Add(-time.Hour), StationID: "b",
			Protocol: certificate.OCPP201,
		},
		{
			ExpiresAt: moment.Add(-time.Minute), StationID: "a",
			Protocol: certificate.OCPP16,
		},
	}
	later := certificate.Certificate{
		ExpiresAt: moment, StationID: "c", Protocol: certificate.OCPP16,
	}

	for _, issued := range append([]certificate.Certificate{later}, want...) {
		err := stored.Set(t.Context(), issued)
		if err != nil {
			t.Fatal(err)
		}
	}

	got, err := stored.EndingBefore(t.Context(), moment)
	if err != nil {
		t.Fatal(err)
	}

	for index := range got {
		got[index].ExpiresAt = got[index].ExpiresAt.UTC()
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("EndingBefore = %v, want %v", got, want)
	}
}
