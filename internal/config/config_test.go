package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("DB_MAX_CONNS", "4")
	if c, err := Load(); err != nil || c.MaxConns != 4 {
		t.Fatalf("configuration: %+v, %v", c, err)
	}
	t.Setenv("DB_MAX_CONNS", "0")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid pool size")
	}
	t.Setenv("DB_MAX_CONNS", "4")
	t.Setenv("HTTP_READ_TIMEOUT", "bad")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid timeout")
	}
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected missing database URL")
	}
}
