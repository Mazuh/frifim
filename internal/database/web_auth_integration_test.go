//go:build integration

package database

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Mazuh/frifim/internal/auth"
	web "github.com/Mazuh/frifim/internal/http"
)

const testOrigin = "https://frifim.example.test"

type testBrowser struct {
	t        *testing.T
	handler  http.Handler
	jar      *cookiejar.Jar
	language string
}

func newTestBrowser(t *testing.T, handler http.Handler) *testBrowser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &testBrowser{t: t, handler: handler, jar: jar, language: "en-US"}
}

func (b *testBrowser) cookie(name string) string {
	b.t.Helper()
	origin, err := url.Parse(testOrigin)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, cookie := range b.jar.Cookies(origin) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

func (b *testBrowser) request(method, path string, form url.Values, want int) *httptest.ResponseRecorder {
	b.t.Helper()
	var body io.Reader
	if method == http.MethodPost {
		csrf := b.cookie("__Host-frifim_csrf")
		if csrf == "" {
			b.t.Fatal("form submission needs a CSRF cookie")
		}
		form.Set("csrf", csrf)
		body = strings.NewReader(form.Encode())
	}
	r := httptest.NewRequest(method, testOrigin+path, body)
	r.Header.Set("Accept-Language", b.language)
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", testOrigin)
	}
	for _, cookie := range b.jar.Cookies(r.URL) {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	b.handler.ServeHTTP(w, r)
	response := w.Result()
	b.jar.SetCookies(r.URL, response.Cookies())
	response.Body.Close()
	if w.Code != want {
		b.t.Fatalf("%s %s: got status %d, want %d", method, r.URL.Path, w.Code, want)
	}
	return w
}

func (b *testBrowser) get(path string, want int) *httptest.ResponseRecorder {
	b.t.Helper()
	return b.request(http.MethodGet, path, nil, want)
}

func (b *testBrowser) post(path string, form url.Values, want int) *httptest.ResponseRecorder {
	b.t.Helper()
	return b.request(http.MethodPost, path, form, want)
}

func (b *testBrowser) signIn(email, password string) string {
	b.t.Helper()
	b.get("/", http.StatusOK)
	w := b.post("/login", url.Values{"email": {email}, "password": {password}}, http.StatusSeeOther)
	if w.Header().Get("Location") != "/account" {
		b.t.Fatal("login did not redirect to account")
	}
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "__Host-frifim_session" && cookie.Value != "" {
			if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.MaxAge < 29*24*60*60 {
				b.t.Fatal("session cookie missing security attributes or expiry")
			}
			b.get("/account", http.StatusOK)
			return cookie.Value
		}
	}
	b.t.Fatal("login did not issue a session cookie")
	return ""
}

