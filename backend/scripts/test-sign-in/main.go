// Command test-sign-in signs a user in at EVCore, the way a browser does, and
// prints what the web site knows about them. It is only for the package test,
// so it is not in the package.
//
// usage: test-sign-in -password <password> [-new-password <password>]
//
// The new password answers the page of Keycloak that asks for one.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

const timeout = 30 * time.Second

var (
	errNoForm = errors.New("no form in the page")
	errStatus = errors.New("the page does not load")
)

// formAction finds where the form of a page of Keycloak goes.
var formAction = regexp.MustCompile(`<form[^>]* action="(?P<address>[^"]+)"`)

// jar sends every cookie back. The one of the standard library keeps the
// Secure cookies of Keycloak for https, also on localhost, where a browser
// does not.
type jar map[string]*http.Cookie

// SetCookies implements [http.CookieJar].
func (j jar) SetCookies(_ *url.URL, cookies []*http.Cookie) {
	for _, cookie := range cookies {
		j[cookie.Name] = cookie
	}
}

// Cookies implements [http.CookieJar].
func (j jar) Cookies(*url.URL) []*http.Cookie {
	var cookies []*http.Cookie

	for _, cookie := range j {
		if cookie.Value != "" {
			cookies = append(cookies, cookie)
		}
	}

	return cookies
}

// browser is an HTTP client with cookies.
type browser struct {
	client *http.Client
}

func main() {
	address := flag.String("address", "http://localhost:8081", "the web site")
	name := flag.String("user", "admin", "the name of the user")
	password := flag.String("password", "", "the password")
	newPassword := flag.String("new-password", "", "the next password")

	flag.Parse()

	client := new(http.Client)
	client.Jar = jar{}
	client.Timeout = timeout

	answer, err := browser{client: client}.signIn(
		*address, *name, *password, *newPassword,
	)
	if err != nil {
		log.Fatal(err)
	}

	_, _ = fmt.Fprint(os.Stdout, answer)
}

// signIn returns the answer of the web site to a user that signed in.
func (b browser) signIn(
	address, name, password, newPassword string,
) (string, error) {
	page, err := b.open(address+"/auth/csms/sign-in", nil)
	if err != nil {
		return "", err
	}

	page, err = b.submit(page, url.Values{
		"username": {name}, "password": {password},
	})
	if err != nil {
		return "", err
	}

	if newPassword != "" {
		_, err = b.submit(page, url.Values{
			"password-new": {newPassword}, "password-confirm": {newPassword},
		})
		if err != nil {
			return "", err
		}
	}

	return b.open(address+"/api/me", nil)
}

// submit sends the form of a page, and returns the next page.
func (b browser) submit(page string, form url.Values) (string, error) {
	action := formAction.FindStringSubmatch(page)
	if action == nil {
		return "", errNoForm
	}

	address := html.UnescapeString(action[formAction.SubexpIndex("address")])

	return b.open(address, form)
}

// open returns a page. It sends the form when there is one.
func (b browser) open(address string, form url.Values) (string, error) {
	method := http.MethodGet
	if form != nil {
		method = http.MethodPost
	}

	request, err := http.NewRequestWithContext(
		context.Background(), method, address, strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("read an address: %w", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := b.client.Do(request)
	if err != nil {
		return "", fmt.Errorf("open a page: %w", err)
	}

	defer response.Body.Close() //nolint:errcheck // it was only read

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("read a page: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"%w: %s: %s: %s",
			errStatus, response.Request.URL, response.Status, body,
		)
	}

	return string(body), nil
}
