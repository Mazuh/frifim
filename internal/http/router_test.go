package http

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	handler := New(slog.Default(), func(context.Context) error { return nil })
	for _, tc := range []struct {
		path, content string
		code          int
	}{
		{"/", "Hello World", 200}, {"/assets/app.css", ".text-2xl", 200}, {"/assets/htmx.min.js", "htmx", 200}, {"/healthz", "", 204}, {"/missing", "", 404},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.content) {
				t.Fatalf("status %d, expected %d and %q", w.Code, tc.code, tc.content)
			}
		})
	}
}

func TestHomeLanguages(t *testing.T) {
	handler := New(slog.Default(), func(context.Context) error { return nil })
	for _, tc := range []struct {
		name, acceptLanguage, locale, content string
	}{
		{"default", "", "en-US", "Hello World"},
		{"English", "en-US", "en-US", "Hello World"},
		{"Brazilian Portuguese", "pt-BR", "pt-BR", "Olá, mundo"},
		{"European Spanish", "es-ES", "es-ES", "Hola, mundo"},
		{"language preference", "en-US;q=0.5, es-ES;q=0.9", "es-ES", "Hola, mundo"},
		{"unsupported language", "ja-JP", "en-US", "Hello World"},
		{"malformed header", "invalid language header", "en-US", "Hello World"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Accept-Language", tc.acceptLanguage)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", w.Code)
			}
			if got := w.Header().Get("Content-Language"); got != tc.locale {
				t.Errorf("Content-Language = %q, want %q", got, tc.locale)
			}
			if got := w.Header().Get("Vary"); got != "Accept-Language" {
				t.Errorf("Vary = %q, want Accept-Language", got)
			}
			if body := w.Body.String(); !strings.Contains(body, `<html lang="`+tc.locale+`">`) || !strings.Contains(body, tc.content) {
				t.Errorf("unexpected HTML: %s", body)
			}
		})
	}
}
