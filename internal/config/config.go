package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr              string
	DatabaseURL       string
	MaxConns          int32
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	StartupTimeout    time.Duration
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
	return c, nil
}

func value(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
