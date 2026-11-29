-- Add the request fields the worker's Execution model persists. The initial
-- schema stores the request as a JSONB specification only, so inserts from
-- ExecutionRepository.Create failed on the missing columns.

ALTER TABLE executions ADD COLUMN IF NOT EXISTS title TEXT NOT NULL DEFAULT '';
ALTER TABLE executions ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE executions ADD COLUMN IF NOT EXISTS requested_by VARCHAR(255);
ALTER TABLE executions ADD COLUMN IF NOT EXISTS requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
