# Post Question

## Overview

Allows workspace members to create new prediction questions. Questions are binary YES/NO predictions with resolution deadlines and use LMSR (Logarithmic Market Scoring Rule) for automated market making.

## User Flow

### Create Question
1. User clicks "New Question" button in navbar
2. Visits `/questions/new`
3. Fills in form fields:
   - **Title**: The prediction statement (e.g., "Will we ship Feature X by March 1?")
   - **Description**: Context and resolution criteria
   - **Resolution Deadline**: When the market closes
4. System validates inputs:
   - All fields required
   - Deadline must be in the future
5. Question created with LMSR defaults
6. User redirected to dashboard

## Technical Implementation

### Initial State (LMSR Defaults)
- `status = "open"` - Question is active
- `yes_shares = 0`, `no_shares = 0` - 50% initial probability
- `liquidity_param = 100` - Fixed for MVP (controls price sensitivity)

### Price Calculation
Initial price for both YES and NO is 50¢. The LMSR formula:

```
P(yes) = e^(q_yes / b) / [e^(q_yes / b) + e^(q_no / b)]
```

Where `b` is the liquidity parameter (100).

### Validation Rules
| Field | Rules |
|-------|-------|
| Title | Required, trimmed |
| Description | Required, trimmed |
| Resolution Deadline | Required, must be in future |

### Error Handling
- Validation errors re-render form with error message
- Form values preserved on error for better UX
- HTMX swaps the form container with updated content

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/questions/new` | GET | Yes | Create question page |
| `/partials/questions/SubmitCreateQuestion` | POST | Yes | Form submission (HTMX) |

## Files

### Backend
- `internal/service/question.go` - Question creation logic with validation
- `main.go` - QuestionService registration

### Frontend
- `pages/questions/new.go` - Create question page
- `partials/questions/create.go` - Form partial and submission handler
- `components/form.go` - TextAreaField component
- `pages/root.go` - Navbar with "New Question" button

### Database
- `internal/db/migrations/003_create_questions.sql` - Questions table
- `internal/db/queries/questions.sql` - SQL queries
- `internal/repository/questions.sql.go` - Generated repository code
