-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    email text NOT NULL UNIQUE CHECK (email = lower(btrim(email)) AND octet_length(email) BETWEEN 3 AND 254),
    display_name text NOT NULL CHECK (char_length(btrim(display_name)) BETWEEN 1 AND 100),
    password_hash text NOT NULL,
    email_verified_at timestamptz NOT NULL DEFAULT now(),
    locale text CHECK (locale IN ('en-US', 'pt-BR', 'es-ES')),
    theme text NOT NULL DEFAULT 'system' CHECK (theme IN ('system', 'light', 'dark')),
    beta_terms_version text NOT NULL,
    beta_terms_accepted_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    revoked_at timestamptz
);
CREATE INDEX sessions_user_id_idx ON sessions(user_id);
CREATE INDEX sessions_expires_at_idx ON sessions(expires_at);

-- A signup token identifies an email until the verified recipient creates a user.
CREATE TABLE account_tokens (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid REFERENCES users(id) ON DELETE CASCADE,
    email text CHECK (email = lower(btrim(email)) AND octet_length(email) BETWEEN 3 AND 254),
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    purpose text NOT NULL CHECK (purpose IN ('email_verification', 'password_reset')),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CHECK (expires_at > created_at),
    consumed_at timestamptz,
    CHECK ((purpose = 'email_verification' AND email IS NOT NULL AND user_id IS NULL)
        OR (purpose = 'password_reset' AND email IS NULL AND user_id IS NOT NULL))
);
CREATE INDEX account_tokens_user_id_idx ON account_tokens(user_id);
CREATE INDEX account_tokens_expires_at_idx ON account_tokens(expires_at);

-- +goose Down
DROP TABLE account_tokens;
DROP TABLE sessions;
DROP TABLE users;
