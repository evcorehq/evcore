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

// Password is a password that the engine made, in the form of each OCPP
// version. It is empty when the engine made none.
type Password struct {
	// AuthorizationKey is the form of OCPP 1.6: hexadecimal digits (Security
	// Whitepaper, A00.FR.205).
	AuthorizationKey string
	// BasicAuthPassword is the form of OCPP 2.0.1 and 2.1: a text that the
	// station sends as it is (Part 2, A00.FR.205).
	BasicAuthPassword string
}

// Secure changes how a station proves who it is, from its next connection on.
// It returns the station with its new password, if any. The engine tells the
// password only here.
func (d *Directory) Secure(
	ctx context.Context, stationID string, wanted Security,
) (Station, Password, error) {
	if wanted.Subject != nil {
		_, err := d.stations.SetCertificateSubject(
			ctx, &admin.SetCertificateSubjectRequest{
				StationId:          stationID,
				CertificateSubject: wanted.Subject.ToEngine(),
			},
		)
		if err != nil {
			return Station{}, Password{}, fmt.Errorf("set subject: %w", err)
		}
	}

	answer, err := d.stations.SetSecurityProfile(
		ctx, &admin.SetSecurityProfileRequest{
			StationId: stationID, SecurityProfile: new(wanted.Profile),
		},
	)
	if err != nil {
		return Station{}, Password{}, fmt.Errorf(
			"set security profile: %w", err,
		)
	}

	changed, err := d.complete(ctx, answer.GetStation())
	if err != nil || !wanted.NewPassword {
		return changed, Password{}, err
	}

	// Nothing may fail after this call.
	made, err := d.stations.SetAuthorizationKey(
		ctx, &admin.SetAuthorizationKeyRequest{
			StationId: stationID, AuthorizationKey: nil, BasicAuthPassword: nil,
		},
	)
	if err != nil {
		return Station{}, Password{}, fmt.Errorf("set password: %w", err)
	}

	return changed, Password{
		AuthorizationKey:  made.GetAuthorizationKey(),
		BasicAuthPassword: made.GetBasicAuthPassword(),
	}, nil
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
