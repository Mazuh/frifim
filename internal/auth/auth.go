// Package auth provides account and session operations shared by client adapters.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Mazuh/frifim/internal/database/queries"
	"github.com/Mazuh/frifim/internal/i18n"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInput = errors.New("invalid account input")
	ErrPassword     = errors.New("invalid new password")
	ErrCredentials  = errors.New("invalid credentials")
	ErrToken        = errors.New("invalid or expired token")
	ErrSession      = errors.New("invalid or expired session")
	ErrDelivery     = errors.New("email delivery failed")
)

const (
	SignupPurpose    = "email_verification"
	ResetPurpose     = "password_reset"
	BetaTermsVersion = "beta-v1"
)

type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type Account struct {
	ID                                pgtype.UUID
	Email, DisplayName, Locale, Theme string
}

type Preferences struct{ DisplayName, Locale, Theme string }

type Session struct {
	Token     string
	ExpiresAt time.Time
}

type Service struct {
	pool      *pgxpool.Pool
	queries   *queries.Queries
	mailer    Mailer
	baseURL   string
	passwords passwords
	dummyHash string
}

func New(ctx context.Context, pool *pgxpool.Pool, mailer Mailer, baseURL string) (*Service, error) {
	s := &Service{pool: pool, queries: queries.New(pool), mailer: mailer, baseURL: baseURL, passwords: passwords{slots: make(chan struct{}, 2)}}
	var err error
	s.dummyHash, err = s.passwords.hash(ctx, "dummy password for absent accounts")
	if err != nil {
		return nil, fmt.Errorf("initialize password hashing: %w", err)
	}
	return s, nil
}

func account(user queries.User) Account {
	return Account{ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Locale: user.Locale.String, Theme: user.Theme}
}

// NormalizeEmail defines the beta's case-insensitive ASCII email identity policy.
func NormalizeEmail(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > 254 || !strings.Contains(value, "@") {
		return "", ErrInvalidInput
	}
	for _, c := range value {
		if c < 33 || c > 126 {
			return "", ErrInvalidInput
		}
	}
	address, err := mail.ParseAddress(value)
	if err != nil || address.Name != "" || address.Address != value {
		return "", ErrInvalidInput
	}
	return strings.ToLower(value), nil
}

func validPreferences(p Preferences) bool {
	if !utf8.ValidString(p.DisplayName) || utf8.RuneCountInString(p.DisplayName) > 100 || strings.TrimSpace(p.DisplayName) == "" {
		return false
	}
	if !i18n.ValidPreference(p.Locale) {
		return false
	}
	return p.Theme == "system" || p.Theme == "light" || p.Theme == "dark"
}

func localeText(locale string) pgtype.Text { return pgtype.Text{String: locale, Valid: locale != ""} }

func newToken() (string, []byte, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", nil, err
	}
	digest := sha256.Sum256(value)
	return base64.RawURLEncoding.EncodeToString(value), digest[:], nil
}

func tokenHash(token string) ([]byte, bool) {
	if len(token) != 43 {
		return nil, false
	}
	value, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(value) != 32 {
		return nil, false
	}
	digest := sha256.Sum256(value)
	return digest[:], true
}

func (s *Service) sendLink(ctx context.Context, email, path, token, localeHint, subject, message string) error {
	if s.mailer == nil {
		return ErrDelivery
	}
	params := url.Values{"token": {token}}
	if localeHint != "" {
		params.Set("lang", localeHint)
	}
	link := s.baseURL + path + "?" + params.Encode()
	if err := s.mailer.Send(ctx, email, subject, message+"\n\n"+link+"\n"); err != nil {
		return fmt.Errorf("%w: %w", ErrDelivery, err)
	}
	return nil
}

func (s *Service) BeginSignup(ctx context.Context, value string, locale i18n.Locale) error {
	email, err := NormalizeEmail(value)
	if err != nil {
		return err
	}
	// Issue the same message for every address. Only an unregistered address can complete signup.
	token, hash, err := newToken()
	if err != nil {
		return err
	}
	if err := s.queries.DeleteExpiredTokens(ctx); err != nil {
		return fmt.Errorf("remove expired tokens: %w", err)
	}
	if err := s.queries.CreateSignupToken(ctx, queries.CreateSignupTokenParams{Email: pgtype.Text{String: email, Valid: true}, TokenHash: hash}); err != nil {
		return fmt.Errorf("create signup token: %w", err)
	}
	if err := s.sendLink(ctx, email, "/signup/verify", token, locale.Tag.String(), locale.VerifySubject, locale.VerifyEmail); err != nil {
		// A failed SMTP request may have delivered the message. Leave the token valid until expiry.
		return err
	}
	return nil
}

