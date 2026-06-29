CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(50)  UNIQUE NOT NULL,
    description VARCHAR(255),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

INSERT INTO roles (name, description) VALUES
    ('customer',    'Can browse and purchase products'),
    ('seller',      'Can list and sell products'),
    ('admin',       'Platform administrator'),
    ('super_admin', 'Full platform access')
ON CONFLICT (name) DO NOTHING;
