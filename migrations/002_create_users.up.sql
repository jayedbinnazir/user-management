CREATE TABLE IF NOT EXISTS users (
    id                  BIGSERIAL    PRIMARY KEY,
    name                VARCHAR(255) NOT NULL,
    email               VARCHAR(255) UNIQUE,           -- nullable for OAuth-only users
    password_hash       VARCHAR(255),                  -- nullable for OAuth-only users
    current_avatar_url  TEXT,
    is_active           BOOLEAN      NOT NULL DEFAULT TRUE,
    is_guest            BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email) WHERE email IS NOT NULL;
