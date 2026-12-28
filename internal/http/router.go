package http

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/Mazuh/frifim/internal/assets"
	"github.com/Mazuh/frifim/internal/i18n"
	"github.com/Mazuh/frifim/internal/views"
)

func New(logger *slog.Logger, check func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	catalog := i18n.NewCatalog()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		locale := catalog.Match(r.Header.Get("Accept-Language"))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Language", locale.Tag.String())
		w.Header().Add("Vary", "Accept-Language")
		if err := views.Home(locale).Render(r.Context(), w); err != nil {
			logger.ErrorContext(r.Context(), "render home", "error", err)
		}
	})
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
