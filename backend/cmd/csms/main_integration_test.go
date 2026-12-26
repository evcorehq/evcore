//go:build !unit && !functional

package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
	decider16 "github.com/evcorehq/ocppapi/ocpp16/decider"
	types16 "github.com/evcorehq/ocppapi/ocpp16/types"
	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	"github.com/evcorehq/ocppapi/ocpp201/messages"
	types201 "github.com/evcorehq/ocppapi/ocpp201/types"
	"github.com/evcorehq/testkit/testdb"
	"github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// stopTimeout bounds the wait for the program to stop.
const stopTimeout = 20 * time.Second

var errNotPgx = errors.New("not a pgx connection")

const (
	page     = "<h1>EVCore</h1>"
	apiToken = "api-token"
	// ownerOnly is the mode of the files that the tests write.
	ownerOnly = 0o600
)

// addresses are where the program listens.
type addresses struct {
	decider string
	web     string
}

// webDir returns a folder with a web site of one page.
func webDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	err := os.WriteFile(
		filepath.Join(dir, "index.html"), []byte(page), ownerOnly,
	)
	if err != nil {
		t.Fatal(err)
	}

	return dir
}

// newEnvironment returns the settings of a program on a database of its own.
func newEnvironment(t *testing.T) func(string) string {
	t.Helper()

	values := map[string]string{
		envDatabaseURL:    databaseURL(t, testdb.Pool(t)),
		envDeciderAddress: "127.0.0.1:0",
		envWebAddress:     "127.0.0.1:0",
		envWebDir:         webDir(t),
		envClientSecret:   "secret",
		envAPIToken:       apiToken,
		// Nothing listens there.
		envEngineAddress: "127.0.0.1:1",
	}

	return func(name string) string { return values[name] }
}

