package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/postgres/gen"
)

// Certificates is the last certificate of each station. Build it with
// [NewCertificates]. It is safe for concurrent use.
type Certificates struct {
	queries *gen.Queries
}

var _ certificate.Store = (*Certificates)(nil)

// NewCertificates returns the certificates in conn. Run [Migrate] first.
func NewCertificates(conn *sql.DB) *Certificates {
	return &Certificates{queries: gen.New(conn)}
}

// Set stores the certificate in place of the last one of its station.
func (c *Certificates) Set(
	ctx context.Context, issued certificate.Certificate,
) error {
	err := c.queries.SetCertificate(ctx, gen.SetCertificateParams{
		StationID: issued.StationID, Protocol: string(issued.Protocol),
		ExpiresAt: issued.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("postgres: set certificate: %w", err)
	}

	return nil
}

// EndingBefore returns the certificates that end before a moment, the first
// one to end first. Their station ids are in lower case.
func (c *Certificates) EndingBefore(
	ctx context.Context, moment time.Time,
) ([]certificate.Certificate, error) {
	rows, err := c.queries.ListEndingCertificates(ctx, moment)
	if err != nil {
		return nil, fmt.Errorf("postgres: list certificates: %w", err)
	}

	ending := make([]certificate.Certificate, len(rows))
	for index, row := range rows {
		ending[index] = certificate.Certificate{
			StationID: row.StationKey, ExpiresAt: row.ExpiresAt,
			Protocol: certificate.Protocol(row.Protocol),
		}
	}

	return ending, nil
}

// ExpiryOf returns when the certificate of a station ends, or the zero time
// for a station without one.
func (c *Certificates) ExpiryOf(
	ctx context.Context, stationID string,
) (time.Time, error) {
	expiresAt, err := c.queries.GetCertificateExpiry(ctx, stationID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, fmt.Errorf("postgres: get certificate: %w", err)
	}

	return expiresAt, nil
}

// Forget removes the certificate of a station.
func (c *Certificates) Forget(ctx context.Context, stationID string) error {
	err := c.queries.RemoveCertificate(ctx, stationID)
	if err != nil {
		return fmt.Errorf("postgres: remove certificate: %w", err)
	}

	return nil
}
