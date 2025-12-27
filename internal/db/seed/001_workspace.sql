-- Seed Data: Workspace
-- Creates Acme Corp workspace (owner_id set after users are created)

INSERT INTO workspaces (id, name, slug, invite_code, created_at)
VALUES (
    'a0000000-0000-0000-0000-000000000001',
    'Acme Corp',
    'acme-corp-a1b2c3',
    'ACME2024',
    NOW() - INTERVAL '90 days'
);
