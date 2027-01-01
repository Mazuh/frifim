package http

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Mazuh/frifim/internal/assets"
	"github.com/Mazuh/frifim/internal/i18n"
)

type Options struct {
	RegistrationEnabled bool
	SecureCookies       bool
}

func New(logger *slog.Logger, check func(context.Context) error, accounts Accounts, options Options) http.Handler {
	mux := http.NewServeMux()
	a := &application{logger: logger, accounts: accounts, options: options, catalog: i18n.NewCatalog(), limiter: newLimiter()}
	pages := http.NewServeMux()
	pages.HandleFunc("GET /{$}", a.home)
	pages.HandleFunc("POST /appearance", a.appearance)
	pages.HandleFunc("POST /login", a.login)
	pages.HandleFunc("GET /signup", a.signup)
	pages.HandleFunc("POST /signup", a.signup)
	pages.HandleFunc("GET /signup/verify", a.verify)
	pages.HandleFunc("POST /signup/verify", a.verify)
	pages.HandleFunc("GET /reset", a.reset)
	pages.HandleFunc("POST /reset", a.reset)
	pages.HandleFunc("GET /account", a.account)
	pages.HandleFunc("POST /account", a.account)
	pages.HandleFunc("POST /account/password", a.changePassword)
	pages.HandleFunc("POST /logout", a.logout)
	pages.HandleFunc("POST /logout-all", a.logout)
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// On a non-secure LAN origin Chrome omits Fetch Metadata and sends
		// Origin: null for navigations with Referrer-Policy: no-referrer.
		// Only explicit HTTP development mode may fall back to the form CSRF token.
		if !options.SecureCookies && r.Header.Get("Origin") == "null" && r.Header.Get("Sec-Fetch-Site") == "" {
			pages.ServeHTTP(w, r)
			return
		}
		page := a.publicPage(w, r)
		if r.URL.Path == "/signup/verify" || r.URL.Path == "/reset" {
			a.applyLanguageHint(&page, r)
		}
		a.renderInfo(w, r, page, http.StatusForbidden, page.Locale.RequestExpired, false)
	}))
	mux.Handle("/", a.securityHeaders(protection.Handler(pages)))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(assets.Files())))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := check(ctx); err != nil {
			logger.ErrorContext(ctx, "database health check", "error", err)
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
