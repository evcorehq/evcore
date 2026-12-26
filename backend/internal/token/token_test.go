//go:build !functional && !integration

package token_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/evcore/backend/internal/token"
)

func TestNewID(t *testing.T) {
	t.Parallel()

	const (
		longest = 255
		tooLong = 256
	)

	for _, text := range []string{"A", " ~", strings.Repeat("a", longest)} {
		got, err := token.NewID(text)
		if err != nil || string(got) != text {
			t.Errorf("NewID(%q) = %q, %v", text, got, err)
		}
	}

	for _, text := range []string{
		"", "tab\t", "café", "\x7f", strings.Repeat("a", tooLong),
	} {
		_, err := token.NewID(text)
		if !errors.Is(err, token.ErrInvalidID) {
			t.Errorf("NewID(%q) error = %v, want ErrInvalidID", text, err)
		}
	}
}

func TestToken_Status(t *testing.T) {
	t.Parallel()

	const noon = 1_798_200_000_000 // 25 December 2026, 12:00 UTC

	now := time.UnixMilli(noon)
	past, future := now.Add(-time.Nanosecond), now.Add(time.Nanosecond)

	for name, test := range map[string]struct {
		expiresAt time.Time
		want      token.Status
		blocked   bool
	}{
		"never expires":  {time.Time{}, token.StatusAccepted, false},
		"expires later":  {future, token.StatusAccepted, false},
		"expires now":    {now, token.StatusExpired, false},
		"expired":        {past, token.StatusExpired, false},
		"blocked":        {time.Time{}, token.StatusBlocked, true},
		"blocked, stale": {past, token.StatusBlocked, true},
	} {
		tok := token.Token{
			ExpiresAt: test.expiresAt, ID: "CARD-1", GroupID: "",
			Holder: "", Blocked: test.blocked,
		}

		if got := tok.Status(now); got != test.want {
			t.Errorf("%s: Status = %s, want %s", name, got, test.want)
		}
	}
}
