# Product Requirements Document

**Internal Prediction Market SaaS**

**Version:** 1.0 (MVP)  
**Last Updated:** December 2025

---

## Overview

A lightweight internal prediction market platform that helps organizations surface collective intelligence by letting employees bet on outcomes using virtual credits. Share prices directly reflect the market's probability estimate for each outcome.

## Problem Statement

Organizations struggle to aggregate dispersed knowledge effectively. Traditional forecasting methods—surveys, meetings, executive judgment—consistently underperform prediction markets in accuracy. However, existing prediction market solutions are either too complex for adoption or positioned in ways that trigger organizational resistance (e.g., "gambling" connotations).

## Target User

Series A to Series C startups and mid-size companies (50–500 employees) who want to improve decision-making without heavy process overhead. Initial focus on product and engineering teams making roadmap and technical decisions.

---

## Core Concept

### Price = Probability

Share prices reflect probability. A YES share priced at 73¢ means the market believes there's a 73% chance of YES. Shares pay out 1 credit if correct, 0 if wrong. This creates a direct incentive for participants to reveal their true beliefs—if you think the real probability is higher than the current price, you profit by buying.

---

## Market Mechanism

### Automated Market Maker (LMSR)

The platform uses the Logarithmic Market Scoring Rule (LMSR), an automated market maker designed specifically for prediction markets. Unlike order-book systems (Polymarket, Kalshi) that require liquidity from other traders, LMSR provides instant liquidity—users can always buy or sell at the current price without waiting for a counterparty. This is critical for internal markets with limited participants.

### How It Works

- The system acts as counterparty to all trades
- Price is calculated algorithmically based on outstanding shares
- Buying shares moves the price up; the more you buy, the more it moves
- Always liquid—anyone can buy at any time
- Bounded loss for the market creator (the workspace subsidizes price discovery)

### Price Formula

The YES probability at any moment:

```
P(yes) = e^(q_yes / b) / [ e^(q_yes / b) + e^(q_no / b) ]
```

Where `q_yes` and `q_no` are the total shares outstanding for each outcome, and `b` is the liquidity parameter.

### Cost to Buy Shares

When a user buys shares, the cost is the integral of the price curve as it shifts:

```
cost = b × ln[ e^((q_yes + shares) / b) + e^(q_no / b) ] − b × ln[ e^(q_yes / b) + e^(q_no / b) ]
```

In practice, the UI inverts this: the user enters credits to spend, and the system calculates shares received.

### Liquidity Parameter (b)

The parameter `b` controls price sensitivity and maximum subsidy:

| b value | Price Sensitivity | Max Subsidy | Best For |
|---------|-------------------|-------------|----------|
| 50 | High (prices swing fast) | ~35 credits | Small teams, quick questions |
| 100 | Medium | ~69 credits | Default for most questions |
| 200 | Low (prices stable) | ~139 credits | High-stakes, many participants |

*MVP: Fixed b = 100 for all questions.*

### Example Price Movement

| Event | YES Shares | NO Shares | YES Price | Probability |
|-------|------------|-----------|-----------|-------------|
| Market opens | 0 | 0 | 50¢ | 50% |
| Alice buys 50 YES | 50 | 0 | 62¢ | 62% |
| Bob buys 30 NO | 50 | 30 | 55¢ | 55% |
| Carol buys 100 YES | 150 | 30 | 77¢ | 77% |

---

## Data Model

### Core Entities

#### Workspace

- id, name, slug (for URL)
- owner_id (creator)
- invite_code (for sharing)
- created_at

#### User

- id, email, name, avatar_url
- workspace_id (belongs to one workspace in MVP)
- role: owner | member
- credit_balance (default: 1000)
- created_at

#### Question

- id, workspace_id
- title (the prediction statement)
- description (context, resolution criteria)
- status: open | closed | resolved
- resolution_deadline
- resolved_outcome: yes | no | null
- yes_shares, no_shares (for price calculation)
- liquidity_param (b, default: 100)
- created_by, created_at
- resolved_at, resolved_by

#### Position

