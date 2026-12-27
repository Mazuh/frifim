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
