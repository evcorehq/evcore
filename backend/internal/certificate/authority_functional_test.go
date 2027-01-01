//go:build !unit && !integration

package certificate_test

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/evcorehq/evcore/backend/internal/certificate"
	"github.com/evcorehq/evcore/backend/internal/testutil"
)

const (
	host = "ocpp.example.com"
	// gatewayCertificates is one for each kind of key.
	gatewayCertificates = 2
)

// create makes an authority in a new folder.
func create(t *testing.T, name string) string {
	t.Helper()

	folder := t.TempDir()

	err := certificate.Create(folder, name, testutil.Now())
	if err != nil {
		t.Fatal(err)
	}

	return folder
}

// read returns the certificates in a file.
func read(t *testing.T, path string) []*x509.Certificate {
	t.Helper()

	text, err := os.ReadFile(path) //nolint:gosec // a folder of the test
	if err != nil {
		t.Fatal(err)
	}

	var all []byte

	for block, rest := pem.Decode(text); block != nil; {
		all = append(all, block.Bytes...)
		block, rest = pem.Decode(rest)
	}

	certificates, err := x509.ParseCertificates(all)
	if err != nil {
		t.Fatal(err)
	}

	return certificates
}

// A station trusts each certificate of the gateway, for the host only.
func TestCreate_TheStationsTrustTheGateway(t *testing.T) {
	t.Parallel()

	for name, other := range map[string]string{
		host: "example.com", "192.0.2.1": "192.0.2.2",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkGateway(t, name, other)
		})
	}
}

// checkGateway makes a gateway at name, and checks that it is not one at other.
func checkGateway(t *testing.T, name, other string) {
	t.Helper()

	folder := create(t, name)
	authority := read(t, filepath.Join(folder, certificate.AuthorityFile))
	options := new(x509.VerifyOptions)
	options.CurrentTime = testutil.Now()
	options.Roots = x509.NewCertPool()

	for _, trusted := range authority {
		options.Roots.AddCert(trusted)
	}

	gateways := read(t, filepath.Join(folder, certificate.GatewayFile))
	if len(gateways) != gatewayCertificates {
		t.Fatalf("%d certificates, want %d",
			len(gateways), gatewayCertificates)
	}

	for _, gateway := range gateways {
		_, err := gateway.Verify(*options)
		mine := gateway.VerifyHostname(name)
		others := gateway.VerifyHostname(other)

		if err != nil || mine != nil || others == nil {
			t.Errorf("%v: %v, %v, %v", gateway.Subject, err, mine, others)
		}
	}
}

// The gateway takes a revocation list only while it is current, and refuses
// every station without one. So the list lives as long as the authority.
func TestCreate_RevocationList(t *testing.T) {
	t.Parallel()

	const own = 0

	folder := create(t, host)
	authority := read(t, filepath.Join(folder, certificate.AuthorityFile))[own]
	path := filepath.Join(folder, certificate.RevocationFile)

	text, err := os.ReadFile(path) //nolint:gosec // a folder of the test
	if err != nil {
		t.Fatal(err)
	}

	block, _ := pem.Decode(text)
	if block == nil || block.Type != "X509 CRL" {
		t.Fatalf("no revocation list in %q", text)
	}

	list, err := x509.ParseRevocationList(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	err = list.CheckSignatureFrom(authority)
	if err != nil {
		t.Error(err)
	}

	if !list.NextUpdate.Equal(authority.NotAfter) ||
		list.RevokedCertificateEntries != nil {
		t.Errorf("the list ends at %v with the entries %v, want %v and none",
			list.NextUpdate, list.RevokedCertificateEntries,
			authority.NotAfter)
	}
}

func TestCreate_KeepsTheKeysSecret(t *testing.T) {
	t.Parallel()

	const private = 0o600

	folder := create(t, host)

	for _, name := range []string{
		certificate.AuthorityKeyFile, certificate.GatewayKeyFile,
	} {
		info, err := os.Stat(filepath.Join(folder, name))
		if err != nil || info.Mode().Perm() != private {
			t.Errorf("%s: %v, %v", name, info, err)
		}
	}

	_, err := tls.LoadX509KeyPair(
		filepath.Join(folder, certificate.AuthorityFile),
		filepath.Join(folder, certificate.AuthorityKeyFile),
	)
	if err != nil {
		t.Error(err)
	}
}

// Another authority would shut out every station.
func TestCreate_ReplacesNothing(t *testing.T) {
	t.Parallel()

	folder := create(t, host)

	err := certificate.Create(folder, host, testutil.Now())
	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("a second Create = %v, want %v", err, fs.ErrExist)
	}

	err = certificate.Create(t.TempDir(), "", testutil.Now())
	if err == nil {
		t.Error("Create without a host worked")
	}
}
