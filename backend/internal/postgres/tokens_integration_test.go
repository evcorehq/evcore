//go:build !unit && !functional

package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/postgres"
	"github.com/evcorehq/evcore/backend/internal/token"
	"github.com/evcorehq/testkit/testdb"
)

// cardID is the token of most tests.
const cardID token.ID = "CARD-1"

// newToken returns a token with every field set.
func newToken(id token.ID) token.Token {
	const expiry = 1_800_000_000_000 // in January 2027

	return token.Token{
		ExpiresAt: time.UnixMilli(expiry),
		ID:        id, GroupID: "FLEET", Holder: "Ana", Blocked: true,
	}
}

// same reports whether two tokens are equal. PostgreSQL returns a time in the
// zone of the session.
func same(got, want token.Token) bool {
	equalTime := got.ExpiresAt.Equal(want.ExpiresAt)
	got.ExpiresAt, want.ExpiresAt = time.Time{}, time.Time{}

	return equalTime && got == want
}

func TestTokens_Set(t *testing.T) {
	t.Parallel()

	tokens := postgres.NewTokens(testdb.Pool(t))
	plain := token.Token{
		ExpiresAt: time.Time{}, ID: "card-1", GroupID: "", Holder: "",
		Blocked: false,
	}

	// The second token replaces the first: an ID is case insensitive.
	for _, want := range []token.Token{newToken(cardID), plain} {
		err := tokens.Set(t.Context(), want)
		if err != nil {
			t.Fatal(err)
		}

		got, err := tokens.Get(t.Context(), "Card-1")
		if err != nil || !same(got, want) {
			t.Errorf("Get = %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestTokens_SetRefusesInvalidID(t *testing.T) {
	t.Parallel()

	err := postgres.NewTokens(testdb.Pool(t)).Set(t.Context(), newToken(""))
	if err == nil {
		t.Error("Set stored a token without an ID")
	}
}

func TestTokens_List(t *testing.T) {
	t.Parallel()

	tokens := postgres.NewTokens(testdb.Pool(t))
	want := []token.Token{newToken("a"), newToken("B"), newToken("c")}

	for _, tok := range slices.Backward(want) {
		err := tokens.Set(t.Context(), tok)
		if err != nil {
			t.Fatal(err)
		}
	}

	got, err := tokens.List(t.Context(), "", pageSize)
	if err != nil || !slices.EqualFunc(got, want, same) {
		t.Errorf("List = %+v, %v; want %+v", got, err, want)
	}
}

func TestTokens_Remove(t *testing.T) {
	t.Parallel()

	tokens := postgres.NewTokens(testdb.Pool(t))

	err := tokens.Set(t.Context(), newToken(cardID))
	if err != nil {
		t.Fatal(err)
	}

	err = tokens.Remove(t.Context(), "card-1")
	if err != nil {
		t.Fatal(err)
	}

	_, err = tokens.Get(t.Context(), cardID)
	if !errors.Is(err, token.ErrNotFound) {
		t.Errorf("Get after Remove: error = %v, want ErrNotFound", err)
	}

	err = tokens.Remove(t.Context(), cardID)
	if !errors.Is(err, token.ErrNotFound) {
		t.Errorf("second Remove: error = %v, want ErrNotFound", err)
	}
}

// Several programs can start at once, and each start migrates.
func TestMigrate_Again(t *testing.T) {
	t.Parallel()

	conn := testdb.Pool(t)

	err := postgres.Migrate(t.Context(), conn)
	if err != nil {
		t.Errorf("second Migrate: %v", err)
	}
}
