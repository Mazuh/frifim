-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: LockUser :one
SELECT * FROM users WHERE id = $1 FOR UPDATE;

-- name: CreateUser :one
INSERT INTO users (email, display_name, password_hash, locale, theme, beta_terms_version)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (email) DO NOTHING RETURNING *;

-- name: UpdateUserPreferences :one
UPDATE users SET display_name = $2, locale = $3, theme = $4, updated_at = now()
WHERE id = $1 RETURNING *;

-- name: UpdatePassword :exec
UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at)
VALUES ($1, $2, now() + interval '30 days') RETURNING *;

-- name: SessionUser :one
SELECT users.* FROM users JOIN sessions ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.revoked_at IS NULL AND sessions.expires_at > now();

-- name: RevokeSession :exec
UPDATE sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL;

-- name: RevokeUserSessions :exec
UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at <= now();

-- name: CreateSignupToken :exec
INSERT INTO account_tokens (email, token_hash, purpose, expires_at)
VALUES ($1, $2, 'email_verification', now() + interval '24 hours');

-- name: CreateResetToken :exec
INSERT INTO account_tokens (user_id, token_hash, purpose, expires_at)
VALUES ($1, $2, 'password_reset', now() + interval '1 hour');

-- name: ActiveToken :one
SELECT * FROM account_tokens
WHERE token_hash = $1 AND purpose = $2 AND consumed_at IS NULL AND expires_at > now();

-- name: ConsumeToken :one
UPDATE account_tokens SET consumed_at = now()
WHERE token_hash = $1 AND purpose = $2 AND consumed_at IS NULL AND expires_at > now()
RETURNING *;

-- name: InvalidateResetTokens :exec
UPDATE account_tokens SET consumed_at = now()
WHERE user_id = $1 AND purpose = 'password_reset' AND consumed_at IS NULL;

-- name: DeleteExpiredTokens :exec
DELETE FROM account_tokens WHERE expires_at <= now();
