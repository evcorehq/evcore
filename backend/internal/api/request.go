package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// maxBody is the size of the largest body, in bytes.
	maxBody = 64 << 10
	// The items of a page.
	defaultPage = 50
	maxPage     = 100

	decimal  = 10
	bits32   = 32
	bits64   = 64
	firstID  = 1
	noNumber = 0
)

// The parameters of a list.
const (
	pageSize  = "pageSize"
	pageToken = "pageToken"
)

// decode reads the body into target. A field that the contract does not have
// is an error, because it is most often a mistake in a name.
func decode(request *http.Request, target any) error {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return fmt.Errorf("%w: %w", errBadRequest, err)
	}

	// PostgreSQL cannot store this character.
	if bytes.Contains(body, []byte(`\u0000`)) {
		return fmt.Errorf("%w: a text has a null character", errBadRequest)
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()

	err = decoder.Decode(target)
	if err != nil {
		return fmt.Errorf("%w: %w", errBadRequest, err)
	}

	if len(bytes.TrimSpace(body[decoder.InputOffset():])) > noNumber {
		return fmt.Errorf("%w: text after the JSON value", errBadRequest)
	}

	return nil
}

// sizeOf returns how many items the caller wants on a page.
func sizeOf(query url.Values) (int32, error) {
	text := query.Get(pageSize)
	if text == "" {
		return defaultPage, nil
	}

	size, err := strconv.ParseInt(text, decimal, bits32)
	if err != nil || size < firstID || size > maxPage {
		return noNumber, fmt.Errorf(
			"%w: pageSize needs 1 to %d", errBadRequest, maxPage,
		)
	}

	return int32(size), nil
}

// idAfter returns the id in the page token of a list that has numbers as its
// ids, or 0 for the first page.
func idAfter(query url.Values) (int64, error) {
	text := query.Get(pageToken)
	if text == "" {
		return noNumber, nil
	}

	return parseID(pageToken, text)
}

// parseID returns the id in text.
func parseID(name, text string) (int64, error) {
	number, err := strconv.ParseInt(text, decimal, bits64)
	if err != nil || number < firstID {
		return noNumber, fmt.Errorf(
			"%w: %s is not valid", errBadRequest, name,
		)
	}

	return number, nil
}

// textOf returns the parameter name, which PostgreSQL must be able to read.
func textOf(query url.Values, name string) (string, error) {
	text := query.Get(name)
	if !utf8.ValidString(text) || strings.Contains(text, "\x00") {
		return "", fmt.Errorf("%w: %s is not valid", errBadRequest, name)
	}

	return text, nil
}

// numberText is an id as a page token.
func numberText(number int64) string {
	return strconv.FormatInt(number, decimal)
}

// cut returns the items of one page and the token of the next one, which is
// empty for the last page. items has one more than size when there is a next
// page.
func cut[T any](
	items []T, size int32, tokenOf func(last T) string,
) ([]T, string) {
	if len(items) <= int(size) {
		return items, ""
	}

	const last = 1

	items = items[:size]

	return items, tokenOf(items[len(items)-last])
}

// convert returns the items in the form of the API. A list without items is
// an empty list in JSON, not null.
func convert[From, To any](items []From, change func(From) To) []To {
	converted := make([]To, len(items))
	for index, item := range items {
		converted[index] = change(item)
	}

	return converted
}

// known returns nil, which is null in JSON, for a value that is not known.
func known[T comparable](value T) *T {
	if value == *new(T) {
		return nil
	}

	return &value
}

// knownTime is known for a moment, in UTC.
func knownTime(moment time.Time) *time.Time {
	if moment.IsZero() {
		return nil
	}

	moment = moment.UTC()

	return &moment
}
