package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Mazuh/frifim/internal/auth"
)

type localeAccounts struct {
	routeStub
	user auth.Account
}

func (s *localeAccounts) Authenticate(context.Context, string) (auth.Account, error) {
	return s.user, nil
}

func localeRequest(handler http.Handler, method, path, language string, values url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(values.Encode()))
	r.Header.Set("Accept-Language", language)
	if method == http.MethodPost {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range cookies {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func assertLocalizedPage(t *testing.T, w *httptest.ResponseRecorder, status int, language, content string) {
	t.Helper()
	if w.Code != status || w.Header().Get("Content-Language") != language || !strings.Contains(w.Body.String(), `<html lang="`+language+`"`) || !strings.Contains(w.Body.String(), content) {
		t.Fatalf("expected %d, %s and %q; got %d, %s: %s", status, language, content, w.Code, w.Header().Get("Content-Language"), w.Body.String())
	}
}

func TestLanguagePreferencePrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, guest, account, browser, want, content string
		signedIn                                     bool
	}{
		{"guest explicit", "es-ES", "", "pt-BR", "es-ES", "Iniciar sesión", false},
		{"guest automatic", "", "", "pt-PT", "pt-BR", "Entrar", false},
		{"invalid cookie", "es-MX", "", "pt-BR", "pt-BR", "Entrar", false},
		{"account explicit", "pt-BR", "es-ES", "en-US", "es-ES", "Tu cuenta", true},
		{"account automatic", "es-ES", "", "pt-BR", "pt-BR", "Sua conta", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accounts := &localeAccounts{user: auth.Account{Locale: tc.account, Theme: "system"}}
			handler := testWebHandler(accounts)
			cookies := []*http.Cookie{{Name: "frifim_locale", Value: tc.guest}}
			path := "/"
			if tc.signedIn {
				path = "/account"
				cookies = append(cookies, &http.Cookie{Name: "frifim_session", Value: "test-session"})
			}
			w := localeRequest(handler, http.MethodGet, path, tc.browser, nil, cookies...)
			assertLocalizedPage(t, w, http.StatusOK, tc.want, tc.content)
			for _, option := range []struct{ code, name string }{{"en-US", "English (US)"}, {"pt-BR", "Português (Brasil)"}, {"es-ES", "Español (España)"}} {
				if !strings.Contains(w.Body.String(), `value="`+option.code+`" lang="`+option.code+`"`) || !strings.Contains(w.Body.String(), option.name) {
					t.Errorf("native language option missing: %s", option.code)
				}
			}
		})
	}
}

func TestSignupLanguageSelection(t *testing.T) {
	accounts := &localeAccounts{}
	handler := testWebHandler(accounts)
	path := "/signup/verify?lang=pt-BR"
	w := localeRequest(handler, http.MethodGet, path+"&token=issued-token", "en-US", nil)
	assertLocalizedPage(t, w, http.StatusOK, "pt-BR", "Conclua a criação da conta")
	if !strings.Contains(w.Body.String(), `action="/signup/verify?lang=pt-BR"`) || !strings.Contains(w.Body.String(), `value="" selected`) {
		t.Fatal("email hint was not preserved independently of the automatic preference")
	}
	w = localeRequest(handler, http.MethodGet, path+"&token=issued-token", "en-US", nil, &http.Cookie{Name: "frifim_locale", Value: "es-ES"})
	assertLocalizedPage(t, w, http.StatusOK, "es-ES", "Termina de crear tu cuenta")

	csrf := csrfCookie(t, handler)
	form := validTestForm("recipient@example.test")
	form.Set("csrf", csrf.Value)
	form.Set("locale", "es-ES")
	accounts.operationErr = auth.ErrPassword
	w = localeRequest(handler, http.MethodPost, path, "en-US", form, csrf)
	assertLocalizedPage(t, w, http.StatusBadRequest, "es-ES", "Elige una contraseña más larga")
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_locale" {
			t.Fatal("failed signup changed the guest language")
		}
	}
	accounts.operationErr = nil
	w = localeRequest(handler, http.MethodPost, path, "en-US", form, csrf)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/?notice=created" {
		t.Fatal("signup did not redirect to the confirmation")
	}
	var localeCookie *http.Cookie
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_locale" {
			localeCookie = cookie
		}
	}
	if localeCookie == nil || localeCookie.Value != "es-ES" || !localeCookie.HttpOnly || localeCookie.MaxAge <= 0 {
		t.Fatal("successful signup did not remember the selected language")
	}
	w = localeRequest(handler, http.MethodGet, "/?notice=created", "en-US", nil, localeCookie)
	assertLocalizedPage(t, w, http.StatusOK, "es-ES", "Cuenta creada")

	form.Set("locale", "")
	accounts.operationErr = auth.ErrPassword
	w = localeRequest(handler, http.MethodPost, path, "es-ES", form, csrf, &http.Cookie{Name: "frifim_locale", Value: "pt-BR"})
	assertLocalizedPage(t, w, http.StatusBadRequest, "es-ES", "Elige una contraseña más larga")
	accounts.operationErr = nil
	w = localeRequest(handler, http.MethodPost, path, "es-ES", form, csrf, localeCookie)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("automatic signup status = %d", w.Code)
	}
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_locale" && cookie.MaxAge < 0 {
			return
		}
	}
	t.Fatal("successful automatic selection did not clear the old guest preference")
}