func (s *Service) activeToken(ctx context.Context, token, purpose string) (queries.AccountToken, error) {
	hash, ok := tokenHash(token)
	if !ok {
		return queries.AccountToken{}, ErrToken
	}
	row, err := s.queries.ActiveToken(ctx, queries.ActiveTokenParams{TokenHash: hash, Purpose: purpose})
	if errors.Is(err, pgx.ErrNoRows) {
		return queries.AccountToken{}, ErrToken
	}
	if err != nil {
		return queries.AccountToken{}, fmt.Errorf("read account token: %w", err)
	}
	return row, nil
}

func (s *Service) SignupEmail(ctx context.Context, token string) (string, error) {
	row, err := s.activeToken(ctx, token, SignupPurpose)
	if err != nil {
		return "", err
	}
	_, err = s.queries.UserByEmail(ctx, row.Email.String)
	if err == nil {
		return "", ErrToken
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("check registration: %w", err)
	}
	return row.Email.String, nil
}

func (s *Service) CompleteSignup(ctx context.Context, token, password string, prefs Preferences, betaAccepted bool) error {
	prefs.DisplayName = strings.TrimSpace(prefs.DisplayName)
	if !validPreferences(prefs) || !betaAccepted {
		return ErrInvalidInput
	}
	if !validPassword(password) {
		return ErrPassword
	}
	row, err := s.activeToken(ctx, token, SignupPurpose)
	if err != nil {
		return err
	}
	encoded, err := s.passwords.hash(ctx, password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.ConsumeToken(ctx, queries.ConsumeTokenParams{TokenHash: row.TokenHash, Purpose: SignupPurpose}); errors.Is(err, pgx.ErrNoRows) {
			return ErrToken
		} else if err != nil {
			return fmt.Errorf("consume signup token: %w", err)
		}
		_, err := q.CreateUser(ctx, queries.CreateUserParams{Email: row.Email.String, DisplayName: prefs.DisplayName, PasswordHash: encoded, Locale: localeText(prefs.Locale), Theme: prefs.Theme, BetaTermsVersion: BetaTermsVersion})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrToken
		}
		if err != nil {
			return fmt.Errorf("create verified user: %w", err)
		}
		return nil
	})
}

func (s *Service) SignIn(ctx context.Context, email, password string) (Session, error) {
	email, err := NormalizeEmail(email)
	if err != nil {
		return Session{}, ErrCredentials
	}
	user, err := s.queries.UserByEmail(ctx, email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Session{}, fmt.Errorf("look up account: %w", err)
	}
	encoded := s.dummyHash
	if err == nil {
		encoded = user.PasswordHash
	}
	match, verifyErr := s.passwords.verify(ctx, password, encoded)
	if verifyErr != nil {
		return Session{}, verifyErr
	}
	if !match || err != nil {
		return Session{}, ErrCredentials
	}
	token, digest, err := newToken()
	if err != nil {
		return Session{}, err
	}
	if err := s.queries.DeleteExpiredSessions(ctx); err != nil {
		return Session{}, fmt.Errorf("remove expired sessions: %w", err)
	}
	var session queries.Session
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		locked, err := q.LockUser(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if locked.PasswordHash != encoded {
			return ErrCredentials
		}
		session, err = q.CreateSession(ctx, queries.CreateSessionParams{UserID: user.ID, TokenHash: digest})
		if err != nil {
			return fmt.Errorf("create session: %w", err)
		}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: session.ExpiresAt.Time}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Account, error) {
	digest, ok := tokenHash(token)
	if !ok {
		return Account{}, ErrSession
	}
	user, err := s.queries.SessionUser(ctx, digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrSession
	}
	if err != nil {
		return Account{}, fmt.Errorf("look up session: %w", err)
	}
	return account(user), nil
}

