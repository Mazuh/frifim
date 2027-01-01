package auth

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	email, err := NormalizeEmail("  My.Name+beta@EXAMPLE.COM  ")
	if err != nil || email != "my.name+beta@example.com" {
		t.Fatalf("normalize email = %q, %v", email, err)
	}
	for _, value := range []string{"", "Alice <alice@example.com>", "x@example.com\nBcc: other@example.com", "x y@example.com", "é@example.com", "K@example.com", "alice"} {
		if _, err := NormalizeEmail(value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}

func TestPasswordAndTokens(t *testing.T) {
	p := passwords{slots: make(chan struct{}, 2)}
	password := "a beautiful household passphrase"
	if !validPassword(password) || validPassword("short") || validPassword("passwordpassword") || validPassword(strings.Repeat("é", 600)) {
		t.Fatal("unexpected password validation")
	}
	one, err := p.hash(context.Background(), password)
	if err != nil {
		t.Fatal(err)
	}
	two, err := p.hash(context.Background(), password)
	if err != nil || one == two {
		t.Fatalf("password salt not randomized: %v", err)
	}
	for _, tc := range []struct {
		password string
		want     bool
	}{{password, true}, {"incorrect password", false}} {
		matched, err := p.verify(context.Background(), tc.password, one)
		if err != nil || matched != tc.want {
			t.Fatalf("verify = %t, %v", matched, err)
		}
	}
	token, digest, err := newToken()
	if err != nil {
		t.Fatal(err)
	}
	got, ok := tokenHash(token)
	if !ok || string(got) != string(digest) || len(digest) != 32 {
		t.Fatal("token hash mismatch")
	}
	if _, ok := tokenHash(token + "A"); ok {
		t.Fatal("accepted invalid token")
	}
}

func BenchmarkPasswordHash(b *testing.B) {
	p := passwords{slots: make(chan struct{}, 2)}
	for b.Loop() {
		if _, err := p.hash(context.Background(), "benchmark-only password"); err != nil {
			b.Fatal(err)
		}
	}
}