func TestWebAccountLifecycle(t *testing.T) {
	ctx, _, svc, mailer, email := newAccountFixture(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := web.New(logger, func(context.Context) error { return nil }, svc, web.Options{RegistrationEnabled: true, SecureCookies: true})
	browser := newTestBrowser(t, handler)
	browser.get("/", http.StatusOK)
	browser.post("/appearance", url.Values{"locale": {"xx"}, "theme": {"system"}}, http.StatusBadRequest)
	browser.post("/appearance", url.Values{"locale": {"es-ES"}, "theme": {"dark"}}, http.StatusSeeOther)
	page := browser.get("/", http.StatusOK)
	if page.Header().Get("Content-Language") != "es-ES" || !strings.Contains(page.Body.String(), `data-theme="dark"`) {
		t.Fatal("public preferences did not persist across requests")
	}
	browser.post("/appearance", url.Values{"locale": {""}, "theme": {"system"}}, http.StatusSeeOther)
	browser.language = "es-ES"
	browser.get("/signup", http.StatusOK)
	browser.post("/signup", url.Values{"email": {"not an email"}}, http.StatusBadRequest)
	browser.post("/signup", url.Values{"email": {" " + strings.ToUpper(email) + " "}}, http.StatusOK)
	if mailer.to != email || mailer.subject != "Termina de crear tu cuenta de Frifim" || mailer.link(t).Query().Get("lang") != "es-ES" {
		t.Fatal("verification email had the wrong recipient or language")
	}
	signupToken := mailer.token(t)
	verifyPath := mailer.link(t).RequestURI()
	browser = newTestBrowser(t, handler)
	const password = "web account initial passphrase"
	const changed = "web account changed passphrase"
	const recovered = "web account recovered passphrase"
	browser.get("/", http.StatusOK)
	browser.post("/login", url.Values{"email": {email}, "password": {password}}, http.StatusUnauthorized)
	browser.get("/signup/verify?token=invalid", http.StatusBadRequest)
	page = browser.get(verifyPath, http.StatusOK)
	if page.Header().Get("Content-Language") != "es-ES" || !strings.Contains(page.Body.String(), `action="/signup/verify?lang=es-ES"`) {
		t.Fatal("verification link did not preserve the email language on another device")
	}
	verifiedUsername := `type="email" name="email" value="` + email + `" autocomplete="username" readonly`
	if !strings.Contains(page.Body.String(), verifiedUsername) {
		t.Fatal("verified email was not rendered as a read-only username for password managers")
	}
	browser.get(verifyPath, http.StatusOK)
	signup := url.Values{"token": {signupToken}, "email": {"unverified@example.test"}, "displayName": {"Beta account"}, "locale": {"pt-BR"}, "theme": {"dark"}, "beta": {"yes"}, "password": {password}, "confirmPassword": {"mismatch"}}
	page = browser.post("/signup/verify?lang=es-ES", signup, http.StatusBadRequest)
	if page.Header().Get("Content-Language") != "pt-BR" || browser.cookie("__Host-frifim_locale") != "" {
		t.Fatal("signup error did not use the selected language without persisting it")
	}
	if !strings.Contains(page.Body.String(), verifiedUsername) {
		t.Fatal("signup error replaced the verified email with the submitted value")
	}
	signup.Set("email", email)
	signup.Set("password", "short")
	signup.Set("confirmPassword", "short")
	browser.post("/signup/verify", signup, http.StatusBadRequest)
	signup.Set("password", password)
	signup.Set("confirmPassword", password)
	signup.Del("beta")
	browser.post("/signup/verify", signup, http.StatusBadRequest)
	signup.Set("beta", "yes")
	browser.post("/signup/verify", signup, http.StatusSeeOther)
	page = browser.get("/?notice=created", http.StatusOK)
	if page.Header().Get("Content-Language") != "pt-BR" || browser.cookie("__Host-frifim_locale") != "pt-BR" {
		t.Fatal("signup confirmation did not use the selected language")
	}
	browser.get(verifyPath, http.StatusBadRequest)
	firstToken := browser.signIn(email, password)
	other := newTestBrowser(t, handler)
	otherToken := other.signIn(email, password)
	if firstToken == otherToken {
		t.Fatal("separate devices share a token")
	}
	browser.get("/", http.StatusSeeOther)
	page = browser.get("/account", http.StatusOK)
	if page.Header().Get("Content-Language") != "pt-BR" || !strings.Contains(page.Body.String(), `data-theme="dark"`) {
		t.Fatal("account preferences were not server rendered")
	}
	browser.post("/account", url.Values{"displayName": {" "}, "locale": {"pt-BR"}, "theme": {"dark"}}, http.StatusBadRequest)
	browser.post("/account", url.Values{"displayName": {"Updated beta"}, "locale": {"es-ES"}, "theme": {"light"}}, http.StatusSeeOther)
	page = other.get("/account?notice=saved", http.StatusOK)
	if page.Header().Get("Content-Language") != "es-ES" || !strings.Contains(page.Body.String(), `data-theme="light"`) || !strings.Contains(page.Body.String(), "Updated beta") {
		t.Fatal("preferences were not shared with the other session")
	}
	change := url.Values{"currentPassword": {"incorrect"}, "password": {changed}, "confirmPassword": {changed}}
	browser.post("/account/password", change, http.StatusBadRequest)
	change.Set("currentPassword", password)
	change.Set("confirmPassword", "mismatch")
	browser.post("/account/password", change, http.StatusBadRequest)
	change.Set("confirmPassword", changed)
	page = browser.post("/account/password", change, http.StatusSeeOther)
	if browser.cookie("__Host-frifim_session") != "" {
		t.Fatal("password change left browser session cookie")
	}
	other.get("/account", http.StatusSeeOther)
	page = browser.get(page.Header().Get("Location"), http.StatusOK)
	if page.Header().Get("Content-Language") != "pt-BR" || !strings.Contains(page.Body.String(), "Senha atualizada") {
		t.Fatal("password change confirmation should respect the explicit guest language")
	}
	browser.post("/login", url.Values{"email": {email}, "password": {password}}, http.StatusUnauthorized)
	current := browser.signIn(email, changed)
	browser.post("/login", url.Values{"email": {email}, "password": {changed}}, http.StatusSeeOther)
	if _, err := svc.Authenticate(ctx, current); !errors.Is(err, auth.ErrSession) {
		t.Fatal("relogin did not revoke previous browser session")
	}
	browser.get("/account", http.StatusOK)
	other.signIn(email, changed)
	browser.post("/logout", url.Values{}, http.StatusSeeOther)
	other.get("/account", http.StatusOK)
	browser.signIn(email, changed)
	browser.post("/logout-all", url.Values{}, http.StatusSeeOther)
	other.get("/account", http.StatusSeeOther)
	other.signIn(email, changed)
	if err := svc.RequestReset(ctx, email); err != nil {
		t.Fatal(err)
	}
	if mailer.subject != "Restablece tu contraseña de Frifim" || mailer.link(t).Query().Get("lang") != "es-ES" {
		t.Fatal("reset email did not use the saved account language")
	}
	resetToken := mailer.token(t)
	recovery := newTestBrowser(t, handler)
	recovery.get("/reset?token=invalid", http.StatusBadRequest)
	resetPath := mailer.link(t).RequestURI()
	page = recovery.get(resetPath, http.StatusOK)
	if page.Header().Get("Content-Language") != "es-ES" || !strings.Contains(page.Body.String(), `action="/reset?lang=es-ES"`) {
		t.Fatal("reset link did not preserve the account language")
	}
	recovery.get(resetPath, http.StatusOK)
	reset := url.Values{"token": {resetToken}, "password": {recovered}, "confirmPassword": {"mismatch"}}
	page = recovery.post("/reset?lang=es-ES", reset, http.StatusBadRequest)
	if page.Header().Get("Content-Language") != "es-ES" {
		t.Fatal("reset error did not preserve the link language")
	}
	reset.Set("confirmPassword", recovered)
	page = recovery.post("/reset?lang=es-ES", reset, http.StatusSeeOther)
	page = recovery.get(page.Header().Get("Location"), http.StatusOK)
	if page.Header().Get("Content-Language") != "es-ES" || recovery.cookie("__Host-frifim_locale") != "" {
		t.Fatal("reset confirmation did not preserve the link language without changing browser preferences")
	}
	other.get("/account", http.StatusSeeOther)
	recovery.get(resetPath, http.StatusBadRequest)
	recovery.signIn(email, recovered)
}