func (s *Service) SignOut(ctx context.Context, token string) error {
	digest, ok := tokenHash(token)
	if !ok {
		return nil
	}
	if err := s.queries.RevokeSession(ctx, digest); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (s *Service) SignOutAll(ctx context.Context, user Account) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.LockUser(ctx, user.ID); err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if err := q.RevokeUserSessions(ctx, user.ID); err != nil {
			return fmt.Errorf("revoke sessions: %w", err)
		}
		return nil
	})
}

func (s *Service) UpdatePreferences(ctx context.Context, user Account, prefs Preferences) (Account, error) {
	prefs.DisplayName = strings.TrimSpace(prefs.DisplayName)
	if !validPreferences(prefs) {
		return Account{}, ErrInvalidInput
	}
	updated, err := s.queries.UpdateUserPreferences(ctx, queries.UpdateUserPreferencesParams{ID: user.ID, DisplayName: prefs.DisplayName, Locale: localeText(prefs.Locale), Theme: prefs.Theme})
	if err != nil {
		return Account{}, fmt.Errorf("update account: %w", err)
	}
	return account(updated), nil
}

func (s *Service) ChangePassword(ctx context.Context, user Account, current, next string) error {
	if !validPassword(next) {
		return ErrPassword
	}
	row, err := s.queries.UserByEmail(ctx, user.Email)
	if err != nil {
		return fmt.Errorf("read account: %w", err)
	}
	ok, err := s.passwords.verify(ctx, current, row.PasswordHash)
	if err != nil {
		return err
	}
	if !ok {
		return ErrCredentials
	}
	encoded, err := s.passwords.hash(ctx, next)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		locked, err := q.LockUser(ctx, user.ID)
		if err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if locked.PasswordHash != row.PasswordHash {
			return ErrCredentials
		}
		return replacePassword(ctx, q, user.ID, encoded)
	})
}

func replacePassword(ctx context.Context, q *queries.Queries, id pgtype.UUID, encoded string) error {
	if err := q.UpdatePassword(ctx, queries.UpdatePasswordParams{ID: id, PasswordHash: encoded}); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if err := q.RevokeUserSessions(ctx, id); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	if err := q.InvalidateResetTokens(ctx, id); err != nil {
		return fmt.Errorf("invalidate reset tokens: %w", err)
	}
	return nil
}

// RequestReset is an operator-only operation; the web interface never exposes it.
func (s *Service) RequestReset(ctx context.Context, value string) error {
	email, err := NormalizeEmail(value)
	if err != nil {
		return err
	}
	user, err := s.queries.UserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCredentials
	}
	if err != nil {
		return fmt.Errorf("read reset account: %w", err)
	}
	token, digest, err := newToken()
	if err != nil {
		return err
	}
	if err := s.queries.DeleteExpiredTokens(ctx); err != nil {
		return fmt.Errorf("remove expired tokens: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.LockUser(ctx, user.ID); err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if err := q.InvalidateResetTokens(ctx, user.ID); err != nil {
			return fmt.Errorf("invalidate reset tokens: %w", err)
		}
		if err := q.CreateResetToken(ctx, queries.CreateResetTokenParams{UserID: user.ID, TokenHash: digest}); err != nil {
			return fmt.Errorf("create reset token: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	locale := i18n.NewCatalog().Resolve(user.Locale.String, "")
	return s.sendLink(ctx, user.Email, "/reset", token, user.Locale.String, locale.ResetSubject, locale.ResetEmail)
}

func (s *Service) CheckReset(ctx context.Context, token string) error {
	_, err := s.activeToken(ctx, token, ResetPurpose)
	return err
}

func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if !validPassword(password) {
		return ErrPassword
	}
	row, err := s.activeToken(ctx, token, ResetPurpose)
	if err != nil {
		return err
	}
	encoded, err := s.passwords.hash(ctx, password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.queries.WithTx(tx)
		if _, err := q.LockUser(ctx, row.UserID); err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		if _, err := q.ConsumeToken(ctx, queries.ConsumeTokenParams{TokenHash: row.TokenHash, Purpose: ResetPurpose}); errors.Is(err, pgx.ErrNoRows) {
			return ErrToken
		} else if err != nil {
			return fmt.Errorf("consume reset token: %w", err)
		}
		return replacePassword(ctx, q, row.UserID, encoded)
	})
}
