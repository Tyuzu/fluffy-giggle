CREATE TABLE IF NOT EXISTS users (
    userid TEXT PRIMARY KEY,
    email TEXT UNIQUE,
    username TEXT,
    password_hash TEXT,
    role TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
