//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Mazuh/frifim/internal/auth"
)

func TestHealthcheckCommand(t *testing.T) {
	for _, tc := range []struct {
		code int
		want string
	}{{http.StatusNoContent, ""}, {http.StatusServiceUnavailable, "health check: 503"}} {
		t.Run(http.StatusText(tc.code), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/healthz" {
					t.Error("unexpected healthcheck request")
				}
				w.WriteHeader(tc.code)
			}))
			defer server.Close()
			err := run(context.Background(), testLogger(), []string{"healthcheck", server.URL + "/healthz"})
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("healthcheck error %v, want %q", err, tc.want)
			}
		})
	}
	if err := run(context.Background(), testLogger(), []string{"healthcheck", ":not-a-url"}); err == nil {
		t.Fatal("invalid healthcheck URL was accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, testLogger(), []string{"healthcheck", "http://127.0.0.1:1/healthz"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled healthcheck: %v", err)
	}
}

func setupServerTest(t *testing.T) {
	t.Helper()
	if os.Getenv("DATABASE_URL") == "" {
		t.Fatal("DATABASE_URL is required")
	}
	t.Setenv("REGISTRATION_ENABLED", "false")
	t.Setenv("APP_BASE_URL", "https://frifim.example.test")
	t.Setenv("AUTH_ALLOW_INSECURE_HTTP", "false")
	t.Setenv("SMTP_ADDR", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("SMTP_USERNAME", "")
	t.Setenv("SMTP_PASSWORD", "")
	t.Setenv("SMTP_STARTTLS", "true")
}

func TestServerCommands(t *testing.T) {
	setupServerTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, args := range [][]string{{"migrate", "status"}, {"migrate", "up"}} {
		if err := run(ctx, testLogger(), args); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if err := run(ctx, testLogger(), []string{"migrate", "unknown"}); err == nil || !strings.Contains(err.Error(), "unknown migration command") {
		t.Fatalf("invalid migration: %v", err)
	}
	if err := run(ctx, testLogger(), []string{"unknown"}); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatalf("invalid command: %v", err)
	}
	if err := run(ctx, testLogger(), []string{"user", "reset-password", "recipient@example.test"}); err == nil || !strings.Contains(err.Error(), "SMTP must be configured") {
		t.Fatalf("reset without SMTP: %v", err)
	}
	t.Setenv("SMTP_ADDR", "127.0.0.1:1")
	t.Setenv("SMTP_FROM", "frifim@example.test")
	// No connection is attempted: a nonexistent account cannot request a reset.
	if err := run(ctx, testLogger(), []string{"user", "reset-password", strings.ToLower(rand.Text()) + "@example.test"}); !errors.Is(err, auth.ErrCredentials) {
		t.Fatalf("reset for nonexistent account: %v", err)
	}
}

func TestServerBindFailure(t *testing.T) {
	setupServerTest(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	t.Setenv("HTTP_ADDR", listener.Addr().String())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run(ctx, testLogger(), nil); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("occupied server address: %v", err)
	}
}

// listeningLog captures the actual address after the server binds its socket.
// The listener stays open, so another process cannot claim the test port.
type listeningLog struct {
	address chan string
}

func (log listeningLog) Write(data []byte) (int, error) {
	var entry struct {
		Message string `json:"msg"`
		Address string `json:"addr"`
	}
	if err := json.Unmarshal(data, &entry); err != nil {
		return 0, err
	}
	if entry.Message == "listening" {
		log.address <- entry.Address
	}
	return len(data), nil
}

func TestGracefulServerShutdown(t *testing.T) {
	setupServerTest(t)
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	addressLog := listeningLog{address: make(chan string, 1)}
	logger := slog.New(slog.NewJSONHandler(addressLog, nil))
	done := make(chan error, 1)
	go func() { done <- run(ctx, logger, nil) }()
	var address string
	select {
	case address = <-addressLog.address:
	case err := <-done:
		t.Fatalf("server exited during startup: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not bind an address")
	}
	// Wait for the actual health handler to respond before cancelling its context.
	client := http.Client{Timeout: 200 * time.Millisecond}
	defer client.CloseIdleConnections()
	started := false
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			t.Fatalf("server exited during startup: %v", err)
		default:
		}
		response, err := client.Get("http://" + address + "/healthz")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusNoContent {
				started = true
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !started {
		t.Fatal("server never responded to its health check")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("graceful shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}
