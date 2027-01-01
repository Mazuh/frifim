package config

import (
	"fmt"
	"net"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr                                           string
	DatabaseURL                                    string
	MaxConns                                       int32
	ReadTimeout                                    time.Duration
	ReadHeaderTimeout                              time.Duration
	WriteTimeout                                   time.Duration
	IdleTimeout                                    time.Duration
	ShutdownTimeout                                time.Duration
	StartupTimeout                                 time.Duration
	RegistrationEnabled                            bool
	AppBaseURL                                     string
	SecureCookies                                  bool
	SMTPAddr, SMTPFrom, SMTPUsername, SMTPPassword string
	SMTPStartTLS                                   bool
}

func Load() (Config, error) {
	c := Config{Addr: value("HTTP_ADDR", ":8080"), DatabaseURL: os.Getenv("DATABASE_URL")}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	n, err := strconv.ParseInt(value("DB_MAX_CONNS", "4"), 10, 32)
	if err != nil || n < 1 {
		return c, fmt.Errorf("DB_MAX_CONNS must be a positive integer")
	}
	c.MaxConns = int32(n)
	for _, setting := range []struct {
		key, fallback string
		target        *time.Duration
	}{
		{"HTTP_READ_TIMEOUT", "10s", &c.ReadTimeout}, {"HTTP_READ_HEADER_TIMEOUT", "5s", &c.ReadHeaderTimeout},
		{"HTTP_WRITE_TIMEOUT", "30s", &c.WriteTimeout}, {"HTTP_IDLE_TIMEOUT", "60s", &c.IdleTimeout},
		{"SHUTDOWN_TIMEOUT", "10s", &c.ShutdownTimeout}, {"DB_STARTUP_TIMEOUT", "15s", &c.StartupTimeout},
	} {
		d, err := time.ParseDuration(value(setting.key, setting.fallback))
		if err != nil || d <= 0 {
			return c, fmt.Errorf("%s must be a positive duration", setting.key)
		}
		*setting.target = d
	}
	for _, setting := range []struct {
		key, fallback string
		target        *bool
	}{
		{"REGISTRATION_ENABLED", "false", &c.RegistrationEnabled},
		{"SMTP_STARTTLS", "true", &c.SMTPStartTLS},
	} {
		parsed, err := strconv.ParseBool(value(setting.key, setting.fallback))
		if err != nil {
			return c, fmt.Errorf("%s must be a boolean", setting.key)
		}
		*setting.target = parsed
	}
	allowHTTP, err := strconv.ParseBool(value("AUTH_ALLOW_INSECURE_HTTP", "false"))
	if err != nil {
		return c, fmt.Errorf("AUTH_ALLOW_INSECURE_HTTP must be a boolean")
	}
	c.AppBaseURL = strings.TrimRight(value("APP_BASE_URL", "https://localhost:8080"), "/")
	base, err := url.Parse(c.AppBaseURL)
	if err != nil || base.Hostname() == "" || base.User != nil || base.Path != "" || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" || (base.Scheme != "https" && !(allowHTTP && base.Scheme == "http")) {
		return c, fmt.Errorf("APP_BASE_URL must be an HTTPS origin (HTTP requires AUTH_ALLOW_INSECURE_HTTP)")
	}
	c.SecureCookies = base.Scheme == "https"
	c.SMTPAddr = os.Getenv("SMTP_ADDR")
	c.SMTPFrom = os.Getenv("SMTP_FROM")
	c.SMTPUsername = os.Getenv("SMTP_USERNAME")
	c.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	if c.RegistrationEnabled && c.SMTPAddr == "" {
		return c, fmt.Errorf("SMTP_ADDR is required when registration is enabled")
	}
	if c.SMTPAddr != "" {
		if os.Getenv("APP_BASE_URL") == "" {
			return c, fmt.Errorf("APP_BASE_URL is required for account email links")
		}
		host, port, err := net.SplitHostPort(c.SMTPAddr)
		if err != nil || host == "" || port == "" {
			return c, fmt.Errorf("SMTP_ADDR must be host:port")
		}
		from, err := mail.ParseAddress(c.SMTPFrom)
		if err != nil || from.Name != "" || from.Address != c.SMTPFrom {
			return c, fmt.Errorf("SMTP_FROM must be an email address")
		}
		if (c.SMTPUsername == "") != (c.SMTPPassword == "") || (c.SMTPUsername != "" && !c.SMTPStartTLS) {
			return c, fmt.Errorf("SMTP authentication requires username, password and STARTTLS")
		}
		if !c.SMTPStartTLS && !allowHTTP {
			return c, fmt.Errorf("SMTP without STARTTLS requires development HTTP mode")
		}
	}
	return c, nil
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
