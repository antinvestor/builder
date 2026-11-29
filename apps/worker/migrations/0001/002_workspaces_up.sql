-- Migration: Create workspaces table for persistent workspace tracking
-- Issue: #32

CREATE TABLE IF NOT EXISTS workspaces (
    execution_id VARCHAR(255) PRIMARY KEY,
    local_path TEXT NOT NULL,
    repository_url TEXT NOT NULL,
    branch VARCHAR(255) NOT NULL,
    commit_sha VARCHAR(40),
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_accessed TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for querying by status (cleanup queries)
CREATE INDEX IF NOT EXISTS idx_workspaces_status ON workspaces(status);

-- Index for finding orphaned workspaces
CREATE INDEX IF NOT EXISTS idx_workspaces_status_last_accessed ON workspaces(status, last_accessed);
