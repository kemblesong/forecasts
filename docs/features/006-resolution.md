# Question Resolution & My Questions

## Overview

Enables question creators and workspace owners to resolve closed prediction questions, triggering automatic payouts to winning shareholders. Also provides a dedicated page for users to manage questions they've created.

## User Flows

### Resolve a Question

1. User navigates to question detail page (`/questions/{id}`)
2. If question is **closed** (past deadline) AND user is **creator or workspace owner**:
   - Resolution section appears with warning styling
   - Shows "Resolve YES" and "Resolve NO" buttons
3. User clicks a resolution button
4. Confirmation modal opens showing:
   - Question title
   - Selected outcome
   - Payout explanation: "1 credit per winning share"
5. User clicks "Confirm"
6. Resolution executes atomically:
   - Question status updated to "resolved"
   - `resolved_outcome`, `resolved_by`, `resolved_at` fields set
   - All winning shareholders receive credits (1 per share)
7. Page refreshes to show resolved state

### View My Questions

1. User clicks "My Questions" in the account dropdown menu
2. Page displays all questions created by the user
3. Questions are ordered by priority:
   - **Closed** (awaiting resolution) - shown first with warning highlight
   - **Open** (active trading)
   - **Resolved** (historical)
4. User clicks a question card to navigate to detail page

## Authorization

| Role | Can Resolve |
|------|-------------|
| Question creator | Yes |
| Workspace owner (`role = "owner"`) | Yes |
| Other workspace members | No |

## Payout Logic

When a question resolves with outcome `yes` or `no`:

1. Fetch all positions for the question
2. For each position:
   - Get winning shares (`yes_shares` if outcome is "yes", else `no_shares`)
   - Add `floor(winning_shares)` credits to user's balance
3. Losing shares pay nothing

**Example:**
- Alice has 60 YES shares, 20 NO shares
- Question resolves YES
- Alice receives 60 credits

## Technical Implementation

### Atomic Resolution Transaction

The entire resolution happens in a single database transaction:

```
1. Get question, validate status == "closed"
2. Validate user is creator OR owner
3. Update question: status='resolved', resolved_outcome, resolved_by, resolved_at
4. Get all positions for question
5. For each position with winning shares > 0:
   - UPDATE users SET credit_balance = credit_balance + floor(winning_shares)
6. Commit transaction
```

### Validation Rules

| Check | Error |
|-------|-------|
| `outcome not in ["yes", "no"]` | "Outcome must be 'yes' or 'no'" |
| `question.Status == "open"` | "Question must be closed before resolving" |
| `question.Status == "resolved"` | "Question is already resolved" |
| User is not creator AND not owner | "Only the creator or workspace owner can resolve" |

### My Questions Query

Orders questions for actionable items first:

```sql
SELECT q.*, u.name as creator_name
FROM questions q
JOIN users u ON q.created_by = u.id
WHERE q.created_by = $1
ORDER BY
    CASE WHEN q.status = 'closed' THEN 0
         WHEN q.status = 'open' THEN 1
         ELSE 2 END,
    q.created_at DESC;
```

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/my-questions` | GET | Yes | My Questions page |
| `/partials/resolution/modal` | GET | Yes | Resolution confirmation modal |
| `/partials/resolution/submit` | POST | Yes | Execute resolution |

## Files

### Backend

- `internal/service/resolution.go` - ResolutionService with payout logic
- `internal/service/question.go` - ListQuestionsByCreator method
- `internal/handler/resolution_partials.go` - ResolveModal, SubmitResolve handlers
- `internal/handler/pages.go` - MyQuestions handler, CanResolve in ViewQuestion
- `main.go` - ResolutionService and handler registration

### Frontend

- `templates/pages/questions/view.templ` - Resolution section (when closed + authorized)
- `templates/pages/questions/my_questions.templ` - My Questions page
- `templates/partials/resolution/resolve_modal.templ` - Confirmation modal
- `templates/layouts/root.templ` - "My Questions" navbar link

### Database

- `internal/db/queries/questions.sql` - ListQuestionsByCreator, ResolveQuestion queries
- `internal/db/queries/positions.sql` - GetPositionsByQuestion query
- `internal/db/queries/users.sql` - UpdateUserCredits query

## UI States

### Question Detail Page

| Status | User Role | UI |
|--------|-----------|-----|
| open | Any | Trading buttons |
| closed | Creator or Owner | Resolution section with YES/NO buttons |
| closed | Other member | No action available |
| resolved | Any | Resolved badge, no actions |

### My Questions Page

| Status | Card Style |
|--------|------------|
| closed | Warning border, "Needs resolution" badge |
| open | Standard card, "Open" badge |
| resolved | Standard card, "Resolved YES/NO" badge |

## Edge Cases

- **No positions exist**: Resolution succeeds, no payouts issued
- **Fractional shares**: Uses `floor()` to round down (e.g., 10.7 shares = 10 credits)
- **Concurrent resolution attempts**: Second attempt fails with "already resolved"
- **User deletes account**: Positions remain, payouts skip deleted users
