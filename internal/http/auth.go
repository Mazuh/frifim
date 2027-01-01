package http

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Mazuh/frifim/internal/auth"
	"github.com/Mazuh/frifim/internal/i18n"
	"github.com/Mazuh/frifim/internal/views"
	"github.com/a-h/templ"
)

// Accounts is the set of application operations used by the web adapter.
type Accounts interface {
	BeginSignup(context.Context, string, i18n.Locale) error
	SignupEmail(context.Context, string) (string, error)
	CompleteSignup(context.Context, string, string, auth.Preferences, bool) error
	SignIn(context.Context, string, string) (auth.Session, error)
	Authenticate(context.Context, string) (auth.Account, error)
	SignOut(context.Context, string) error
	SignOutAll(context.Context, auth.Account) error
	UpdatePreferences(context.Context, auth.Account, auth.Preferences) (auth.Account, error)
	ChangePassword(context.Context, auth.Account, string, string) error
	CheckReset(context.Context, string) error
	ResetPassword(context.Context, string, string) error
}

type application struct {
	logger   *slog.Logger
	accounts Accounts
	options  Options
	catalog  i18n.Catalog
	limiter  *limiter
}

func (a *application) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none'; style-src 'self' 'unsafe-inline'")
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *application) cookieName(name string) string {
	if a.options.SecureCookies {
		return "__Host-frifim_" + name
	}
	return "frifim_" + name
}

func (a *application) setCookie(w http.ResponseWriter, name, value string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: a.cookieName(name), Value: value, Path: "/", Secure: a.options.SecureCookies, HttpOnly: true, SameSite: http.SameSiteLaxMode, Expires: expires, MaxAge: maxAge})
}

func (a *application) cookie(r *http.Request, name string) string {
	cookie, err := r.Cookie(a.cookieName(name))
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (a *application) clearCookie(w http.ResponseWriter, name string) {
	a.setCookie(w, name, "", time.Unix(1, 0), -1)
}

func (a *application) csrf(w http.ResponseWriter, r *http.Request) string {
	value := a.cookie(r, "csrf")
	if data, err := base64.RawURLEncoding.Strict().DecodeString(value); err == nil && len(data) == 32 {
		return value
	}
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		a.logger.ErrorContext(r.Context(), "generate CSRF token", "error", err)
		return ""
	}
	value = base64.RawURLEncoding.EncodeToString(data)
	a.setCookie(w, "csrf", value, time.Time{}, 0)
	return value
}

func (a *application) form(w http.ResponseWriter, r *http.Request, page views.Page) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	if err := r.ParseForm(); err != nil {
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidInput, false)
		return false
	}
	cookie := a.cookie(r, "csrf")
	if cookie == "" || page.CSRF == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(page.CSRF)) != 1 || subtle.ConstantTimeCompare([]byte(cookie), []byte(r.PostForm.Get("csrf"))) != 1 {
		a.renderInfo(w, r, page, http.StatusForbidden, page.Locale.RequestExpired, false)
		return false
	}
	return true
}

func validTheme(value string) bool { return value == "system" || value == "light" || value == "dark" }

func browserLanguage(r *http.Request) string {
	return strings.Join(r.Header.Values("Accept-Language"), ",")
}

func (a *application) setPageLanguage(page *views.Page, r *http.Request, preference string) {
	page.Language = preference
	page.Locale = a.catalog.Resolve(preference, browserLanguage(r))
}

func (a *application) publicPage(w http.ResponseWriter, r *http.Request) views.Page {
	language := a.cookie(r, "locale")
	if !i18n.ValidPreference(language) {
		language = ""
	}
	theme := a.cookie(r, "theme")
	if !validTheme(theme) {
		theme = "system"
	}
	page := views.Page{Theme: theme, CSRF: a.csrf(w, r), RegistrationEnabled: a.options.RegistrationEnabled}
	a.setPageLanguage(&page, r, language)
	return page
}

func (a *application) accountPage(w http.ResponseWriter, r *http.Request, user auth.Account) views.Page {
	page := a.publicPage(w, r)
	a.setPageLanguage(&page, r, user.Locale)
	page.Theme = user.Theme
	return page
}

// An email or confirmation link can carry a language hint for guests who have no explicit preference.
func (a *application) applyLanguageHint(page *views.Page, r *http.Request) {
	hint := r.URL.Query().Get("lang")
	if hint == "" || !i18n.ValidPreference(hint) {
		return
	}
	page.LanguageHint = hint
	if page.Language == "" {
		page.Locale = a.catalog.Resolve(hint, browserLanguage(r))
	}
}

