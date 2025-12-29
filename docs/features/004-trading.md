# Trading

## Overview

Allows users to buy YES or NO shares on prediction questions using virtual credits. Prices are calculated using LMSR (Logarithmic Market Scoring Rule), meaning prices move based on demand - buying YES shares increases the YES price, and vice versa.

## User Flow

### Buy Shares
1. User navigates to question detail page (`/questions/{id}`)
2. Views current probability, their position (if any), and trading buttons
3. Clicks "Buy YES" or "Buy NO" button
4. Buy modal opens with:
   - Current price (implied probability)
   - Credits input field
   - Real-time preview (shares received, new probability, potential payout)
   - User's credit balance
5. User enters credits to spend
6. Preview updates via HTMX (debounced 300ms)
7. User clicks "Confirm"
8. Trade executes atomically:
   - Credits deducted from user balance
   - Shares added to user's position
   - Question's share totals updated
   - Trade recorded in audit trail
9. Page refreshes to show updated state

## LMSR Formulas

### Price Formula
```
P(yes) = e^(q_yes / b) / [e^(q_yes / b) + e^(q_no / b)]
P(no) = 1 - P(yes)
```

Where:
- `q_yes` = total YES shares outstanding
- `q_no` = total NO shares outstanding
- `b` = liquidity parameter (100 for MVP)

### Cost to Buy Shares
```
cost = b × ln[e^((q_side + shares)/b) + e^(q_other/b)] - b × ln[e^(q_side/b) + e^(q_other/b)]
```

### Shares from Credits
The cost formula is inverted using binary search to find how many shares a given credit amount will purchase.

## Technical Implementation

### Atomic Transaction
The trade execution happens in a single database transaction:

1. Validate question status == "open"
2. Validate user has sufficient credits
3. Calculate shares for credits
4. Deduct credits from user (`UPDATE users SET credit_balance = credit_balance - $credits`)
5. Update question shares (`UPDATE questions SET yes_shares = $new_yes, no_shares = $new_no`)
6. Upsert position (uses `ON CONFLICT DO UPDATE` to add shares to existing position)
7. Create trade record with price_before and price_after

### Validation Rules
| Check | Error |
|-------|-------|
| `credits <= 0` | "Amount must be positive" |
| `credits > user.CreditBalance` | "Insufficient credit balance" |
| `question.Status != "open"` | "Question is not open for trading" |
| `side not in ["yes", "no"]` | "Side must be 'yes' or 'no'" |

### Price Impact
Each trade moves the price. Example with b=100:

| Event | YES Shares | NO Shares | YES Price |
|-------|------------|-----------|-----------|
| Market opens | 0 | 0 | 50% |
| Alice buys 50 YES | 50 | 0 | 62% |
| Bob buys 30 NO | 50 | 30 | 55% |
| Carol buys 100 YES | 150 | 30 | 77% |

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/questions/{id}` | GET | Yes | Question detail page with trading UI |
| `/partials/trades/BuyModal` | GET | Yes | Buy modal (HTMX) |
| `/partials/trades/TradePreview` | POST | Yes | Real-time preview (HTMX) |
| `/partials/trades/SubmitTrade` | POST | Yes | Execute trade (HTMX) |

## Files

### Backend
- `internal/service/trade.go` - TradeService with LMSR calculations and ExecuteTrade
- `internal/service/question.go` - CalculateYesPrice, GetQuestionByID
- `main.go` - TradeService registration

### Frontend
- `pages/questions/view.go` - Question detail page with trading buttons
- `partials/trades/buy_modal.go` - Buy modal, preview, and submit handlers
- `components/button.go` - ButtonSuccess/ButtonError for trading buttons
- `components/modal.go` - Modal components

### Database
- `internal/db/queries/trades.sql` - CreateTrade query
- `internal/db/queries/positions.sql` - UpsertPosition query
- `internal/db/queries/users.sql` - UpdateUserCredits query
- `internal/db/queries/questions.sql` - UpdateQuestionShares query

## Data Model

### Position
User's holdings for a specific question:
- `user_id`, `question_id` - Composite unique key
- `yes_shares`, `no_shares` - Share quantities
- `total_cost` - Cumulative credits invested

### Trade
Immutable audit trail of transactions:
- `user_id`, `question_id`, `side`
- `shares`, `cost` - Trade details
- `price_before`, `price_after` - Price impact tracking
- `created_at` - Timestamp

## Payout (Resolution)

When a question resolves:
- Winning shares pay out 1 credit each
- Losing shares pay out 0 credits
- Example: Alice bought 60 YES shares for 40 credits. If YES wins, she receives 60 credits (20 profit).

## Trade Activity Timeline

The question detail page displays an anonymous timeline of recent trades, showing market activity without revealing trader identities.

### Display
Each trade shows:
- **Side**: YES (green) or NO (red)
- **Shares**: Number of shares purchased
- **Cost**: Credits spent
- **Price impact**: Probability before → after (e.g., "42% → 47%")
- **Timestamp**: Relative time (e.g., "2 hours ago", "1 day ago")

### Privacy
- Trades are fully anonymous - no user information is displayed
- Helps users understand market dynamics without compromising privacy

### Implementation
- Location: `pages/questions/view.go`
- Uses existing `GetTradesByQuestion` repository query
- Limited to 20 most recent trades for performance
- `timeAgo()` helper formats relative timestamps

## MVP Constraints

- **Buy only**: No selling shares (V1+)
- **Fixed liquidity**: b=100 for all questions
- **Binary only**: YES/NO questions only