// databaseURL returns the URL of the database that pool is connected to.
func databaseURL(t *testing.T, pool *sql.DB) string {
	t.Helper()

	conn, err := pool.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	address := new(url.URL)

	err = conn.Raw(func(driverConn any) error {
		pgxConn, ok := driverConn.(*stdlib.Conn)
		if !ok {
			return fmt.Errorf("%w: %T", errNotPgx, driverConn)
		}

		config := pgxConn.Conn().Config()
		address.Scheme = "postgres"
		address.User = url.UserPassword(config.User, config.Password)
		address.Host = net.JoinHostPort(
			config.Host, strconv.Itoa(int(config.Port)),
		)
		address.Path = "/" + config.Database
		address.RawQuery = "sslmode=disable"

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return address.String()
}

// runCommand runs one command line and returns what it prints.
func runCommand(
	t *testing.T, getenv func(string) string, line string,
) (string, error) {
	t.Helper()

	var out bytes.Buffer

	err := run(t.Context(), strings.Fields(line), getenv, &out, t.Output())

	return out.String(), err
}

// startProgram serves until the test ends, and returns where it listens.
func startProgram(t *testing.T, getenv func(string) string) addresses {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	logs, logOut := io.Pipe()
	done := make(chan error)

	go func() {
		err := run(ctx, nil, getenv, io.Discard, logOut)
		_ = logOut.CloseWithError(err)

		done <- err
	}()

	t.Cleanup(func() {
		cancel()

		select {
		case err := <-done:
			if err != nil {
				t.Errorf("the program stopped with %v", err)
			}
		case <-time.After(stopTimeout):
			t.Error("the program did not stop")
		}
	})

	return readAddresses(t, logs)
}

// readAddresses returns the addresses in the first line of logs, and drops
// the other lines.
func readAddresses(t *testing.T, logs io.Reader) addresses {
	t.Helper()

	line, err := bufio.NewReader(logs).ReadString('\n')
	if err != nil {
		t.Fatalf("the program did not start: %v", err)
	}

	go func() { _, _ = io.Copy(io.Discard, logs) }()

	_, fields, _ := strings.Cut(strings.TrimSpace(line), "decider=")

	decider, web, found := strings.Cut(fields, " web=")
	if !found {
		t.Fatalf("an address is missing in the log line %q", line)
	}

	return addresses{decider: decider, web: web}
}

// dial returns a connection that closes when the test ends.
func dial(t *testing.T, address string) *grpc.ClientConn {
	t.Helper()

	conn, err := grpc.NewClient(
		address, grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

// A token that the command adds may charge at stations of OCPP 1.6, and a
// token that it blocks may not.
func TestRun_DecidesForOCPP16(t *testing.T) {
	t.Parallel()

	getenv := newEnvironment(t)
	client := decider16.NewDeciderServiceClient(
		dial(t, startProgram(t, getenv).decider),
	)

	for flag, want := range map[string]types16.AuthorizationStatus{
		"": types16.
			AuthorizationStatus_AUTHORIZATION_STATUS_ACCEPTED,
		"-blocked": types16.
			AuthorizationStatus_AUTHORIZATION_STATUS_BLOCKED,
	} {
		_, err := runCommand(t, getenv, "token set "+flag+" CARD-1")
		if err != nil {
			t.Fatal(err)
		}

		request := new(decider16.AuthorizeRequest)
		request.StationId = "CP001"
		request.IdTag = "card-1"

		answer, err := client.Authorize(t.Context(), request)
		if err != nil || answer.GetIdTagInfo().GetStatus() != want {
			t.Errorf("%q: answer = %v, %v; want %v", flag, answer, err, want)
		}
	}
}

// The same token may charge at stations of OCPP 2.0.1.
func TestRun_DecidesForOCPP201(t *testing.T) {
	t.Parallel()

	const accepted = types201.
		AuthorizationStatusEnumType_AUTHORIZATION_STATUS_ENUM_TYPE_ACCEPTED

	getenv := newEnvironment(t)
	client := decider201.NewDeciderServiceClient(
		dial(t, startProgram(t, getenv).decider),
	)

	_, err := runCommand(t, getenv, "token set CARD-1")
	if err != nil {
		t.Fatal(err)
	}

	idToken := new(types201.IdTokenType)
	idToken.IdToken = "card-1"
	idToken.Type = types201.IdTokenEnumType_ID_TOKEN_ENUM_TYPE_ISO14443
	message := new(messages.AuthorizeRequest)
	message.IdToken = idToken

	answer, err := client.Authorize(t.Context(), &decider201.AuthorizeRequest{
		StationId: "CS001", Request: message,
	})
	if err != nil ||
		answer.GetResponse().GetIdTokenInfo().GetStatus() != accepted {
		t.Errorf("answer = %v, %v; want Accepted", answer, err)
	}
}

func TestRun_TokenCommands(t *testing.T) {
	t.Parallel()

	getenv := newEnvironment(t)

	for _, line := range []string{
		"token set -group FLEET -holder Ana -expires 2020-01-31 CARD-1",
		"token set CARD-2",
		"token set CARD-3",
		"token remove card-3",
	} {
		_, err := runCommand(t, getenv, line)
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
	}

	out, err := runCommand(t, getenv, "token list")
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for line := range strings.Lines(out) {
		got = append(got, strings.Join(strings.Fields(line), " "))
	}

	want := []string{
		"ID STATUS EXPIRES GROUP HOLDER",
		"CARD-1 Expired 2020-01-31 FLEET Ana",
		"CARD-2 Accepted never",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("token list = %q, want %q", got, want)
	}

	_, err = runCommand(t, getenv, "token remove CARD-3")
	if !errors.Is(err, token.ErrNotFound) {
		t.Errorf("second remove: error = %v, want ErrNotFound", err)
	}
}

// The program serves the web site next to the Decider.
func TestRun_ServesTheWebSite(t *testing.T) {
	t.Parallel()

	address := startProgram(t, newEnvironment(t)).web

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodGet, "http://"+address+"/", http.NoBody,
	)
	if err != nil {
		t.Fatal(err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil || string(body) != page {
		t.Errorf("page = %q, %v; want %q", body, err, page)
	}
}

// A second program on the same address says which setting is wrong.
func TestRun_NamesTheAddressInUse(t *testing.T) {
	t.Parallel()

	getenv := newEnvironment(t)
	used := startProgram(t, getenv).web

	err := run(t.Context(), nil, func(name string) string {
		if name == envWebAddress {
			return used
		}

		return getenv(name)
	}, io.Discard, t.Output())
	if err == nil || !strings.Contains(err.Error(), envWebAddress) {
		t.Errorf("error = %v, want one that names %s", err, envWebAddress)
	}
}
