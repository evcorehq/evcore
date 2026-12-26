package keycloak

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/evcorehq/evcore/backend/internal/user"
)

const (
	jsonType = "application/json"
	// maxAnswer bounds what one answer may have, in bytes.
	maxAnswer = 4 << 20
)

var errStatus = errors.New("unexpected answer of Keycloak")

// call sends body as JSON, and reads the answer into target. Either can be nil.
// It returns the headers of the answer.
func (d *Directory) call(
	ctx context.Context, method, path string, body, target any,
) (http.Header, error) {
	request, err := d.newRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}

	response, err := d.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("keycloak: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	answer, err := io.ReadAll(io.LimitReader(response.Body, maxAnswer))
	if err != nil {
		return nil, fmt.Errorf("keycloak: read an answer: %w", err)
	}

	if response.StatusCode >= http.StatusBadRequest {
		return nil, refusal(method+" "+path, response.StatusCode, answer)
	}

	return response.Header, read(answer, target)
}

func (d *Directory) newRequest(
	ctx context.Context, method, path string, body any,
) (*http.Request, error) {
	var sent bytes.Buffer

	if body != nil {
		err := json.NewEncoder(&sent).Encode(body)
		if err != nil {
			return nil, fmt.Errorf("keycloak: write a request: %w", err)
		}
	}

	request, err := http.NewRequestWithContext(
		ctx, method, d.realm+path, &sent,
	)
	if err != nil {
		return nil, fmt.Errorf("keycloak: make a request: %w", err)
	}

	request.Header.Set("Content-Type", jsonType)
	request.Header.Set("Accept", jsonType)

	return request, nil
}

func read(answer []byte, target any) error {
	if target == nil {
		return nil
	}

	err := json.Unmarshal(answer, target)
	if err != nil {
		return fmt.Errorf("keycloak: read an answer: %w", err)
	}

	return nil
}

// refusal returns the error for an answer that is not a success.
func refusal(line string, status int, answer []byte) error {
	//nolint:tagliatelle // the names in Keycloak
	var said struct {
		Message     string `json:"errorMessage"`
		Description string `json:"error_description"`
		Error       string `json:"error"`
	}

	// Without JSON, the status says enough.
	_ = json.Unmarshal(answer, &said)

	reason := cmp.Or(said.Message, said.Description, said.Error, "no reason")

	switch status {
	case http.StatusNotFound:
		return user.ErrNotFound
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", user.ErrConflict, reason)
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", user.ErrInvalid, reason)
	default:
		return fmt.Errorf(
			"keycloak: %s: %w: %d %s", line, errStatus, status, reason,
		)
	}
}