func TestResetLanguageHint(t *testing.T) {
	handler := testWebHandler(&localeAccounts{})
	path := "/reset?lang=es-ES"
	w := localeRequest(handler, http.MethodGet, path+"&token=issued-token", "pt-BR", nil)
	assertLocalizedPage(t, w, http.StatusOK, "es-ES", "Restablecer contraseña")
	if !strings.Contains(w.Body.String(), `action="/reset?lang=es-ES"`) {
		t.Fatal("reset form did not preserve the language hint")
	}
	w = localeRequest(handler, http.MethodGet, "/reset?lang=es-MX&token=issued-token", "pt-BR", nil)
	assertLocalizedPage(t, w, http.StatusOK, "pt-BR", "Redefinir senha")
	w = localeRequest(handler, http.MethodGet, "/reset?token=issued-token", "pt-BR", nil)
	assertLocalizedPage(t, w, http.StatusOK, "pt-BR", "Redefinir senha")
	csrf := csrfCookie(t, handler)
	form := validTestForm("recipient@example.test")
	form.Set("csrf", csrf.Value)
	form.Set("confirmPassword", "mismatch")
	w = localeRequest(handler, http.MethodPost, path, "pt-BR", form, csrf)
	assertLocalizedPage(t, w, http.StatusBadRequest, "es-ES", "Elige una contraseña más larga")
	form.Set("confirmPassword", form.Get("password"))
	w = localeRequest(handler, http.MethodPost, path, "pt-BR", form, csrf)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/?notice=password&lang=es-ES" {
		t.Fatal("reset confirmation did not preserve the language hint")
	}
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "frifim_locale" {
			t.Fatal("reset link changed the guest preference")
		}
	}
	w = localeRequest(handler, http.MethodGet, w.Header().Get("Location"), "pt-BR", nil)
	assertLocalizedPage(t, w, http.StatusOK, "es-ES", "Contraseña actualizada")
}

func TestAccountLocaleValidation(t *testing.T) {
	accounts := &localeAccounts{user: auth.Account{Locale: "en-US", Theme: "system"}}
	accounts.operationErr = auth.ErrInvalidInput
	handler := testWebHandler(accounts)
	csrf := csrfCookie(t, handler)
	form := validTestForm("recipient@example.test")
	form.Set("csrf", csrf.Value)
	form.Set("locale", "pt-BR")
	form.Set("displayName", "Entered name")
	w := localeRequest(handler, http.MethodPost, "/account", "en-US", form, csrf, &http.Cookie{Name: "frifim_session", Value: "test-session"})
	assertLocalizedPage(t, w, http.StatusBadRequest, "pt-BR", "Confira as informações inseridas")
	if !strings.Contains(w.Body.String(), `value="Entered name"`) || !strings.Contains(w.Body.String(), `value="pt-BR" lang="pt-BR" selected`) {
		t.Fatal("account error did not preserve the submitted preferences")
	}
}

func TestLanguageHintForCrossOriginRejection(t *testing.T) {
	handler := testWebHandler(&localeAccounts{})
	for _, tc := range []struct{ path, guest, want, content string }{
		{"/signup/verify?lang=es-ES", "", "es-ES", "Este formulario ha caducado"},
		{"/reset?lang=es-ES", "pt-BR", "pt-BR", "Este formulário expirou"},
	} {
		r := httptest.NewRequest(http.MethodPost, tc.path, nil)
		r.Header.Set("Origin", "https://unrelated.example")
		r.Header.Set("Accept-Language", "en-US")
		if tc.guest != "" {
			r.AddCookie(&http.Cookie{Name: "frifim_locale", Value: tc.guest})
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		assertLocalizedPage(t, w, http.StatusForbidden, tc.want, tc.content)
	}
}

func TestPasswordChangeLanguageHint(t *testing.T) {
	accounts := &localeAccounts{user: auth.Account{Locale: "es-ES", Theme: "system"}}
	handler := testWebHandler(accounts)
	csrf := csrfCookie(t, handler)
	form := validTestForm("recipient@example.test")
	form.Set("csrf", csrf.Value)
	w := localeRequest(handler, http.MethodPost, "/account/password", "en-US", form, csrf, &http.Cookie{Name: "frifim_session", Value: "test-session"})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/?notice=password&lang=es-ES" {
		t.Fatal("password change did not preserve the account language")
	}
	w = localeRequest(handler, http.MethodGet, w.Header().Get("Location"), "en-US", nil)
	assertLocalizedPage(t, w, http.StatusOK, "es-ES", "Contraseña actualizada")
}
