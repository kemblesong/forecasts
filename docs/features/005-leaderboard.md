# Leaderboard

## Overview

Displays the top 5 users in the workspace ranked by credit balance. The leaderboard shows each user's rank, avatar, name, credits, role, and membership date. Accessible via the navbar.

## User Flow

### View Leaderboard
1. User clicks "Leaderboard" link in navbar
2. System navigates to `/leaderboard`
3. System fetches top 5 users by credit balance
4. Page displays ranked list with:
   - Rank position (medals for top 3)
   - User avatar (or initials if no avatar)
   - User name
   - Role badge (Owner/Member)
   - Membership date
   - Credit balance

## Technical Implementation

### Leaderboard Display

Each row shows:
- **Rank** - Position 1-5, with medal emojis for top 3
- **Avatar** - User's avatar image or initials fallback
- **Name** - User's display name (truncated if long)
- **Role badge** - "Owner" badge for workspace owners
- **Member since** - Formatted as "Jan 2006"
- **Credits** - Current credit balance as badge

### Ranking

Users are ordered by `credit_balance DESC`, limited to 5 results. The existing `GetLeaderboard` SQL query handles this ordering.

### Avatar Handling

- If `avatar_url` is set, displays the image
- If no avatar, displays initials extracted from the user's name
- Initials use first letter of first two words, or first two letters of single word

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/leaderboard` | GET | Yes | Leaderboard page |

## Files

### Backend
- `internal/handler/pages.go` - Leaderboard handler fetching top 5 users
- `internal/db/queries/users.sql` - GetLeaderboard query (pre-existing)

### Frontend
- `templates/pages/leaderboard.templ` - Leaderboard page template
- `templates/layouts/root.templ` - Navbar with leaderboard link
- `templates/components/avatar.templ` - Avatar component (pre-existing)
- `templates/components/badge.templ` - Badge components (pre-existing)

### Database
- `internal/repository/users.sql.go` - Generated GetLeaderboard function

## SQL Query

### GetLeaderboard (pre-existing)
```sql
SELECT * FROM users
WHERE workspace_id = $1
ORDER BY credit_balance DESC
LIMIT $2;
```
