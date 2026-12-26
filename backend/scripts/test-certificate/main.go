// Command test-certificate is a station of OCPP 1.6 that gets a certificate.
// It connects with security profile 2, asks for a certificate, and writes the
// one that comes, with its key, to station.crt and station.key. It is only for
// the package test, so it is not in the package.
//
// usage: test-certificate -password HEX -authority FILE -folder FOLDER
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	timeout = 30 * time.Second
	private = 0o600
	// The kinds of an OCPP-J message.
	call       = 2
	callResult = 3
)

var errAnswer = errors.New("unexpected message")

// options are the flags.
type options struct {
	address, id, password string
	serial, organization  string
	authority, folder     string
}

func main() {
	var from options

	flag.StringVar(&from.address, "address", "wss://localhost:9443", "")
	flag.StringVar(&from.id, "id", "CP003", "")
	flag.StringVar(&from.password, "password", "", "")
	flag.StringVar(&from.serial, "serial", "S3", "")
	flag.StringVar(&from.organization, "organization", "Acme", "")
	flag.StringVar(&from.authority, "authority", "", "")
	flag.StringVar(&from.folder, "folder", ".", "")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	err := run(ctx, from)

	cancel()

	if err != nil {
		log.Fatal(err)
	}
}

// run gets one certificate.
func run(ctx context.Context, from options) error {
	conn, err := connect(ctx, from)
	if err != nil {
		return err
	}

	defer func() { _ = conn.CloseNow() }()

	key, request, err := newRequest(from)
	if err != nil {
		return err
	}

	chain, err := exchange(ctx, conn, request)
	if err != nil {
		return err
	}

	err = errors.Join(
		os.WriteFile(
			filepath.Join(from.folder, "station.key"), key, private,
		),
		os.WriteFile(
			filepath.Join(from.folder, "station.crt"), []byte(chain), private,
		),
	)
	if err != nil {
		return fmt.Errorf("write the certificate: %w", err)
	}

	err = conn.Close(websocket.StatusNormalClosure, "")
	if err != nil {
		return fmt.Errorf("disconnect: %w", err)
	}

	return nil
}

// connect signs in with the password, and trusts the authority only.
func connect(ctx context.Context, from options) (*websocket.Conn, error) {
	authority, err := os.ReadFile(from.authority)
	if err != nil {
		return nil, fmt.Errorf("read the authority: %w", err)
	}

	password, err := hex.DecodeString(from.password)
	if err != nil {
		return nil, fmt.Errorf("read the password: %w", err)
	}

	config := new(tls.Config)
	config.MinVersion = tls.VersionTLS12
	config.RootCAs = x509.NewCertPool()
	config.RootCAs.AppendCertsFromPEM(authority)

	transport := new(http.Transport)
	transport.TLSClientConfig = config

	login := new(http.Request)
	login.Header = make(http.Header)
	login.SetBasicAuth(from.id, string(password))

	dial := new(websocket.DialOptions)
	dial.HTTPClient = new(http.Client)
	dial.HTTPClient.Transport = transport
	dial.HTTPHeader = login.Header
	dial.Subprotocols = []string{"ocpp1.6"}

	//nolint:bodyclose // the library closes it
	conn, _, err := websocket.Dial(ctx, from.address+"/"+from.id, dial)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	return conn, nil
}

// newRequest returns a new key and the request for its certificate, in PEM.
//
//nolint:nonamedreturns // two results of one type
func newRequest(from options) (secret, request []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("make a key: %w", err)
	}

	template := new(x509.CertificateRequest)
	template.Subject.CommonName = from.serial
	template.Subject.Organization = []string{from.organization}

	request, err = x509.CreateCertificateRequest(rand.Reader, template, key)
	if err != nil {
		return nil, nil, fmt.Errorf("make a request: %w", err)
	}

	secret, err = x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, fmt.Errorf("write the key: %w", err)
	}

	return encode("PRIVATE KEY", secret),
		encode("CERTIFICATE REQUEST", request), nil
}

func encode(kind string, der []byte) []byte {
	return pem.EncodeToMemory(
		&pem.Block{Type: kind, Headers: nil, Bytes: der},
	)
}

// exchange boots, asks for the certificate, and returns the one that comes.
func exchange(
	ctx context.Context, conn *websocket.Conn, request []byte,
) (string, error) {
	for index, next := range []struct {
		payload any
		action  string
	}{
		{map[string]string{
			"chargePointVendor": "Acme", "chargePointModel": "One",
		}, "BootNotification"},
		{map[string]string{"csr": string(request)}, "SignCertificate"},
	} {
		status, err := ask(ctx, conn, []any{
			call, strconv.Itoa(index), next.action, next.payload,
		})
		if err != nil || status != "Accepted" {
			return "", fmt.Errorf(
				"%s: %w: status %q, %w", next.action, errAnswer, status, err,
			)
		}
	}

	return receive(ctx, conn)
}

// ask sends a call, and returns the status in its result.
func ask(
	ctx context.Context, conn *websocket.Conn, message []any,
) (string, error) {
	err := wsjson.Write(ctx, conn, message)
	if err != nil {
		return "", fmt.Errorf("send: %w", err)
	}

	var (
		kind    int
		callID  string
		payload struct {
			Status string `json:"status"`
		}
	)

	err = read(ctx, conn, &kind, &callID, &payload)
	if err != nil {
		return "", err
	}

	if kind != callResult {
		return "", fmt.Errorf("%w: kind %d", errAnswer, kind)
	}

	return payload.Status, nil
}

// receive waits for the certificate, and accepts it.
func receive(ctx context.Context, conn *websocket.Conn) (string, error) {
	var (
		kind           int
		callID, action string
		payload        struct {
			Chain string `json:"certificateChain"`
		}
	)

	err := read(ctx, conn, &kind, &callID, &action, &payload)
	if err != nil {
		return "", err
	}

	if action != "CertificateSigned" {
		return "", fmt.Errorf("%w: %s", errAnswer, action)
	}

	err = wsjson.Write(ctx, conn, []any{
		callResult, callID, map[string]string{"status": "Accepted"},
	})
	if err != nil {
		return "", fmt.Errorf("accept the certificate: %w", err)
	}

	return payload.Chain, nil
}

// read reads the parts of the next message.
func read(ctx context.Context, conn *websocket.Conn, parts ...any) error {
	var message []json.RawMessage

	err := wsjson.Read(ctx, conn, &message)
	if err != nil {
		return fmt.Errorf("receive: %w", err)
	}

	if len(message) != len(parts) {
		return fmt.Errorf("%w: %s", errAnswer, message)
	}

	for index, part := range parts {
		err = json.Unmarshal(message[index], part)
		if err != nil {
			return fmt.Errorf("read %s: %w", message[index], err)
		}
	}

	return nil
}