- id, user_id, question_id
- yes_shares, no_shares (user's holdings)
- total_cost (credits spent to acquire)
- updated_at

#### Trade

- id, user_id, question_id
- side: yes | no
- shares (quantity purchased)
- cost (credits spent)
- price_before, price_after (for audit trail)
- created_at

---

## User Flows

### 1. Workspace Setup

1. Owner signs up with email
2. Creates workspace with name
3. Gets shareable invite link
4. Invites team members via link or email

### 2. Joining a Workspace

1. User receives invite link
2. Signs up or logs in
3. Automatically joined to workspace with 1000 credits

### 3. Creating a Question

1. Any member clicks "New Question"
2. Enters title: "Will we ship Feature X by March 1?"
3. Adds description with resolution criteria
4. Sets resolution deadline
5. Question opens at 50% (binary YES/NO)
6. Publishes question

### 4. Buying Shares

1. User views open question showing current probability (e.g., 62%)
2. Clicks "Buy YES" or "Buy NO"
3. Enters credits to spend
4. Sees preview: shares received, new probability, potential payout
5. Confirms trade
6. Credits deducted, shares added to portfolio, probability updates

### 5. Resolving a Question

1. Question creator (or workspace owner) marks the outcome
2. System pays out 1 credit per winning share
3. Losing shares pay 0
4. Question moves to resolved state

### 6. Viewing Leaderboard

1. Dashboard shows top 5 predictors in the workspace
2. Ranked by total credit balance
3. Shows win rate as secondary metric

---

## UI Specifications

### Question Card

```
┌─────────────────────────────────────────────┐
│ Will we ship Feature X by March 1?          │
│                                             │
│         YES  72%  ████████████░░░░  NO 28%  │
│                                             │
│ Volume: 450 credits  ·  Closes: Feb 28      │
│                                             │
│        [Buy YES]         [Buy NO]           │
└─────────────────────────────────────────────┘
```

### Buy Modal

```
┌─────────────────────────────────────────────┐
│ Buy YES shares                              │
│                                             │
│ Current price: 72¢ (72% implied odds)       │
│                                             │
│ Credits to spend: [____50____]              │
│                                             │
│ You receive: ~58 shares                     │
│ New probability: 76%                        │
│ Payout if YES wins: 58 credits              │
│                                             │
│ Your balance: 850 credits                   │
│                                             │
│         [Cancel]    [Confirm]               │
└─────────────────────────────────────────────┘
```

---

## Resolution & Payout

When a question resolves:

- The question creator or workspace owner marks the outcome (YES or NO)
- Winning shares pay out 1 credit each
- Losing shares pay 0

**Example:**

- Alice bought 60 YES shares for 40 credits
- Question resolves YES
- Alice receives 60 credits
- Profit: 20 credits

---

## MVP Scope

### Must Have

- Email/password authentication
- Create workspace
- Invite link generation
- Create binary (YES/NO) questions
- Buy shares with LMSR pricing
- Real-time probability display
- Resolve questions and distribute payouts
- Leaderboard (top 5 by balance)
- Question feed (open, closed, resolved tabs)
- User portfolio (positions and history)

### Won't Have (V1)

- Multiple workspaces per user
- Multi-outcome questions (3+ options)
- Selling shares / exiting positions early
- Comments or discussion threads
- Question categories or tags
- Notifications
- Mobile app
- SSO / SAML
- Admin analytics dashboard
- API access

---

## Technical Stack

### Backend

- **Language:** Go 1.22+
- **Router:** Chi (htmgo uses Chi internally)
- **Auth:** Session-based with secure cookies (bcrypt for password hashing)

### Frontend

- **Framework:** htmgo (htmgo.dev) — pure Go + HTMX, compiles to single binary
- **Styling:** Tailwind CSS (built-in support via htmgo)
- **Key benefits:** Type-safe HTML in Go, automatic route registration, live reload, no JavaScript required

### Database

- **Database:** PostgreSQL
- **Driver:** pgx (faster and more ergonomic than database/sql)
- **Migrations:** Goose or golang-migrate

### Infrastructure

- **Hosting:** Fly.io, Railway, or VPS
- **Database hosting:** Fly Postgres, Railway Postgres, or Neon

---

## Success Metrics

- **Questions created:** Per workspace per week
- **Participation rate:** Trades / active users
- **Resolution rate:** % of questions that get resolved
- **User retention:** Weekly active users
- **Calibration:** Do 70% predictions resolve YES ~70% of the time?

---

## Open Questions

1. Should question creators be able to bet on their own questions?
2. How do we handle users who run out of credits? Monthly refresh? Earn through participation?
3. Should resolution require multiple approvers to prevent gaming?
4. Do we need a minimum participation threshold before a question "activates"?
5. Should we show trade history / who bet what, or keep it anonymous?
