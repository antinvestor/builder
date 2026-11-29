-- Retire the rows frame's migrator recorded for the old 0001/up.sql and
-- 0001/down.sql. They were renamed to 002_workspaces_*.sql, but the migrator
-- keeps a row per file it has ever scanned and never removes rows whose file
-- is gone. On a database where the old layout ran, those rows stay pending
-- with their old SQL, and the stale down.sql would DROP TABLE executions.
-- "string:004..." sorts before "string:down.sql", so this runs first.
DELETE FROM migrations
WHERE name IN ('string:up.sql', 'string:down.sql')
  AND applied_at IS NULL;
