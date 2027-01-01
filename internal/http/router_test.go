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
	handler := New(slog.Default(), func(context.Context) error { return nil }, nil, Options{})
	for _, tc := range []struct {
		path, content string
		code          int
	}{
		{"/", "Welcome back", 200}, {"/assets/app.css", ".auth-layout", 200}, {"/assets/htmx.min.js", "htmx", 200}, {"/healthz", "", 204}, {"/missing", "", 404},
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
	handler := New(slog.Default(), func(context.Context) error { return nil }, nil, Options{})
	for _, tc := range []struct {
		name, acceptLanguage, locale, content string
	}{
		{"default", "", "en-US", "Welcome back"},
		{"English", "en-US", "en-US", "Welcome back"},
		{"Brazilian Portuguese", "pt-BR", "pt-BR", "Bem-vindo de volta"},
		{"European Spanish", "es-ES", "es-ES", "Te damos la bienvenida de nuevo"},
		{"language preference", "en-US;q=0.5, es-ES;q=0.9", "es-ES", "Te damos la bienvenida de nuevo"},
		{"unsupported language", "ja-JP", "en-US", "Welcome back"},
		{"malformed header", "invalid language header", "en-US", "Welcome back"},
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
			if got := w.Header().Get("Vary"); !strings.Contains(got, "Accept-Language") {
				t.Errorf("Vary = %q, want Accept-Language", got)
			}
			if body := w.Body.String(); !strings.Contains(body, `<html lang="`+tc.locale+`"`) || !strings.Contains(body, tc.content) {
				t.Errorf("unexpected HTML: %s", body)
			}
		})
	}
}

func TestAuthenticationProtection(t *testing.T) {
	handler := New(slog.Default(), func(context.Context) error { return nil }, nil, Options{SecureCookies: true})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `hx-history="false"`) {
		t.Fatalf("private page protections missing: %d", w.Code)
	}
	var csrf *http.Cookie
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "__Host-frifim_csrf" {
			csrf = cookie
		}
	}
	if csrf == nil || !csrf.Secure || !csrf.HttpOnly || csrf.SameSite != http.SameSiteLaxMode || !strings.Contains(w.Body.String(), csrf.Value) {
		t.Fatal("CSRF cookie/form missing or insecure")
	}
	for _, path := range []string{"/login", "/appearance", "/reset", "/signup/verify"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader("csrf=wrong"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.AddCookie(csrf)
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: expected CSRF rejection, got %d", path, w.Code)
		}
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/signup", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("closed registration returned %d", w.Code)
	}
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/account", nil))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatal("anonymous account page was not redirected")
	}
	w = httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("csrf="+csrf.Value))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Origin", "https://unrelated.example")
	r.AddCookie(csrf)
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-origin POST returned %d", w.Code)
	}
}

func TestDevelopmentCSRFWithNullOrigin(t *testing.T) {
	handler := New(slog.Default(), func(context.Context) error { return nil }, nil, Options{})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var csrf *http.Cookie
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_csrf" {
			csrf = cookie
		}
	}
	if csrf == nil {
		t.Fatal("missing CSRF cookie")
	}
	for _, tc := range []struct {
		token string
		want  int
	}{{csrf.Value, http.StatusSeeOther}, {"wrong", http.StatusForbidden}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/appearance", strings.NewReader("csrf="+tc.token+"&theme=dark&locale=es-ES"))
		r.Header.Set("Origin", "null")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.AddCookie(csrf)
		handler.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("development Origin: null form status = %d, want %d", w.Code, tc.want)
		}
	}
}
