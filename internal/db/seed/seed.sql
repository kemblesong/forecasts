-- Seed Data Runner
-- Executes all seed files in order within a single transaction
-- Usage: psql "$(DB_URL)" -f internal/db/seed/seed.sql

\echo 'Starting seed data import...'

BEGIN;

\echo '  [1/6] Resetting data...'
\i internal/db/seed/000_reset.sql

\echo '  [2/6] Creating workspace...'
\i internal/db/seed/001_workspace.sql

\echo '  [3/6] Creating users...'
\i internal/db/seed/002_users.sql

\echo '  [4/6] Creating questions...'
\i internal/db/seed/003_questions.sql

\echo '  [5/6] Creating trades...'
\i internal/db/seed/004_trades.sql

\echo '  [6/6] Creating positions...'
\i internal/db/seed/005_positions.sql

COMMIT;

\echo 'Seed data import complete!'
\echo ''
\echo 'Summary:'
\echo '  - 1 workspace (Acme Corp)'
\echo '  - 25 users (password: password123)'
\echo '  - 18 questions (10 open, 3 closed, 5 resolved)'
\echo '  - 124 trades'
\echo '  - 118 positions'
\echo ''
\echo 'Login as: alice@acme.com / password123'
