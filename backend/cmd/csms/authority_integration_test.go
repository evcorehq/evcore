//go:build !unit && !functional

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/testutil"
	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
)

// withAuthority returns getenv with an authority that the command makes, and an
// engine that knows the stations.
func withAuthority(
	t *testing.T, getenv func(string) string,
) func(string) string {
	t.Helper()

	folder := t.TempDir()

	_, err := runCommand(
		t, func(string) string { return "" },
		"authority create "+folder+" ocpp.example.com",
	)
	if err != nil {
		t.Fatal(err)
	}

	values := map[string]string{
		envEngineAddress: testutil.DialEngine(t).Target(),
		envStationCAFile: filepath.Join(folder, certificate.AuthorityFile),
		envStationCAKey:  filepath.Join(folder, certificate.AuthorityKeyFile),
	}

	return func(name string) string {
		if value, found := values[name]; found {
			return value
		}

		return getenv(name)
	}
}

// newRequest returns the request of the station CS001 for a certificate.
func newRequest(t *testing.T) string {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := new(x509.CertificateRequest)
	template.Subject.CommonName = "S2"
	template.Subject.Organization = []string{"Acme"}

	request, err := x509.CreateCertificateRequest(rand.Reader, template, key)
	if err != nil {
		t.Fatal(err)
	}

	return string(pem.EncodeToMemory(&pem.Block{
		Type: "CERTIFICATE REQUEST", Headers: nil, Bytes: request,
	}))
}

// Only a program with an authority accepts the request of a station.
func TestRun_SignsWithTheAuthority(t *testing.T) {
	t.Parallel()

	const (
		accepted = decider16.
				GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_ACCEPTED
		rejected = decider16.
				GenericStatusEnumType_GENERIC_STATUS_ENUM_TYPE_REJECTED
	)

	type getenv = func(string) string

	for want, settings := range map[decider16.GenericStatusEnumType]getenv{
		rejected: newEnvironment(t),
		accepted: withAuthority(t, newEnvironment(t)),
	} {
		request := new(decider16.SignCertificateRequest)
		request.StationId = "CS001"
		request.Csr = newRequest(t)

		answer, err := decider16.NewDeciderServiceClient(
			dial(t, startProgram(t, settings).decider),
		).SignCertificate(t.Context(), request)
		if err != nil || answer.GetStatus() != want {
			t.Errorf("answer = %v, %v; want %v", answer, err, want)
		}
	}
}

// The error names the setting, and nothing keeps running.
func TestRun_NamesTheMissingAuthority(t *testing.T) {
	t.Parallel()

	getenv := newEnvironment(t)

	err := run(t.Context(), nil, func(name string) string {
		if name == envStationCAFile {
			return "missing.crt"
		}

		return getenv(name)
	}, t.Output(), t.Output())
	if err == nil || !strings.Contains(err.Error(), envStationCAFile) {
		t.Errorf("error = %v, want one that names %s", err, envStationCAFile)
	}
}

func TestRun_CreatesAnAuthorityOnce(t *testing.T) {
	t.Parallel()

	none := func(string) string { return "" }

	_, err := runCommand(t, none, "authority create folder")
	if !errors.Is(err, errUsage) {
		t.Errorf("without a host: error = %v, want errUsage", err)
	}

	line := "authority create " + t.TempDir() + " ocpp.example.com"

	_, err = runCommand(t, none, line)
	if err != nil {
		t.Fatal(err)
	}

	_, err = runCommand(t, none, line)
	if !errors.Is(err, os.ErrExist) {
		t.Errorf("second time: error = %v, want ErrExist", err)
	}
}
