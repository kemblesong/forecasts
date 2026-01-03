# Product Requirements Document

**Internal Prediction & Intelligence Platform**

**Version:** 2.0 (Dual-Intelligence MVP)
**Last Updated:** January 2026

---

## Overview

A lightweight internal platform designed to surface organizational intelligence. It combines the high-context intuition of employees with the high-frequency processing of AI agents. Users can create questions that derive their probability from either a **Crowd Market** (human-driven trading) or an **AI Pulse** (agent-driven research).

Share prices directly reflect probability estimates for each outcome—whether that probability comes from market equilibrium or AI inference.

## Problem Statement

Organizations struggle to aggregate dispersed knowledge effectively. Internal knowledge is often siloed or stale.

Traditional forecasting methods—surveys, meetings, executive judgment—consistently underperform prediction markets in accuracy. However, existing prediction market solutions are either too complex for adoption or positioned in ways that trigger organizational resistance (e.g., "gambling" connotations).

Additionally:

1. **Crowd Markets** capture "gut feel" but often suffer from "cold-start" problems where low participation leads to stagnant data.
2. **AI Agents** process data at scale but often lack the specific internal context of a company.

By offering both modes, the platform ensures every question has a "live" probability, whether driven by human skin-in-the-game or autonomous web and internal research.

## Target User

Series A to Series C startups and mid-size companies (50–500 employees) who want to improve decision-making without heavy process overhead. Initial focus on product and engineering teams making roadmap and technical decisions.

---

## Core Concept

### Price = Probability

Share prices reflect probability. A YES share priced at 73¢ means the market believes there's a 73% chance of YES. Shares pay out 1 credit if correct, 0 if wrong. This creates a direct incentive for participants to reveal their true beliefs—if you think the real probability is higher than the current price, you profit by buying.

### Two Paths to Probability

| Feature | **Crowd Market** (Human-Driven) | **AI Pulse** (Agent-Driven) |
|---------|--------------------------------|----------------------------|
| **Primary Driver** | Employee trades using virtual credits | AI agents performing scheduled research |
| **Price Signal** | Market equilibrium (LMSR) | Probabilistic LLM inference |
| **Best For** | Internal milestones, culture, "gut feel" | Competitor moves, market trends, tech news |
| **Update Trigger** | On-demand (whenever a trade occurs) | Scheduled (e.g., every hour) |
| **Incentive** | Profit from accurate intuition | Continuous, low-effort monitoring |

---

## Market Mechanism (Crowd Market Mode)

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

## Agentic Mechanism (AI Pulse Mode)

### The "Sense-Analyze-Update" Loop

In **AI Pulse** mode, an autonomous agent acts as a virtual analyst. It follows a recurring background loop:

1. **Ingest:** The agent triggers a search (via Tavily/Perplexity) based on the question title and resolution criteria.
2. **Analyze:** The LLM synthesizes new findings against the existing "Research Log" and any connected internal knowledge bases.
3. **Inference:** The agent provides a new probability score (0–100%) and a concise reasoning summary.
4. **Broadcast:** The system updates the UI in real-time for all active users via Server-Sent Events (SSE).

### Update Frequency

AI Pulse questions are updated on a configurable schedule. The default interval is hourly, balancing freshness with API cost management.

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
- **mode: market | pulse** (determines which mechanism drives probability)
- status: open | closed | resolved
- resolution_deadline
- resolved_outcome: yes | no | null
- **current_probability** (the live percentage shown to users)
- yes_shares, no_shares (for LMSR price calculation in market mode)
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

#### PulseUpdate (AI Pulse Mode)

- id, question_id
- probability_at_time (float value 0-100 generated by the agent)
- reasoning (2-3 sentence justification)
- sources (array of URLs or document references)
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
2. **Selects mode: Crowd Market or AI Pulse**
3. Enters title: "Will we ship Feature X by March 1?"
4. Adds description with resolution criteria
5. Sets resolution deadline
6. Question opens at 50% (binary YES/NO)
7. Publishes question

### 4. Buying Shares (Crowd Market Mode)

1. User views open question showing current probability (e.g., 62%)
2. Clicks "Buy YES" or "Buy NO"
3. Enters credits to spend
4. Sees preview: shares received, new probability, potential payout
5. Confirms trade
6. Credits deducted, shares added to portfolio, probability updates

### 5. Viewing AI Pulse Updates (AI Pulse Mode)

1. User views open AI Pulse question showing current probability
2. Sees the Research Log with recent agent updates
3. Each update shows probability change, reasoning, and sources
4. Updates arrive in real-time via SSE

### 6. Resolving a Question

1. Question creator (or workspace owner) marks the outcome
2. For Market mode: System pays out 1 credit per winning share
3. Losing shares pay 0
4. Question moves to resolved state

### 7. Viewing Leaderboard

1. Dashboard shows top 5 predictors in the workspace
2. Ranked by total credit balance
3. Shows win rate as secondary metric

---

## UI Specifications

### Dual-Purpose Question Card

The interface adapts based on the question `mode`.

#### Market View

Prioritizes "Buy YES" and "Buy NO" buttons and shows recent trade volume.

