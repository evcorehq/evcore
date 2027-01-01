package station

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocppapi/admin"
)

// Subject is what the certificate of a station with security profile 3 has.
type Subject struct {
	SerialNumber string
	Organization string
}

// Security is how a station proves who it is.
type Security struct {
	// Subject replaces the one of the station, unless it is nil.
	Subject *Subject
	Profile int32
	// NewPassword has the engine make another password.
	NewPassword bool
}

// Secure changes how a station proves who it is, from its next connection on.
// It returns the station with its new password, if any. The engine tells the
// password only here.
func (d *Directory) Secure(
	ctx context.Context, stationID string, wanted Security,
) (Station, string, error) {
	if wanted.Subject != nil {
		_, err := d.stations.SetCertificateSubject(
			ctx, &admin.SetCertificateSubjectRequest{
				StationId:          stationID,
				CertificateSubject: wanted.Subject.ToEngine(),
			},
		)
		if err != nil {
			return Station{}, "", fmt.Errorf("set subject: %w", err)
		}
	}

	answer, err := d.stations.SetSecurityProfile(
		ctx, &admin.SetSecurityProfileRequest{
			StationId: stationID, SecurityProfile: new(wanted.Profile),
		},
	)
	if err != nil {
		return Station{}, "", fmt.Errorf("set security profile: %w", err)
	}

	changed, err := d.complete(ctx, answer.GetStation())
	if err != nil || !wanted.NewPassword {
		return changed, "", err
	}

	// Nothing may fail after this call.
	made, err := d.stations.SetAuthorizationKey(
		ctx, &admin.SetAuthorizationKeyRequest{
			StationId: stationID, AuthorizationKey: nil, BasicAuthPassword: nil,
		},
	)
	if err != nil {
		return Station{}, "", fmt.Errorf("set password: %w", err)
	}

	return changed, made.GetAuthorizationKey(), nil
}

// ToEngine returns the subject in the form of the engine, or nil for none.
func (s *Subject) ToEngine() *admin.CertificateSubject {
	if s == nil {
		return nil
	}

	subject := new(admin.CertificateSubject)
	subject.SerialNumber = s.SerialNumber
	subject.OrganizationName = s.Organization

	return subject
}

// subjectOf is the opposite of [Subject.ToEngine].
func subjectOf(known *admin.CertificateSubject) *Subject {
	if known == nil {
		return nil
	}

	return &Subject{
		SerialNumber: known.GetSerialNumber(),
		Organization: known.GetOrganizationName(),
	}
}
