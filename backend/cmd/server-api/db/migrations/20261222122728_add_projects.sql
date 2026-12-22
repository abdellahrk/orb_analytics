-- migrate:up
CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    public_key TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE events
ADD COLUMN project_id UUID NOT NULL;

CREATE INDEX idx_event_project_time
ON events(project_id, time DESC);
-- migrate:down
