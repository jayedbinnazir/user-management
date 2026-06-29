CREATE TABLE IF NOT EXISTS user_profile_pictures (
    id          BIGSERIAL    PRIMARY KEY,
    user_id     BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    storage_key TEXT         NOT NULL,   -- "42/profile_pictures/uuid.jpg"
    url         TEXT         NOT NULL,
    is_current  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_profile_pictures_user_id ON user_profile_pictures(user_id);
