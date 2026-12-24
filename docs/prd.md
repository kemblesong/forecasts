# Product Requirements Document

**AI Research Platform for Teams**

**Version:** 3.0 (Research-First)
**Last Updated:** January 2026

---

## Overview

A lightweight internal platform that provides continuous AI-powered research and probability estimates for strategic questions. Users create yes/no questions, and AI agents autonomously research the web, analyze findings, and maintain a live probability estimate with full reasoning transparency.

The platform transforms vague uncertainties into tracked, researched forecasts—giving teams a shared view of what's likely to happen and why.

## Problem Statement

Organizations face constant uncertainty about external factors: competitor moves, market trends, technology shifts, regulatory changes. Traditional approaches to monitoring these factors are:

1. **Manual and sporadic** - Someone remembers to check occasionally
2. **Siloed** - Different people track different things with no shared view
3. **Unstructured** - Findings live in Slack threads, docs, or people's heads
4. **No probability framing** - Hard to compare "likely" vs "very likely" across topics

This platform solves these problems by:

- **Automating research** - AI agents continuously monitor and analyze
- **Centralizing knowledge** - One place for all strategic questions
- **Structuring insights** - Every update includes probability, reasoning, and sources
- **Creating accountability** - Questions have deadlines and resolutions

## Target User

Series A to Series C startups and mid-size companies (50–500 employees) who need to track external factors affecting their business. Initial focus on product, strategy, and competitive intelligence teams.

---

## Core Concept

### Continuous AI Research

Each question has a dedicated AI research agent that:

1. **Searches** - Queries the web for relevant information (via Tavily)
2. **Analyzes** - Synthesizes findings with previous context (via OpenAI)
3. **Updates** - Produces a probability estimate (0-100%) with reasoning
4. **Records** - Maintains a full timeline of research updates with sources

### Research Frequency

Questions can be configured with different update intervals:

| Interval | Best For |
|----------|----------|
| Every 30 minutes | Fast-moving situations, breaking news |
| Hourly (default) | Active monitoring, competitor tracking |
| Every 6 hours | Slower-moving trends, market shifts |
| Daily | Long-term strategic questions |

### Probability as Language

The platform uses probability to create a common language for uncertainty:

- **80-100%** - Very likely, strong evidence
- **60-79%** - Likely, moderate evidence
- **40-59%** - Uncertain, mixed signals
- **20-39%** - Unlikely, weak evidence
- **0-19%** - Very unlikely, strong counter-evidence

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
- workspace_id (belongs to one workspace)
- role: owner | member
- created_at

#### Question

- id, workspace_id
- title (the prediction statement)
- description (context, resolution criteria)
- status: open | closed | resolved
- resolution_deadline
- resolved_outcome: yes | no | null
- **current_probability** (0-100, the live estimate)
- **update_interval** (30m | hourly | 6h | daily)
- created_by, created_at
- resolved_at, resolved_by

#### PulseUpdate (Research Log Entry)

- id, question_id
- probability (0-100)
- reasoning (2-3 sentence explanation)
- sources (array of URLs)
- created_at

---

## User Flows

### 1. Workspace Setup

1. Owner signs up with email
2. Creates workspace with name
3. Gets shareable invite link
4. Invites team members via link

### 2. Joining a Workspace

1. User receives invite link
2. Signs up or logs in
3. Automatically joined to workspace

### 3. Creating a Question

1. Any member clicks "New Question"
2. Enters title: "Will Competitor X launch their SDK in Q1?"
3. Adds description with resolution criteria
4. Sets resolution deadline
5. Selects research frequency (default: hourly)
6. Question created at 50% probability
7. AI begins researching immediately

### 4. Viewing Research Updates

1. User views question showing current probability
2. Sees "Live" indicator for active research
3. Research Timeline shows all updates:
   - Probability change (▲ +5%, ▼ -3%, or —)
   - Reasoning text
   - Source links
   - Timestamp
4. Updates appear as AI completes research cycles

### 5. Resolving a Question

1. Resolution deadline passes, question closes
2. Question creator (or workspace owner) marks outcome
3. Question moves to resolved state
4. Historical record preserved for calibration analysis

### 6. Dashboard Overview

1. Live Questions section shows all active research
2. Each card shows current probability with Live indicator
3. Recently Resolved section shows outcomes
4. Click any question to see full research timeline

---

## UI Specifications

### Question Card (Dashboard)

```
┌─────────────────────────────────────────────┐
│ Will Competitor X launch SDK in Q1?         │
│                                 ● Live [Open]│
│                                             │
│         YES  68%  ██████████░░░░░░  NO 32%  │
│                                             │
│ by Sarah Chen  ·  Ends Mar 31               │
└─────────────────────────────────────────────┘
```

### Question Detail View

```
┌─────────────────────────────────────────────┐
│ ← Back to Dashboard                         │
│                                             │
│ Will Competitor X launch SDK in Q1?         │
│                                 ● Live [Open]│
│                                             │
│ Context: Resolution criteria, background... │
│                                             │
│         YES  68%  ██████████░░░░░░  NO 32%  │
│                                             │
├─────────────────────────────────────────────┤
│ Research Timeline                   ● Live  │
├─────────────────────────────────────────────┤
│ Jan 17, 2:00 PM                    ▲ +5%    │
│ "New documentation found on developer       │
│ portal suggests Q1 launch timeline."        │
│ [source 1] [source 2]                       │
├─────────────────────────────────────────────┤
│ Jan 17, 1:00 PM                    —        │
│ "No new information found. Previous         │
│ assessment stands."                         │
├─────────────────────────────────────────────┤
│ Jan 17, 12:00 PM                   ▼ -12%   │
│ "Company blog post announced delay in       │
│ related feature, may impact SDK timeline."  │
│ [source 1]                                  │
└─────────────────────────────────────────────┘
│                                             │
│ Updates: Hourly  ·  Deadline: Mar 31, 2026  │
└─────────────────────────────────────────────┘
```

