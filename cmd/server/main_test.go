package main

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestStartupConfigFailure(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := run(context.Background(), testLogger(), nil); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("missing database: %v", err)
	}
}
