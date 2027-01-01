// Command test-sign-in signs a user in at EVCore, the way a browser does, and
// prints what the web site knows about them. It is only for the package test,
// so it is not in the package.
//
// usage: test-sign-in [-user NAME] -password PASSWORD
// [-new-password PASSWORD] [-program BODY]
//
// With -program it then adds a program with this JSON, and prints the answer
// of the API instead.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"time"
)

const timeout = 30 * time.Second

// browser is an HTTP client with cookies, at one web site.
type browser struct {
	client  *http.Client
	address string
}

func main() {
	address := flag.String("address", "http://localhost:8081", "the web site")
	name := flag.String("user", "admin", "the name of the user")
	password := flag.String("password", "", "the password")
	newPassword := flag.String("new-password", "", "the next password")
	program := flag.String("program", "", "a new program, in JSON")

	flag.Parse()

	cookies, err := cookiejar.New(nil)
	if err != nil {
		log.Fatal(err)
	}

	client := new(http.Client)
	client.Jar = cookies
	client.Timeout = timeout

	answer, err := browser{client: client, address: *address}.signIn(
		map[string]string{
			"name": *name, "password": *password, "newPassword": *newPassword,
		}, *program,
	)
	if err != nil {
		log.Fatal(err)
	}

	_, _ = fmt.Fprint(os.Stdout, answer)
}

// signIn returns the answer of the web site after a sign-in, also after one
// that it refused.
func (b browser) signIn(
	credentials map[string]string, program string,
) (string, error) {
	body, err := json.Marshal(credentials)
	if err != nil {
		return "", fmt.Errorf("write the credentials: %w", err)
	}

	_, err = b.send(http.MethodPost, "/auth/csms/sign-in", string(body))
	if err != nil {
		return "", err
	}

	if program != "" {
		return b.send(http.MethodPost, "/api/v1/programs", program)
	}

	return b.send(http.MethodGet, "/api/me", "")
}

// send returns the body of an answer.
func (b browser) send(method, path, body string) (string, error) {
	request, err := http.NewRequestWithContext(
		context.Background(), method, b.address+path, strings.NewReader(body),
	)
	if err != nil {
		return "", fmt.Errorf("read an address: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := b.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("call the web site: %w", err)
	}

	defer response.Body.Close() //nolint:errcheck // it was only read

	answer, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("read an answer: %w", err)
	}

	return string(answer), nil
}