```
┌─────────────────────────────────────────────┐
│ Will we ship Feature X by March 1?          │
│                                    [MARKET] │
│                                             │
│         YES  72%  ████████████░░░░  NO 28%  │
│                                             │
│ Volume: 450 credits  ·  Closes: Feb 28      │
│                                             │
│        [Buy YES]         [Buy NO]           │
└─────────────────────────────────────────────┘
```

#### Pulse View

Prioritizes the Latest Research Summary and a "Live Pulse" status indicator.

```
┌─────────────────────────────────────────────┐
│ Will Competitor X launch SDK in Q1?         │
│                              [PULSE] ● Live │
│                                             │
│         YES  68%  ██████████░░░░░░  NO 32%  │
│                                             │
│ Latest: "New documentation found on dev     │
│ portal suggests Q1 launch timeline."        │
│                                             │
│ Updated: 15 min ago  ·  Closes: Mar 31      │
│                                             │
│        [View Research Log]                  │
└─────────────────────────────────────────────┘
```

### Buy Modal (Crowd Market)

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

### The Research Log (AI Pulse)

A reverse-chronological timeline of agent activity:

```
┌─────────────────────────────────────────────┐
│ Research Log                                │
├─────────────────────────────────────────────┤
│ Jan 15, 2:00 PM                    ▲ +5%    │
│ "New documentation found on [Competitor]    │
│ developer portal suggests a Q1 launch for   │
│ their SDK."                                 │
│ Sources: [link1] [link2]                    │
├─────────────────────────────────────────────┤
│ Jan 15, 1:00 PM                    ▬ 0%     │
│ "No new information found. Previous         │
│ assessment stands."                         │
├─────────────────────────────────────────────┤
│ Jan 15, 12:00 PM                   ▼ -12%   │
│ "Company blog post announced delay in       │
│ related feature, may impact SDK timeline."  │
│ Sources: [link1]                            │
└─────────────────────────────────────────────┘
```

**Status Indicators:**
- `▲ +N%` — Probability increased
- `▼ -N%` — Probability decreased
- `▬ No Change` — No significant update

---

## Resolution & Payout

When a question resolves:

- The question creator or workspace owner marks the outcome (YES or NO)
- For Crowd Market questions: Winning shares pay out 1 credit each, losing shares pay 0
- For AI Pulse questions: No payout (informational only)

**Example (Crowd Market):**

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
- **Create binary (YES/NO) questions in either Market or Pulse mode**
- Buy shares with LMSR pricing (Market mode)
- **AI agent research loop with scheduled updates (Pulse mode)**
- Real-time probability display
- **Server-Sent Events for live UI updates**
- Resolve questions and distribute payouts
- Leaderboard (top 5 by balance)
- Question feed (open, closed, resolved tabs)
- User portfolio (positions and history)
- **Research Log view for AI Pulse questions**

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
- **Hybrid mode (humans trading against AI Pulse)**
- **Configurable Pulse intervals per question**
- **Connected internal knowledge bases**

---

## Technical Stack

### Backend

- **Language:** Go 1.22+
- **Router:** Chi
- **Auth:** Session-based with secure cookies (bcrypt for password hashing)
- **Agent Logic:** LangChainGo or direct LLM API integration
- **Search:** Tavily API for clean, LLM-ready web data

### Frontend

- **Templating:** templ (templ.guide) — type-safe Go HTML templating
- **Interactivity:** HTMX for dynamic updates without JavaScript
- **Real-Time Updates:** Server-Sent Events (SSE) via HTMX `sse` extension
- **Styling:** Tailwind CSS v4 + DaisyUI v5
- **Key benefits:** Type-safe HTML compiled to Go, explicit routing, standard Go patterns

### Database

- **Database:** PostgreSQL
- **Driver:** pgx (faster and more ergonomic than database/sql)
- **Migrations:** Goose
- **Query generation:** sqlc

### Infrastructure

- **Hosting:** Railway
- **Database hosting:** Railway Postgres

---

## Success Metrics

### Crowd Market Metrics

- **Questions created:** Per workspace per week
- **Participation rate:** Trades / active users
- **Resolution rate:** % of questions that get resolved
- **User retention:** Weekly active users

### AI Pulse Metrics

- **Information Velocity:** Does the AI Pulse reflect market-moving news faster than human traders?
- **Participation:** Views/shares of Pulse updates vs. trades per Market question

### Calibration (Both Modes)

- Do 70% predictions resolve YES ~70% of the time?
- Do outcomes predicted at 70% by the AI Pulse actually happen 70% of the time?

---

## Open Questions

### Existing Questions

1. Should question creators be able to bet on their own questions?
2. How do we handle users who run out of credits? Monthly refresh? Earn through participation?
3. Should resolution require multiple approvers to prevent gaming?
4. Do we need a minimum participation threshold before a question "activates"?
5. Should we show trade history / who bet what, or keep it anonymous?

### AI Pulse Questions

6. **Hybrid Mode:** Should we allow humans to trade *against* the AI Pulse probability?
7. **Frequency:** Should the "Pulse" interval be configurable (e.g., every 15 minutes vs. daily)?
8. **Cost:** How do we budget LLM tokens for high-frequency Pulse questions?