### Create Question Form

```
┌─────────────────────────────────────────────┐
│ Create New Question                         │
│                                             │
│ Question Title                              │
│ [Will Competitor X launch SDK in Q1?     ]  │
│                                             │
│ Description                                 │
│ [Include resolution criteria - how will   ] │
│ [we determine YES or NO?                  ] │
│                                             │
│ Resolution Deadline                         │
│ [Mar 31, 2026 5:00 PM              ]        │
│                                             │
│ Research Frequency                          │
│ [Hourly (Recommended)              ▼]       │
│ How often the AI will research and update   │
│                                             │
│              [Cancel]  [Create Question]    │
└─────────────────────────────────────────────┘
```

### Resolution Modal

```
┌─────────────────────────────────────────────┐
│ Ready to Resolve                            │
│                                             │
│ This question is closed. Select the correct │
│ outcome to mark this question as resolved.  │
│                                             │
│        [Resolve YES]    [Resolve NO]        │
└─────────────────────────────────────────────┘
```

---

## AI Research System

### The Research Loop

The worker process runs continuously, processing all open questions:

```
┌─────────────────────────────────────────────┐
│                                             │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐ │
│  │ Search  │ -> │ Analyze │ -> │ Update  │ │
│  │ (Tavily)│    │ (OpenAI)│    │  (DB)   │ │
│  └─────────┘    └─────────┘    └─────────┘ │
│       ↑                              │      │
│       └──────────────────────────────┘      │
│              (repeat on interval)           │
│                                             │
└─────────────────────────────────────────────┘
```

1. **Search Phase**
   - Query Tavily API with question title
   - Retrieve top 5 relevant web results
   - Extract titles, URLs, and content snippets

2. **Analysis Phase**
   - Send question + search results + previous updates to OpenAI
   - Prompt requests probability (0-100) and reasoning (2-3 sentences)
   - Model considers new evidence against historical context

3. **Update Phase**
   - Store PulseUpdate with probability, reasoning, sources
   - Update question's current_probability
   - Changes visible immediately in UI

### Prompt Design

The AI is instructed to:
- Be calibrated (uncertain = closer to 50%)
- Cite specific evidence in reasoning
- Note when no new information is found
- Consider resolution criteria in assessment

---

## MVP Scope

### Must Have

- Email/password authentication
- Create workspace with invite link
- Create binary (YES/NO) questions
- Configurable research frequency per question
- AI research loop (Tavily search + OpenAI analysis)
- Research timeline with probability, reasoning, sources
- Live probability display
- Question resolution (mark outcome)
- Dashboard with live and resolved questions
- My Questions view (questions user created)

### Won't Have (V1)

- Multiple workspaces per user
- Multi-outcome questions (3+ options)
- Comments or discussion threads
- Question categories or tags
- Notifications (email, push)
- Mobile app
- SSO / SAML
- Admin analytics dashboard
- API access
- Connected internal knowledge bases
- Custom AI prompts per question
- Confidence intervals / uncertainty ranges

---

## Technical Stack

### Backend

- **Language:** Go 1.22+
- **Router:** Chi
- **Auth:** Session-based with secure cookies (bcrypt for passwords)
- **Worker:** Separate process for AI research loop

### AI Integration

- **Search:** Tavily API for clean, LLM-ready web data
- **Analysis:** OpenAI `gpt-6-luna` (set with `OPENAI_MODEL`) for probability inference
- **Rate Limiting:** 2-second delay between questions to respect API limits

### Frontend

- **Templating:** templ (type-safe Go HTML)
- **Interactivity:** HTMX for dynamic updates
- **Styling:** Tailwind CSS v4 + DaisyUI v5

### Database

- **Database:** PostgreSQL
- **Driver:** pgx
- **Migrations:** Goose
- **Query generation:** sqlc

### Infrastructure

- **Hosting:** Railway
- **Database hosting:** Railway Postgres

---

## Success Metrics

### Usage Metrics

- **Questions created** per workspace per week
- **Active questions** being researched
- **Resolution rate** - % of questions that get resolved
- **User engagement** - views per question

### Quality Metrics

- **Calibration** - Do 70% predictions resolve YES ~70% of the time?
- **Information velocity** - How quickly does probability reflect real news?
- **Source quality** - Are cited sources relevant and credible?

### Value Metrics

- **Questions answered** - Did the research help clarify uncertainty?
- **Surprises caught** - Did the AI surface unexpected information?
- **Time saved** - vs. manual monitoring of the same topics

---

## Future Considerations

1. **Hybrid mode** - Allow humans to provide input alongside AI research
2. **Internal knowledge** - Connect to company docs, Slack, etc.
3. **Alerts** - Notify when probability crosses thresholds
4. **Comparisons** - Track AI accuracy vs. team intuition
5. **Custom prompts** - Let users tune AI behavior per question
6. **Confidence bands** - Show uncertainty in probability estimates
