-- migrate:up
CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL,
    event_type TEXT NOT NULL,
    url TEXT NOT NULL,
    referrer TEXT,
    user_agent TEXT,
    session_id TEXT NOT NULL,
    time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status_code INTEGER NOT NULL
);

-- migrate:down
