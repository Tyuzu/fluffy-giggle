CREATE TABLE IF NOT EXISTS refresh_sessions (
    session_id UUID PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(userid) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_user
    ON refresh_sessions(user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_refresh_sessions_expiry
    ON refresh_sessions(expires_at)
    WHERE revoked_at IS NULL;
