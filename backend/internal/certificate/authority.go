package certificate

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// The files that [Create] writes.
const (
	// AuthorityFile is the certificate of the authority. The stations need it
	// to trust the gateway, and the gateway needs it to trust the stations.
	AuthorityFile = "authority.crt"
	// AuthorityKeyFile is the secret of the authority.
	AuthorityKeyFile = "authority.key"
	// RevocationFile is the revocation list of the authority, which the gateway
	// needs to trust the stations (OCPP 2.0.1 and 2.1, A00.FR.705).
	RevocationFile = "authority.crl"
	// GatewayFile has the certificates of the gateway.
	GatewayFile = "gateway.crt"
	// GatewayKeyFile has their secrets.
	GatewayKeyFile = "gateway.key"
)

const (
	// validity is how long the authority and the gateway are valid: ten
	// years. Changing one of them means a visit to every station.
	validity = 10 * 365 * 24 * time.Hour
	// clockSkew is how far in the past a certificate starts, for a station
	// with a clock that is a little behind.
	clockSkew = time.Hour
	rsaBits   = 2048

	organization = "EVCore"

	publicMode  = 0o644
	privateMode = 0o600
)

// errNoHost is the answer to an authority for a gateway without a name.
var errNoHost = errors.New("the gateway needs a host name")

// signer is a certificate with its key.
type signer struct {
	certificate *x509.Certificate
	key         crypto.Signer
}

// Create writes a new authority to the folder, and certificates for the
// gateway that the stations reach at host. It replaces no file.
func Create(folder, host string, now time.Time) error {
	if host == "" {
		return errNoHost
	}

	authority, err := newAuthority(now)
	if err != nil {
		return err
	}

	// A station can support one kind of key only (Security Whitepaper,
	// A00.FR.317).
	curve, err := newGateway(authority, host, newCurveKey)
	if err != nil {
		return err
	}

	factors, err := newGateway(authority, host, newRSAKey)
	if err != nil {
		return err
	}

	revocations, err := newRevocationList(authority)
	if err != nil {
		return err
	}

	err = write(folder, AuthorityFile, AuthorityKeyFile, authority)
	if err != nil {
		return err
	}

	err = writeNew(
		filepath.Join(folder, RevocationFile), revocations, publicMode,
	)
	if err != nil {
		return err
	}

	return write(folder, GatewayFile, GatewayKeyFile, curve, factors)
}

func newAuthority(now time.Time) (signer, error) {
	key, err := newCurveKey()
	if err != nil {
		return signer{}, err
	}

	template := new(x509.Certificate)
	template.Subject.Organization = []string{organization}
	template.Subject.CommonName = "EVCore station authority"
	template.NotBefore = now.Add(-clockSkew)
	template.NotAfter = now.Add(validity)
	template.IsCA = true
	template.BasicConstraintsValid = true
	// It signs certificates of stations, and no other authority.
	template.MaxPathLenZero = true
	template.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign

	return sign(template, key, signer{certificate: template, key: key})
}

// newRevocationList returns an empty revocation list that is valid as long as
// the authority: nothing here makes a later one.
func newRevocationList(authority signer) ([]byte, error) {
	const first = 1

	template := new(x509.RevocationList)
	template.Number = big.NewInt(first)
	template.ThisUpdate = authority.certificate.NotBefore
	template.NextUpdate = authority.certificate.NotAfter

	der, err := x509.CreateRevocationList(
		rand.Reader, template, authority.certificate, authority.key,
	)
	if err != nil {
		return nil, fmt.Errorf("sign the revocation list: %w", err)
	}

	return encode("X509 CRL", der), nil
}

// newGateway returns the certificate of the gateway, for a key of newKey.
func newGateway(
	authority signer, host string, newKey func() (crypto.Signer, error),
) (signer, error) {
	key, err := newKey()
	if err != nil {
		return signer{}, err
	}

	template := new(x509.Certificate)
	template.Subject.Organization = []string{organization}
	template.Subject.CommonName = host
	template.NotBefore = authority.certificate.NotBefore
	template.NotAfter = authority.certificate.NotAfter
	template.BasicConstraintsValid = true
	template.KeyUsage = x509.KeyUsageDigitalSignature |
		x509.KeyUsageKeyEncipherment
	template.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}

	address := net.ParseIP(host)
	if address == nil {
		template.DNSNames = []string{host}
	} else {
		template.IPAddresses = []net.IP{address}
	}

	return sign(template, key, authority)
}

// sign returns the certificate of template for key, signed by authority.
func sign(
	template *x509.Certificate, key crypto.Signer, authority signer,
) (signer, error) {
	der, err := x509.CreateCertificate(
		rand.Reader, template, authority.certificate, key.Public(),
		authority.key,
	)
	if err != nil {
		return signer{}, fmt.Errorf("sign a certificate: %w", err)
	}

	signed, err := x509.ParseCertificate(der)
	if err != nil {
		return signer{}, fmt.Errorf("read the new certificate: %w", err)
	}

	return signer{certificate: signed, key: key}, nil
}

func newCurveKey() (crypto.Signer, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("make a key: %w", err)
	}

	return key, nil
}

func newRSAKey() (crypto.Signer, error) {
	key, err := rsa.GenerateKey(rand.Reader, rsaBits)
	if err != nil {
		return nil, fmt.Errorf("make a key: %w", err)
	}

	return key, nil
}

// write stores the certificates in one file, and their keys in another one.
func write(folder, certFile, keyFile string, signers ...signer) error {
	var certificates, keys []byte

	for _, stored := range signers {
		key, err := x509.MarshalPKCS8PrivateKey(stored.key)
		if err != nil {
			return fmt.Errorf("write a key: %w", err)
		}

		keys = append(keys, encode("PRIVATE KEY", key)...)
		certificates = append(
			certificates, encode(certificateBlock, stored.certificate.Raw)...,
		)
	}

	err := writeNew(filepath.Join(folder, keyFile), keys, privateMode)
	if err != nil {
		return err
	}

	return writeNew(filepath.Join(folder, certFile), certificates, publicMode)
}

// writeNew writes a file that does not exist yet.
func writeNew(path string, content []byte, mode os.FileMode) error {
	//nolint:gosec // the operator gives the path
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("write a certificate: %w", err)
	}

	_, err = file.Write(content)

	err = errors.Join(err, file.Close())
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

func encode(kind string, der []byte) []byte {
	return pem.EncodeToMemory(
		&pem.Block{Type: kind, Headers: nil, Bytes: der},
	)
}
