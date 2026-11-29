-- Rollback migration: drop the workspaces table (executions belongs to 001_initial).

DROP INDEX IF EXISTS idx_workspaces_status_last_accessed;
DROP INDEX IF EXISTS idx_workspaces_status;
DROP TABLE IF EXISTS workspaces;