func (a *application) rememberLanguage(w http.ResponseWriter, value string) {
	if value == "" {
		a.clearCookie(w, "locale")
		return
	}
	const year = 365 * 24 * 60 * 60
	a.setCookie(w, "locale", value, time.Time{}, year)
}

func (a *application) render(w http.ResponseWriter, r *http.Request, page views.Page, status int, component templ.Component) {
	w.Header().Set("Content-Language", page.Locale.Tag.String())
	w.Header().Add("Vary", "Accept-Language")
	w.Header().Add("Vary", "Cookie")
	var output bytes.Buffer
	if err := component.Render(r.Context(), &output); err != nil {
		a.logger.ErrorContext(r.Context(), "render page", "error", err)
		http.Error(w, page.Locale.Unavailable, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := output.WriteTo(w); err != nil {
		a.logger.DebugContext(r.Context(), "write response", "error", err)
	}
}

func (a *application) renderInfo(w http.ResponseWriter, r *http.Request, page views.Page, status int, message string, retry bool) {
	a.render(w, r, page, status, views.Info(page, message, "", retry))
}

func (a *application) failed(w http.ResponseWriter, r *http.Request, page views.Page, err error) {
	a.logger.ErrorContext(r.Context(), "account operation failed", "error", err)
	a.renderInfo(w, r, page, http.StatusServiceUnavailable, page.Locale.Unavailable, false)
}

func (a *application) signedIn(w http.ResponseWriter, r *http.Request) (auth.Account, bool, bool) {
	value := a.cookie(r, "session")
	if value == "" {
		return auth.Account{}, false, true
	}
	user, err := a.accounts.Authenticate(r.Context(), value)
	if errors.Is(err, auth.ErrSession) {
		a.clearCookie(w, "session")
		return auth.Account{}, false, true
	}
	if err != nil {
		a.failed(w, r, a.publicPage(w, r), err)
		return auth.Account{}, false, false
	}
	return user, true, true
}

func (a *application) requireAccount(w http.ResponseWriter, r *http.Request) (auth.Account, bool) {
	user, loggedIn, ok := a.signedIn(w, r)
	if !ok {
		return auth.Account{}, false
	}
	if !loggedIn {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return auth.Account{}, false
	}
	return user, true
}

func (a *application) home(w http.ResponseWriter, r *http.Request) {
	_, loggedIn, ok := a.signedIn(w, r)
	if !ok {
		return
	}
	if loggedIn {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return
	}
	page := a.publicPage(w, r)
	switch r.URL.Query().Get("notice") {
	case "created":
		page.Message = page.Locale.AccountCreated
	case "password":
		a.applyLanguageHint(&page, r)
		page.Message = page.Locale.PasswordChanged
	}
	a.render(w, r, page, http.StatusOK, views.Login(page, ""))
}

func (a *application) appearance(w http.ResponseWriter, r *http.Request) {
	page := a.publicPage(w, r)
	if !a.form(w, r, page) {
		return
	}
	locale, theme := r.PostForm.Get("locale"), r.PostForm.Get("theme")
	if i18n.ValidPreference(locale) {
		a.setPageLanguage(&page, r, locale)
	}
	if !i18n.ValidPreference(locale) || !validTheme(theme) {
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidInput, false)
		return
	}
	const year = 365 * 24 * 60 * 60
	a.rememberLanguage(w, locale)
	a.setCookie(w, "theme", theme, time.Time{}, year)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func emailKey(value string) string {
	email, err := auth.NormalizeEmail(value)
	if err != nil {
		return "invalid"
	}
	return email
}

func (a *application) login(w http.ResponseWriter, r *http.Request) {
	page := a.publicPage(w, r)
	if !a.form(w, r, page) {
		return
	}
	email := r.PostForm.Get("email")
	if !a.limiter.allow("login-ip:"+clientIP(r), 50, 15*time.Minute) || !a.limiter.allow("login-email:"+emailKey(email), 10, 15*time.Minute) {
		a.renderInfo(w, r, page, http.StatusTooManyRequests, page.Locale.TooManyRequests, false)
		return
	}
	session, err := a.accounts.SignIn(r.Context(), email, r.PostForm.Get("password"))
	if errors.Is(err, auth.ErrCredentials) {
		page.Error = page.Locale.InvalidCredentials
		a.render(w, r, page, http.StatusUnauthorized, views.Login(page, email))
		return
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	if previous := a.cookie(r, "session"); previous != "" {
		if err := a.accounts.SignOut(r.Context(), previous); err != nil {
			a.logger.ErrorContext(r.Context(), "revoke previous browser session", "error", err)
		}
	}
	a.setCookie(w, "session", session.Token, session.ExpiresAt, int(time.Until(session.ExpiresAt).Seconds()))
	a.clearCookie(w, "csrf")
	http.Redirect(w, r, "/account", http.StatusSeeOther)
}

func (a *application) signup(w http.ResponseWriter, r *http.Request) {
	page := a.publicPage(w, r)
	if !a.options.RegistrationEnabled {
		a.renderInfo(w, r, page, http.StatusForbidden, page.Locale.ClosedRegistration, false)
		return
	}
	if r.Method != http.MethodPost {
		a.render(w, r, page, http.StatusOK, views.Signup(page, ""))
		return
	}
	if !a.form(w, r, page) {
		return
	}
	email := r.PostForm.Get("email")
	if !a.limiter.allow("signup-ip:"+clientIP(r), 20, time.Hour) || !a.limiter.allow("signup-email:"+emailKey(email), 4, time.Hour) {
		a.renderInfo(w, r, page, http.StatusTooManyRequests, page.Locale.TooManyRequests, true)
		return
	}
	err := a.accounts.BeginSignup(r.Context(), email, page.Locale)
	if errors.Is(err, auth.ErrInvalidInput) {
		page.Error = page.Locale.InvalidInput
		a.render(w, r, page, http.StatusBadRequest, views.Signup(page, email))
		return
	}
	if err != nil && !errors.Is(err, auth.ErrDelivery) {
		a.failed(w, r, page, err)
		return
	}
	if err != nil {
		a.logger.ErrorContext(r.Context(), "send signup email", "error", err)
	}
	a.render(w, r, page, http.StatusOK, views.Info(page, page.Locale.CheckEmail, page.Locale.CheckEmailMessage, true))
}

func preferences(r *http.Request) auth.Preferences {
	return auth.Preferences{DisplayName: r.PostForm.Get("displayName"), Locale: r.PostForm.Get("locale"), Theme: r.PostForm.Get("theme")}
}

// Closing signup prevents new links, while outstanding links remain usable until expiry.
func (a *application) verify(w http.ResponseWriter, r *http.Request) {
	page := a.publicPage(w, r)
	a.applyLanguageHint(&page, r)
	token := r.URL.Query().Get("token")
	var prefs auth.Preferences
	if r.Method == http.MethodPost {
		if !a.form(w, r, page) {
			return
		}
		prefs = preferences(r)
		if i18n.ValidPreference(prefs.Locale) {
			a.setPageLanguage(&page, r, prefs.Locale)
		}
		if validTheme(prefs.Theme) {
			page.Theme = prefs.Theme
		}
		if !a.limiter.allow("verify-ip:"+clientIP(r), 20, 15*time.Minute) {
			a.renderInfo(w, r, page, http.StatusTooManyRequests, page.Locale.TooManyRequests, true)
			return
		}
		token = r.PostForm.Get("token")
	}
	email, err := a.accounts.SignupEmail(r.Context(), token)
	if errors.Is(err, auth.ErrToken) {
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidToken, true)
		return
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	if r.Method != http.MethodPost {
		a.render(w, r, page, http.StatusOK, views.CompleteSignup(page, email, token, ""))
		return
	}
	password := r.PostForm.Get("password")
	if password != r.PostForm.Get("confirmPassword") {
		err = auth.ErrPassword
	} else {
		err = a.accounts.CompleteSignup(r.Context(), token, password, prefs, r.PostForm.Get("beta") == "yes")
	}
	switch {
	case errors.Is(err, auth.ErrToken):
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidToken, true)
	case errors.Is(err, auth.ErrInvalidInput), errors.Is(err, auth.ErrPassword):
		page.Error = page.Locale.InvalidInput
		if errors.Is(err, auth.ErrPassword) {
			page.Error = page.Locale.InvalidPassword
		}
		a.render(w, r, page, http.StatusBadRequest, views.CompleteSignup(page, email, token, prefs.DisplayName))
	case err != nil:
		a.failed(w, r, page, err)
	default:
		a.rememberLanguage(w, prefs.Locale)
		http.Redirect(w, r, "/?notice=created", http.StatusSeeOther)
	}
}

func (a *application) reset(w http.ResponseWriter, r *http.Request) {
	page := a.publicPage(w, r)
	a.applyLanguageHint(&page, r)
	token := r.URL.Query().Get("token")
	if r.Method == http.MethodPost {
		if !a.form(w, r, page) {
			return
		}
		if !a.limiter.allow("reset-ip:"+clientIP(r), 20, 15*time.Minute) {
			a.renderInfo(w, r, page, http.StatusTooManyRequests, page.Locale.TooManyRequests, false)
			return
		}
		token = r.PostForm.Get("token")
	}
	err := a.accounts.CheckReset(r.Context(), token)
	if errors.Is(err, auth.ErrToken) {
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidToken, false)
		return
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	if r.Method != http.MethodPost {
		a.render(w, r, page, http.StatusOK, views.Reset(page, token))
		return
	}
	password := r.PostForm.Get("password")
	if password != r.PostForm.Get("confirmPassword") {
		err = auth.ErrPassword
	} else {
		err = a.accounts.ResetPassword(r.Context(), token, password)
	}
	switch {
	case errors.Is(err, auth.ErrToken):
		a.renderInfo(w, r, page, http.StatusBadRequest, page.Locale.InvalidToken, false)
	case errors.Is(err, auth.ErrPassword):
		page.Error = page.Locale.InvalidPassword
		a.render(w, r, page, http.StatusBadRequest, views.Reset(page, token))
	case err != nil:
		a.failed(w, r, page, err)
	default:
		a.clearCookie(w, "session")
		a.clearCookie(w, "csrf")
		http.Redirect(w, r, "/?notice=password&lang="+page.Locale.Tag.String(), http.StatusSeeOther)
	}
}

func (a *application) account(w http.ResponseWriter, r *http.Request) {
	user, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	page := a.accountPage(w, r, user)
	if r.Method != http.MethodPost {
		if r.URL.Query().Get("notice") == "saved" {
			page.Message = page.Locale.PreferencesSaved
		}
		a.render(w, r, page, http.StatusOK, views.Account(page, user.Email, user.DisplayName))
		return
	}
	if !a.form(w, r, page) {
		return
	}
	prefs := preferences(r)
	if i18n.ValidPreference(prefs.Locale) {
		a.setPageLanguage(&page, r, prefs.Locale)
	}
	if validTheme(prefs.Theme) {
		page.Theme = prefs.Theme
	}
	_, err := a.accounts.UpdatePreferences(r.Context(), user, prefs)
	if errors.Is(err, auth.ErrInvalidInput) {
		page.Error = page.Locale.InvalidInput
		a.render(w, r, page, http.StatusBadRequest, views.Account(page, user.Email, prefs.DisplayName))
		return
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	http.Redirect(w, r, "/account?notice=saved", http.StatusSeeOther)
}

func (a *application) changePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	page := a.accountPage(w, r, user)
	if !a.form(w, r, page) {
		return
	}
	if !a.limiter.allow("change-password:"+user.Email, 10, 15*time.Minute) {
		a.renderInfo(w, r, page, http.StatusTooManyRequests, page.Locale.TooManyRequests, false)
		return
	}
	password := r.PostForm.Get("password")
	var err error
	if password != r.PostForm.Get("confirmPassword") {
		err = auth.ErrPassword
	} else {
		err = a.accounts.ChangePassword(r.Context(), user, r.PostForm.Get("currentPassword"), password)
	}
	if errors.Is(err, auth.ErrCredentials) || errors.Is(err, auth.ErrPassword) {
		page.Error = page.Locale.InvalidPassword
		if errors.Is(err, auth.ErrCredentials) {
			page.Error = page.Locale.InvalidCredentials
		}
		a.render(w, r, page, http.StatusBadRequest, views.Account(page, user.Email, user.DisplayName))
		return
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	a.clearCookie(w, "session")
	a.clearCookie(w, "csrf")
	http.Redirect(w, r, "/?notice=password&lang="+page.Locale.Tag.String(), http.StatusSeeOther)
}

func (a *application) logout(w http.ResponseWriter, r *http.Request) {
	user, ok := a.requireAccount(w, r)
	if !ok {
		return
	}
	page := a.accountPage(w, r, user)
	if !a.form(w, r, page) {
		return
	}
	var err error
	if strings.HasSuffix(r.URL.Path, "-all") {
		err = a.accounts.SignOutAll(r.Context(), user)
	} else {
		err = a.accounts.SignOut(r.Context(), a.cookie(r, "session"))
	}
	if err != nil {
		a.failed(w, r, page, err)
		return
	}
	a.clearCookie(w, "session")
	a.clearCookie(w, "csrf")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
