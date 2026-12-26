package api

import (
	"net/http"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
)

type tokenJSON struct {
	tokenFieldsJSON

	ID     token.ID     `json:"id"`
	Status token.Status `json:"status"`
}

type tokenFieldsJSON struct {
	ExpiresAt *time.Time `json:"expiresAt"`
	GroupID   string     `json:"groupId"`
	Holder    string     `json:"holder"`
	Blocked   bool       `json:"blocked"`
}

type tokensJSON struct {
	NextPageToken string      `json:"nextPageToken"`
	Tokens        []tokenJSON `json:"tokens"`
}

func (h *handler) listTokens(request *http.Request) (answer, error) {
	query := request.URL.Query()

	size, err := sizeOf(query)
	if err != nil {
		return answer{}, err
	}

	after, err := optionalID(query.Get(pageToken))
	if err != nil {
		return answer{}, err
	}

	tokens, err := h.tokens.List(request.Context(), after, size+more)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	tokens, next := cut(
		tokens, size, func(last token.Token) string { return string(last.ID) },
	)

	return found(tokensJSON{
		NextPageToken: next, Tokens: convert(tokens, newToken),
	}), nil
}

func (h *handler) getToken(request *http.Request) (answer, error) {
	id, err := token.NewID(request.PathValue(idParameter))
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	got, err := h.tokens.Get(request.Context(), id)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(newToken(got)), nil
}

func (h *handler) setToken(request *http.Request) (answer, error) {
	tokenID, err := token.NewID(request.PathValue(idParameter))
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	var body tokenFieldsJSON

	err = decode(request, &body)
	if err != nil {
		return answer{}, err
	}

	groupID, err := optionalID(body.GroupID)
	if err != nil {
		return answer{}, err
	}

	changed := token.Token{
		ExpiresAt: time.Time{},
		ID:        tokenID,
		GroupID:   groupID,
		Holder:    body.Holder,
		Blocked:   body.Blocked,
	}
	if body.ExpiresAt != nil {
		changed.ExpiresAt = *body.ExpiresAt
	}

	err = h.tokens.Set(request.Context(), changed)
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	return found(newToken(changed)), nil
}

func (h *handler) deleteToken(request *http.Request) (answer, error) {
	id, err := token.NewID(request.PathValue(idParameter))
	if err != nil {
		return answer{}, err //nolint:wrapcheck // it says enough
	}

	err = h.tokens.Remove(request.Context(), id)

	return done(), err
}

// optionalID returns the ID in text, which may be empty.
func optionalID(text string) (token.ID, error) {
	if text == "" {
		return "", nil
	}

	return token.NewID(text) //nolint:wrapcheck // it says enough
}

func newToken(from token.Token) tokenJSON {
	return tokenJSON{
		ID: from.ID, Status: from.Status(time.Now()),
		tokenFieldsJSON: tokenFieldsJSON{
			ExpiresAt: knownTime(from.ExpiresAt),
			GroupID:   string(from.GroupID), Holder: from.Holder,
			Blocked: from.Blocked,
		},
	}
}
