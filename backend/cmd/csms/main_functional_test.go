//go:build !unit && !integration

package main

import (
	"errors"
	"io"
	"testing"
)

func TestRun_NeedsDatabaseURL(t *testing.T) {
	t.Parallel()

	err := run(
		t.Context(), nil, func(string) string { return "" },
		io.Discard, io.Discard,
	)
	if !errors.Is(err, errNoDatabaseURL) {
		t.Errorf("error = %v, want %v", err, errNoDatabaseURL)
	}
}
