CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         citext      NOT NULL UNIQUE,
    password_hash text        NOT NULL,
    role          text        NOT NULL DEFAULT 'customer'
                              CHECK (role IN ('admin', 'customer')),
    full_name     text        NOT NULL DEFAULT '',
    phone         text        NOT NULL DEFAULT '',
    is_active     boolean     NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Refresh tokens are stored hashed: a database leak must not hand out
-- usable tokens. Rotation revokes the old row and inserts a new one.
CREATE TABLE refresh_tokens (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash text        NOT NULL UNIQUE,
    user_agent text        NOT NULL DEFAULT '',
    -- Audit metadata only, never matched against; text avoids dragging an
    -- inet-specific Go type through every generated struct.
    ip_address text        NOT NULL DEFAULT '',
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX refresh_tokens_user_id_idx ON refresh_tokens (user_id);

-- Supports the periodic cleanup of expired/revoked tokens.
CREATE INDEX refresh_tokens_expires_at_idx ON refresh_tokens (expires_at);
