-- Seed Data: Users
-- 25 users for Acme Corp (1 owner + 24 members)
-- Password for all: "password123"
-- Bcrypt hash generated with bcrypt.DefaultCost (10)

INSERT INTO users (id, email, name, workspace_id, role, password_hash, credit_balance, created_at)
VALUES
    -- Owner (Alice Chen - CEO)
    ('b0000000-0000-0000-0000-000000000001', 'alice@acme.com', 'Alice Chen', 'a0000000-0000-0000-0000-000000000001', 'owner', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1250, NOW() - INTERVAL '90 days'),

    -- Engineering Team
    ('b0000000-0000-0000-0000-000000000002', 'bob@acme.com', 'Bob Smith', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 875, NOW() - INTERVAL '88 days'),
    ('b0000000-0000-0000-0000-000000000003', 'carol@acme.com', 'Carol Davis', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1420, NOW() - INTERVAL '85 days'),
    ('b0000000-0000-0000-0000-000000000004', 'david@acme.com', 'David Lee', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 650, NOW() - INTERVAL '82 days'),
    ('b0000000-0000-0000-0000-000000000005', 'emma@acme.com', 'Emma Wilson', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1180, NOW() - INTERVAL '80 days'),
    ('b0000000-0000-0000-0000-000000000006', 'frank@acme.com', 'Frank Garcia', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 920, NOW() - INTERVAL '78 days'),

    -- Product Team
    ('b0000000-0000-0000-0000-000000000007', 'grace@acme.com', 'Grace Kim', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1350, NOW() - INTERVAL '75 days'),
    ('b0000000-0000-0000-0000-000000000008', 'henry@acme.com', 'Henry Brown', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 780, NOW() - INTERVAL '72 days'),
    ('b0000000-0000-0000-0000-000000000009', 'iris@acme.com', 'Iris Martinez', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1100, NOW() - INTERVAL '70 days'),
    ('b0000000-0000-0000-0000-000000000010', 'jack@acme.com', 'Jack Thompson', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 550, NOW() - INTERVAL '68 days'),

    -- Sales Team
    ('b0000000-0000-0000-0000-000000000011', 'kate@acme.com', 'Kate Johnson', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1680, NOW() - INTERVAL '65 days'),
    ('b0000000-0000-0000-0000-000000000012', 'liam@acme.com', 'Liam Anderson', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 820, NOW() - INTERVAL '62 days'),
    ('b0000000-0000-0000-0000-000000000013', 'mia@acme.com', 'Mia Taylor', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1050, NOW() - INTERVAL '60 days'),
    ('b0000000-0000-0000-0000-000000000014', 'noah@acme.com', 'Noah White', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 720, NOW() - INTERVAL '58 days'),

    -- Marketing Team
    ('b0000000-0000-0000-0000-000000000015', 'olivia@acme.com', 'Olivia Harris', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1520, NOW() - INTERVAL '55 days'),
    ('b0000000-0000-0000-0000-000000000016', 'peter@acme.com', 'Peter Clark', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 680, NOW() - INTERVAL '52 days'),
    ('b0000000-0000-0000-0000-000000000017', 'quinn@acme.com', 'Quinn Lewis', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 980, NOW() - INTERVAL '50 days'),

    -- Finance Team
    ('b0000000-0000-0000-0000-000000000018', 'rachel@acme.com', 'Rachel Green', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1380, NOW() - INTERVAL '48 days'),
    ('b0000000-0000-0000-0000-000000000019', 'sam@acme.com', 'Sam Walker', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 850, NOW() - INTERVAL '45 days'),
    ('b0000000-0000-0000-0000-000000000020', 'tina@acme.com', 'Tina Robinson', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1150, NOW() - INTERVAL '42 days'),

    -- Operations Team
    ('b0000000-0000-0000-0000-000000000021', 'uma@acme.com', 'Uma Patel', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 620, NOW() - INTERVAL '40 days'),
    ('b0000000-0000-0000-0000-000000000022', 'victor@acme.com', 'Victor Young', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1280, NOW() - INTERVAL '38 days'),
    ('b0000000-0000-0000-0000-000000000023', 'wendy@acme.com', 'Wendy King', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 940, NOW() - INTERVAL '35 days'),

    -- Recent Hires
    ('b0000000-0000-0000-0000-000000000024', 'xavier@acme.com', 'Xavier Scott', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1000, NOW() - INTERVAL '15 days'),
    ('b0000000-0000-0000-0000-000000000025', 'yara@acme.com', 'Yara Adams', 'a0000000-0000-0000-0000-000000000001', 'member', '$2a$10$pm17oHgHBJ2pQx/jaiqlO.vqcjTMlPE.r15uhrhA6e4zkWaqu./zG', 1000, NOW() - INTERVAL '7 days');

-- Set workspace owner
UPDATE workspaces
SET owner_id = 'b0000000-0000-0000-0000-000000000001'
WHERE id = 'a0000000-0000-0000-0000-000000000001';
