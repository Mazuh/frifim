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

func TestAuthenticationConfig(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("REGISTRATION_ENABLED", "true")
	t.Setenv("SMTP_ADDR", "")
	if _, err := Load(); err == nil {
		t.Fatal("registration without SMTP should fail")
	}
	t.Setenv("SMTP_ADDR", "127.0.0.1:1025")
	t.Setenv("SMTP_FROM", "frifim@example.test")
	t.Setenv("SMTP_STARTTLS", "false")
	t.Setenv("APP_BASE_URL", "http://192.168.1.10:8080")
	t.Setenv("AUTH_ALLOW_INSECURE_HTTP", "false")
	if _, err := Load(); err == nil {
		t.Fatal("HTTP must require explicit development configuration")
	}
	t.Setenv("AUTH_ALLOW_INSECURE_HTTP", "true")
	cfg, err := Load()
	if err != nil || cfg.SecureCookies || !cfg.RegistrationEnabled {
		t.Fatalf("development auth config: %v", err)
	}
	t.Setenv("APP_BASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("SMTP must require explicit origin")
	}
	t.Setenv("APP_BASE_URL", "https://frifim.example.test")
	t.Setenv("AUTH_ALLOW_INSECURE_HTTP", "false")
	t.Setenv("SMTP_STARTTLS", "true")
	cfg, err = Load()
	if err != nil || !cfg.SecureCookies {
		t.Fatalf("production auth config: %v", err)
	}
}
