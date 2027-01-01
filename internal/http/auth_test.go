package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Mazuh/frifim/internal/auth"
	"github.com/Mazuh/frifim/internal/i18n"
)

// routeStub lets the web tests exercise application errors without a database.
type routeStub struct {
	verificationStub
	lookupErr, operationErr error
	calls                   int
}

func (s *routeStub) BeginSignup(context.Context, string, i18n.Locale) error {
	s.calls++
	return s.operationErr
}
func (s *routeStub) SignIn(context.Context, string, string) (auth.Session, error) {
	s.calls++
	return auth.Session{}, s.operationErr
}
func (s *routeStub) SignupEmail(ctx context.Context, token string) (string, error) {
	if s.lookupErr != nil {
		return "", s.lookupErr
	}
	return s.verificationStub.SignupEmail(ctx, token)
}
func (s *routeStub) CompleteSignup(context.Context, string, string, auth.Preferences, bool) error {
	s.calls++
	return s.operationErr
}
func (s *routeStub) CheckReset(ctx context.Context, token string) error {
	if s.lookupErr != nil {
		return s.lookupErr
	}
	return s.verificationStub.CheckReset(ctx, token)
}
func (s *routeStub) ResetPassword(context.Context, string, string) error {
	s.calls++
	return s.operationErr
}
func (s *routeStub) Authenticate(ctx context.Context, token string) (auth.Account, error) {
	if s.lookupErr != nil {
		return auth.Account{}, s.lookupErr
	}
	return s.verificationStub.Authenticate(ctx, token)
}
func (s *routeStub) UpdatePreferences(context.Context, auth.Account, auth.Preferences) (auth.Account, error) {
	s.calls++
	return auth.Account{}, s.operationErr
}
func (s *routeStub) ChangePassword(context.Context, auth.Account, string, string) error {
	s.calls++
	return s.operationErr
}
func (s *routeStub) SignOut(context.Context, string) error {
	s.calls++
	return s.operationErr
}
func (s *routeStub) SignOutAll(context.Context, auth.Account) error {
	s.calls++
	return s.operationErr
}

func testWebHandler(accounts Accounts) http.Handler {
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), func(context.Context) error { return nil }, accounts, Options{RegistrationEnabled: true})
}

func testForm(t *testing.T, handler http.Handler, path string, csrf *http.Cookie, authenticated bool, values url.Values) *httptest.ResponseRecorder {
	t.Helper()
	values.Set("csrf", csrf.Value)
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(csrf)
	if authenticated {
		r.AddCookie(&http.Cookie{Name: "frifim_session", Value: "test-session"})
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func csrfCookie(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_csrf" {
			return cookie
		}
	}
	t.Fatal("missing CSRF cookie")
	return nil
}

func validTestForm(email string) url.Values {
	return url.Values{
		"email":           {email},
		"token":           {"issued-token"},
		"password":        {"a strong new password"},
		"confirmPassword": {"a strong new password"},
		"currentPassword": {"wrong password"},
		"displayName":     {"Beta"},
		"theme":           {"system"},
		"beta":            {"yes"},
	}
}

func TestAuthenticationFailureResponses(t *testing.T) {
	const privateError = "private database outage information"
	outage := errors.New(privateError)
	for _, tc := range []struct {
		name, path              string
		lookupErr, operationErr error
		authenticated           bool
		want                    int
	}{
		{"signup mail failure", "/signup", nil, auth.ErrDelivery, false, http.StatusOK},
		{"signup database failure", "/signup", nil, outage, false, http.StatusServiceUnavailable},
		{"login database failure", "/login", nil, outage, false, http.StatusServiceUnavailable},
		{"verification lookup failure", "/signup/verify", outage, nil, false, http.StatusServiceUnavailable},
		{"verification completion failure", "/signup/verify", nil, outage, false, http.StatusServiceUnavailable},
		{"verification concurrently consumed", "/signup/verify", nil, auth.ErrToken, false, http.StatusBadRequest},
		{"reset lookup failure", "/reset", outage, nil, false, http.StatusServiceUnavailable},
		{"reset failure", "/reset", nil, outage, false, http.StatusServiceUnavailable},
		{"reset concurrently consumed", "/reset", nil, auth.ErrToken, false, http.StatusBadRequest},
		{"account session lookup failure", "/account", outage, nil, true, http.StatusServiceUnavailable},
		{"account update failure", "/account", nil, outage, true, http.StatusServiceUnavailable},
		{"password change failure", "/account/password", nil, outage, true, http.StatusServiceUnavailable},
		{"logout failure", "/logout", nil, outage, true, http.StatusServiceUnavailable},
		{"global logout failure", "/logout-all", nil, outage, true, http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accounts := &routeStub{lookupErr: tc.lookupErr, operationErr: tc.operationErr}
			handler := testWebHandler(accounts)
			csrf := csrfCookie(t, handler)
			form := validTestForm("recipient@example.test")
			w := testForm(t, handler, tc.path, csrf, tc.authenticated, form)
			if w.Code != tc.want {
				t.Fatalf("status %d, want %d", w.Code, tc.want)
			}
			if strings.Contains(w.Body.String(), privateError) {
				t.Fatal("internal error exposed to browser")
			}
			if tc.operationErr == auth.ErrDelivery && !strings.Contains(w.Body.String(), "Check your email") {
				t.Fatal("SMTP failure disclosed account state")
			}
		})
	}
}

func TestAuthRateLimits(t *testing.T) {
	for _, tc := range []struct {
		path          string
		maximum       int
		authenticated bool
		fail          error
		want          int
	}{
		{"/login", 10, false, auth.ErrCredentials, http.StatusUnauthorized},
		{"/signup", 4, false, auth.ErrDelivery, http.StatusOK},
		{"/signup/verify", 20, false, auth.ErrInvalidInput, http.StatusBadRequest},
		{"/reset", 20, false, auth.ErrPassword, http.StatusBadRequest},
		{"/account/password", 10, true, auth.ErrCredentials, http.StatusBadRequest},
	} {
		t.Run(tc.path, func(t *testing.T) {
			accounts := &routeStub{operationErr: tc.fail}
			handler := testWebHandler(accounts)
			csrf := csrfCookie(t, handler)
			for i := 0; i <= tc.maximum; i++ {
				email := "recipient@example.test"
				if i%2 == 0 {
					email = strings.ToUpper(email)
				}
				form := validTestForm(email)
				w := testForm(t, handler, tc.path, csrf, tc.authenticated, form)
				want := tc.want
				if i == tc.maximum {
					want = http.StatusTooManyRequests
				}
				if w.Code != want {
					t.Fatalf("attempt %d gave %d, want %d", i+1, w.Code, want)
				}
			}
			if accounts.calls != tc.maximum {
				t.Fatalf("rate-limited operation executed %d times, want %d", accounts.calls, tc.maximum)
			}
		})
	}
}
