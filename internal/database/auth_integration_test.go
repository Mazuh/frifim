//go:build integration

package database

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Mazuh/frifim/internal/auth"
	"github.com/Mazuh/frifim/internal/i18n"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type captureMail struct{ to, subject, body string }

func (m *captureMail) Send(_ context.Context, to, subject, body string) error {
	m.to = to
	m.subject = subject
	m.body = body
	return nil
}
func (m *captureMail) link(t *testing.T) *url.URL {
	t.Helper()
	for _, line := range strings.Split(m.body, "\n") {
		if strings.HasPrefix(line, "https://frifim.example.test/") {
			parsed, err := url.Parse(line)
			if err != nil {
				t.Fatal(err)
			}
			return parsed
		}
	}
	t.Fatal("email missing link")
	return nil
}

func (m *captureMail) token(t *testing.T) string {
	t.Helper()
	return m.link(t).Query().Get("token")
}

func newAccountFixture(t *testing.T) (context.Context, *pgxpool.Pool, *auth.Service, *captureMail, string) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool, err := Open(ctx, dsn, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	email := "frifim-test-" + hex.EncodeToString(random[:]) + "@example.test"
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DELETE FROM users WHERE email = $1", email); err != nil {
			t.Error(err)
		}
		if _, err := pool.Exec(cleanup, "DELETE FROM account_tokens WHERE email = $1", email); err != nil {
			t.Error(err)
		}
	})
	mailer := &captureMail{}
	svc, err := auth.New(ctx, pool, mailer, "https://frifim.example.test")
	if err != nil {
		t.Fatal(err)
	}
	return ctx, pool, svc, mailer, email
}

func TestAccountLifecycle(t *testing.T) {
	ctx, pool, svc, mailer, email := newAccountFixture(t)
	locale := i18n.NewCatalog().Match("pt-BR")
	if err := svc.BeginSignup(ctx, " "+strings.ToUpper(email)+" ", locale); err != nil {
		t.Fatal(err)
	}
	if mailer.to != email {
		t.Fatalf("email recipient = %q", mailer.to)
	}
	if mailer.subject != locale.VerifySubject || !strings.Contains(mailer.body, locale.VerifyEmail) || mailer.link(t).Query().Get("lang") != "pt-BR" {
		t.Fatal("signup email did not use the requested locale")
	}
	var userID string
	if err := pool.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&userID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("unverified user exists: %v", err)
	}
	signup := mailer.token(t)
	for range 2 {
		if got, err := svc.SignupEmail(ctx, signup); err != nil || got != email {
			t.Fatalf("signup token GET = %q, %v", got, err)
		}
	}
	prefs := auth.Preferences{DisplayName: "Review test", Locale: "pt-BR", Theme: "dark"}
	password := "an original household passphrase"
	// Two concurrent submissions of one token can create exactly one account.
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- svc.CompleteSignup(ctx, signup, password, prefs, true) }()
	}
	first, second := <-results, <-results
	if !((first == nil && errors.Is(second, auth.ErrToken)) || (second == nil && errors.Is(first, auth.ErrToken))) {
		t.Fatalf("signup race: %v / %v", first, second)
	}
	if _, err := svc.SignupEmail(ctx, signup); !errors.Is(err, auth.ErrToken) {
		t.Fatalf("used signup token: %v", err)
	}
	if _, err := svc.SignIn(ctx, email, "wrong"); !errors.Is(err, auth.ErrCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
	a, err := svc.SignIn(ctx, email, password)
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.SignIn(ctx, strings.ToUpper(email), password)
	if err != nil {
		t.Fatal(err)
	}
	if a.Token == b.Token || time.Until(a.ExpiresAt) < 29*24*time.Hour {
		t.Fatal("unexpected session lifetimes or tokens")
	}
	user, err := svc.Authenticate(ctx, a.Token)
	if err != nil || user.Locale != "pt-BR" || user.Theme != "dark" {
		t.Fatalf("authenticate: %+v, %v", user, err)
	}
	updated, err := svc.UpdatePreferences(ctx, user, auth.Preferences{DisplayName: "New name", Theme: "system"})
	if err != nil || updated.Locale != "" || updated.DisplayName != "New name" {
		t.Fatalf("preferences: %+v, %v", updated, err)
	}
	if err := svc.SignOut(ctx, a.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, a.Token); !errors.Is(err, auth.ErrSession) {
		t.Fatalf("signed-out session: %v", err)
	}
	if _, err := svc.Authenticate(ctx, b.Token); err != nil {
		t.Fatal(err)
	}
	if err := svc.SignOutAll(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, b.Token); !errors.Is(err, auth.ErrSession) {
		t.Fatalf("global logout: %v", err)
	}
	c, err := svc.SignIn(ctx, email, password)
	if err != nil {
		t.Fatal(err)
	}
	newPassword := "a newer household passphrase"
	if err := svc.ChangePassword(ctx, user, password, newPassword); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Authenticate(ctx, c.Token); !errors.Is(err, auth.ErrSession) {
		t.Fatalf("password-change session: %v", err)
	}
	if _, err := svc.SignIn(ctx, email, password); !errors.Is(err, auth.ErrCredentials) {
		t.Fatalf("old password: %v", err)
	}
	d, err := svc.SignIn(ctx, email, newPassword)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RequestReset(ctx, email); err != nil {
		t.Fatal(err)
	}
	if mailer.subject != "Reset your Frifim password" || mailer.link(t).Query().Get("lang") != "" {
		t.Fatal("automatic account preference should use the default email language and allow browser language on the reset page")
	}
	oldReset := mailer.token(t)
	if err := svc.RequestReset(ctx, email); err != nil {
		t.Fatal(err)
	}
	reset := mailer.token(t)
	if err := svc.CheckReset(ctx, oldReset); !errors.Is(err, auth.ErrToken) {
		t.Fatalf("superseded reset token: %v", err)
	}
	for range 2 {
		if err := svc.CheckReset(ctx, reset); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Authenticate(ctx, d.Token); err != nil {
		t.Fatal("requesting reset should not revoke sessions")
	}
	if err := svc.ResetPassword(ctx, reset, password); err != nil {
		t.Fatal(err)
	}
	if err := svc.ResetPassword(ctx, reset, newPassword); !errors.Is(err, auth.ErrToken) {
		t.Fatalf("reset replay: %v", err)
	}
	if _, err := svc.Authenticate(ctx, d.Token); !errors.Is(err, auth.ErrSession) {
		t.Fatalf("reset session: %v", err)
	}
	if _, err := svc.SignIn(ctx, email, password); err != nil {
		t.Fatal(err)
	}
}
