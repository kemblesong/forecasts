-- Seed Data: Questions
-- 18 questions: 10 open, 3 closed, 5 resolved
-- Questions reflect realistic tech company predictions

INSERT INTO questions (id, workspace_id, title, description, status, resolution_deadline, resolved_outcome, yes_shares, no_shares, liquidity_param, created_by, created_at, resolved_at, resolved_by)
VALUES
    -- ============================================
    -- RESOLVED QUESTIONS (5) - Historical markets
    -- ============================================

    -- Q1: Resolved YES - Big product launch
    ('c0000000-0000-0000-0000-000000000001',
     'a0000000-0000-0000-0000-000000000001',
     'Will we launch the mobile app by end of Q3 2024?',
     'The iOS and Android apps need to be available in their respective app stores. Beta releases do not count.',
     'resolved',
     NOW() - INTERVAL '60 days',
     'yes',
     85.50000000, 32.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000007', -- Grace (Product)
     NOW() - INTERVAL '85 days',
     NOW() - INTERVAL '58 days',
     'b0000000-0000-0000-0000-000000000001'), -- Alice resolved

    -- Q2: Resolved YES - Hiring goal
    ('c0000000-0000-0000-0000-000000000002',
     'a0000000-0000-0000-0000-000000000001',
     'Will the engineering team reach 15 members by October?',
     'Full-time employees only. Contractors and interns do not count.',
     'resolved',
     NOW() - INTERVAL '45 days',
     'yes',
     62.00000000, 28.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000002', -- Bob (Engineering)
     NOW() - INTERVAL '80 days',
     NOW() - INTERVAL '43 days',
     'b0000000-0000-0000-0000-000000000001'),

    -- Q3: Resolved NO - Revenue target missed
    ('c0000000-0000-0000-0000-000000000003',
     'a0000000-0000-0000-0000-000000000001',
     'Will Q3 revenue exceed $2M?',
     'Based on recognized revenue in our accounting system, not bookings.',
     'resolved',
     NOW() - INTERVAL '30 days',
     'no',
     45.00000000, 78.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000018', -- Rachel (Finance)
     NOW() - INTERVAL '75 days',
     NOW() - INTERVAL '28 days',
     'b0000000-0000-0000-0000-000000000001'),

    -- Q4: Resolved YES - Feature shipped
    ('c0000000-0000-0000-0000-000000000004',
     'a0000000-0000-0000-0000-000000000001',
     'Will the new dashboard be released before Thanksgiving?',
     'The redesigned analytics dashboard with real-time updates.',
     'resolved',
     NOW() - INTERVAL '35 days',
     'yes',
     72.00000000, 18.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000003', -- Carol (Engineering)
     NOW() - INTERVAL '70 days',
     NOW() - INTERVAL '33 days',
     'b0000000-0000-0000-0000-000000000007'),

    -- Q5: Resolved NO - Partnership fell through
    ('c0000000-0000-0000-0000-000000000005',
     'a0000000-0000-0000-0000-000000000001',
     'Will we close the Globex partnership by end of November?',
     'Signed contract with Globex Industries for the enterprise pilot.',
     'resolved',
     NOW() - INTERVAL '25 days',
     'no',
     38.00000000, 55.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000011', -- Kate (Sales)
     NOW() - INTERVAL '65 days',
     NOW() - INTERVAL '23 days',
     'b0000000-0000-0000-0000-000000000001'),

    -- ============================================
    -- CLOSED QUESTIONS (3) - Awaiting resolution
    -- ============================================

    -- Q6: Closed - Conference presentation
    ('c0000000-0000-0000-0000-000000000006',
     'a0000000-0000-0000-0000-000000000001',
     'Will our conference talk be accepted at TechCrunch Disrupt?',
     'Main stage presentation, not workshop or demo booth.',
     'closed',
     NOW() - INTERVAL '5 days',
     NULL,
     48.00000000, 42.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000015', -- Olivia (Marketing)
     NOW() - INTERVAL '50 days',
     NULL, NULL),

    -- Q7: Closed - Bug fix SLA
    ('c0000000-0000-0000-0000-000000000007',
     'a0000000-0000-0000-0000-000000000001',
     'Will we achieve 99.9% uptime in December?',
     'Based on our public status page metrics.',
     'closed',
     NOW() - INTERVAL '2 days',
     NULL,
     65.00000000, 25.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000006', -- Frank (Engineering)
     NOW() - INTERVAL '45 days',
     NULL, NULL),

    -- Q8: Closed - Customer milestone
    ('c0000000-0000-0000-0000-000000000008',
     'a0000000-0000-0000-0000-000000000001',
     'Will we reach 1000 paying customers by end of Q4?',
     'Active subscriptions only, not trial accounts.',
     'closed',
     NOW() - INTERVAL '1 day',
     NULL,
     58.00000000, 52.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000013', -- Mia (Sales)
     NOW() - INTERVAL '55 days',
     NULL, NULL),

    -- ============================================
    -- OPEN QUESTIONS (10) - Active markets
    -- ============================================

    -- Q9: Open - Q1 revenue
    ('c0000000-0000-0000-0000-000000000009',
     'a0000000-0000-0000-0000-000000000001',
     'Will Q1 2025 revenue exceed $3M?',
     'Based on recognized revenue. This is our stretch goal for Q1.',
     'open',
     NOW() + INTERVAL '90 days',
     NULL,
     42.00000000, 38.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000018', -- Rachel (Finance)
     NOW() - INTERVAL '20 days',
     NULL, NULL),

    -- Q10: Open - New office
    ('c0000000-0000-0000-0000-000000000010',
     'a0000000-0000-0000-0000-000000000001',
     'Will we open a second office location by March 2025?',
     'Physical office space, not coworking membership.',
     'open',
     NOW() + INTERVAL '75 days',
     NULL,
     25.00000000, 55.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000021', -- Uma (Operations)
     NOW() - INTERVAL '18 days',
     NULL, NULL),

    -- Q11: Open - API launch
    ('c0000000-0000-0000-0000-000000000011',
     'a0000000-0000-0000-0000-000000000001',
     'Will the public API be launched by end of January?',
     'Full REST API with documentation and developer portal.',
     'open',
     NOW() + INTERVAL '35 days',
     NULL,
     68.00000000, 22.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000004', -- David (Engineering)
     NOW() - INTERVAL '25 days',
     NULL, NULL),

    -- Q12: Open - Series A
    ('c0000000-0000-0000-0000-000000000012',
     'a0000000-0000-0000-0000-000000000001',
     'Will we close Series A funding by Q1 2025?',
     'Term sheet signed and funds received.',
     'open',
     NOW() + INTERVAL '100 days',
     NULL,
     35.00000000, 45.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000001', -- Alice (CEO)
     NOW() - INTERVAL '30 days',
     NULL, NULL),

    -- Q13: Open - Team growth
    ('c0000000-0000-0000-0000-000000000013',
     'a0000000-0000-0000-0000-000000000001',
     'Will we have 40+ employees by mid-2025?',
     'Full-time employees across all departments.',
     'open',
     NOW() + INTERVAL '180 days',
     NULL,
     40.00000000, 35.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000022', -- Victor (Operations)
     NOW() - INTERVAL '15 days',
     NULL, NULL),

    -- Q14: Open - Product feature
    ('c0000000-0000-0000-0000-000000000014',
     'a0000000-0000-0000-0000-000000000001',
     'Will AI-powered insights ship in the next release?',
     'The ML-based recommendation engine for the analytics product.',
     'open',
     NOW() + INTERVAL '45 days',
     NULL,
     52.00000000, 48.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000009', -- Iris (Product)
     NOW() - INTERVAL '12 days',
     NULL, NULL),

    -- Q15: Open - Enterprise deal
    ('c0000000-0000-0000-0000-000000000015',
     'a0000000-0000-0000-0000-000000000001',
     'Will we land a Fortune 500 customer in Q1?',
     'Signed contract with a Fortune 500 company.',
     'open',
     NOW() + INTERVAL '95 days',
     NULL,
     30.00000000, 60.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000012', -- Liam (Sales)
     NOW() - INTERVAL '22 days',
     NULL, NULL),

    -- Q16: Open - Marketing goal
    ('c0000000-0000-0000-0000-000000000016',
     'a0000000-0000-0000-0000-000000000001',
     'Will our blog reach 50k monthly visitors by February?',
     'Based on Google Analytics unique visitors.',
     'open',
     NOW() + INTERVAL '60 days',
     NULL,
     55.00000000, 35.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000016', -- Peter (Marketing)
     NOW() - INTERVAL '28 days',
     NULL, NULL),

    -- Q17: Open - Technical debt
    ('c0000000-0000-0000-0000-000000000017',
     'a0000000-0000-0000-0000-000000000001',
     'Will we complete the database migration by end of January?',
     'Full migration from MySQL to PostgreSQL.',
     'open',
     NOW() + INTERVAL '40 days',
     NULL,
     75.00000000, 15.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000005', -- Emma (Engineering)
     NOW() - INTERVAL '35 days',
     NULL, NULL),

    -- Q18: Open - Customer satisfaction
    ('c0000000-0000-0000-0000-000000000018',
     'a0000000-0000-0000-0000-000000000001',
     'Will our NPS score exceed 50 in the Q1 survey?',
     'Based on the quarterly customer satisfaction survey.',
     'open',
     NOW() + INTERVAL '85 days',
     NULL,
     45.00000000, 40.00000000, 100.00,
     'b0000000-0000-0000-0000-000000000008', -- Henry (Product)
     NOW() - INTERVAL '10 days',
     NULL, NULL);
