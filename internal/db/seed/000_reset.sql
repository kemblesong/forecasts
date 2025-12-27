-- Seed Data Reset
-- Clears all existing data to ensure clean seed

BEGIN;

-- Disable triggers temporarily for faster truncation
SET session_replication_role = 'replica';

-- Truncate all tables (CASCADE handles foreign keys)
TRUNCATE workspaces CASCADE;

-- Re-enable triggers
SET session_replication_role = 'origin';

COMMIT;
