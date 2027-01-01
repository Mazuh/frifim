package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mazuh/frifim/internal/auth"
	"github.com/Mazuh/frifim/internal/config"
	"github.com/Mazuh/frifim/internal/database"
	web "github.com/Mazuh/frifim/internal/http"
	"github.com/Mazuh/frifim/internal/mail"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		client := http.Client{Timeout: 3 * time.Second}
		url := "http://127.0.0.1:8080/healthz"
		if len(os.Args) == 3 {
			url = os.Args[2]
		}
		res, err := client.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusNoContent {
			return fmt.Errorf("health check: %s", res.Status)
		}
		return nil
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	pool, err := database.Open(startup, cfg.DatabaseURL, cfg.MaxConns)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()
	if len(os.Args) == 3 && os.Args[1] == "migrate" {
		return database.Migrate(ctx, pool, os.Args[2])
	}
	if len(os.Args) != 1 && !(len(os.Args) == 4 && os.Args[1] == "user" && os.Args[2] == "reset-password") {
		return fmt.Errorf("usage: server [migrate up|down|status | healthcheck [URL] | user reset-password EMAIL]")
	}
	var mailer auth.Mailer
	if cfg.SMTPAddr != "" {
		mailer = mail.SMTP{Address: cfg.SMTPAddr, From: cfg.SMTPFrom, Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, StartTLS: cfg.SMTPStartTLS}
	}
	accounts, err := auth.New(ctx, pool, mailer, cfg.AppBaseURL)
	if err != nil {
		return err
	}
	if len(os.Args) == 4 {
		if mailer == nil {
			return fmt.Errorf("SMTP must be configured for password recovery")
		}
		if err := accounts.RequestReset(ctx, os.Args[3]); err != nil {
			return fmt.Errorf("request password reset: %w", err)
		}
		logger.Info("password reset email accepted")
		return nil
	}
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           web.New(logger, func(ctx context.Context) error { return database.Check(ctx, pool) }, accounts, web.Options{RegistrationEnabled: cfg.RegistrationEnabled, SecureCookies: cfg.SecureCookies}),
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	done := make(chan error, 1)
	go func() { logger.Info("listening", "addr", cfg.Addr); done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
