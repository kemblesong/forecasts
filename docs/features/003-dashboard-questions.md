# Dashboard Questions

## Overview

Displays prediction questions on the dashboard in two sections: live questions (open/closed) at the top, and recently resolved questions at the bottom. Questions are shown as cards in a responsive grid format with LMSR-calculated prices.

## User Flow

### View Dashboard
1. User navigates to `/` (dashboard)
2. System fetches live questions (status = 'open' or 'closed')
3. System fetches recently resolved questions (status = 'resolved', limit 10)
4. Dashboard displays:
   - Welcome header with user name
   - "Live Questions" section with question cards
   - "Recently Resolved" section with resolved question cards
5. If no questions exist, empty state messages are shown

### View Question Detail
1. User clicks on a question card
2. System navigates to `/questions/{id}`
3. Placeholder page shows question ID and "Trading interface coming soon..."

## Technical Implementation

### Question Card Display

Each card shows:
- **Title** (truncated to 2 lines)
- **Status badge** (Open=green, Closed=yellow, Resolved YES=blue, Resolved NO=red)
- **Description** (truncated to 2 lines)
- **Probability bar** (visual YES/NO split)
- **Prices** (YES and NO percentages)
- **Creator name** and deadline/resolved date

### LMSR Price Calculation

Prices are calculated using the Logarithmic Market Scoring Rule:

```
P(yes) = e^(q_yes / b) / [e^(q_yes / b) + e^(q_no / b)]
P(no) = 1 - P(yes)
```

Where:
- `q_yes` = total YES shares outstanding
- `q_no` = total NO shares outstanding
- `b` = liquidity parameter (100)

### Question Statuses

| Status | Description | Included In |
|--------|-------------|-------------|
| `open` | Active trading | Live Questions |
| `closed` | Passed deadline, awaiting resolution | Live Questions |
| `resolved` | Final outcome recorded | Recently Resolved |

### Responsive Grid

Cards use a responsive grid layout:
- Mobile: 1 column
- Tablet (md): 2 columns
- Desktop (lg): 3 columns

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/` | GET | Yes | Dashboard with question sections |
| `/questions/{id}` | GET | Yes | Question detail page (placeholder) |

## Files

### Backend
- `internal/db/queries/questions.sql` - SQL queries with JOINs for creator name
- `internal/service/question.go` - QuestionWithPrice types and LMSR calculation
- `main.go` - Manual route registration for `/questions/{id}`

### Frontend
- `pages/index.go` - Dashboard page with question sections
- `pages/questions/view.go` - Question detail placeholder page
- `components/question_card.go` - QuestionCard, QuestionGrid, QuestionSection components

### Database
- `internal/repository/questions.sql.go` - Generated repository code with ListLiveQuestionsRow and ListResolvedQuestionsRow types

## SQL Queries

### ListLiveQuestions
```sql
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.workspace_id = $1 AND q.status IN ('open', 'closed')
ORDER BY q.created_at DESC;
```

### ListResolvedQuestions
```sql
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.workspace_id = $1 AND q.status = 'resolved'
ORDER BY q.resolved_at DESC
LIMIT $2;
```
