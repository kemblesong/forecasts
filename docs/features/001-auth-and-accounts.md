# Authentication & Accounts

## Overview

User authentication and workspace management for the prediction market platform. Users can create new workspaces or join existing ones via invite codes.

## User Flows

### 1. Create Workspace (Signup)
1. User visits `/signup`
2. Enters workspace name, their name, email, and password
3. System creates workspace and user in a transaction
4. User becomes workspace owner with 1000 credits
5. Redirected to dashboard

### 2. Login
1. User visits `/login`
2. Enters email and password
3. System validates credentials and creates session
4. Redirected to dashboard

### 3. Join Workspace
1. User receives invite link (`/join?code=ABC123`)
2. Visits link, enters name, email, and password
3. System creates user as member of the workspace
4. User starts with 1000 credits
5. Redirected to dashboard

### 4. Logout
1. User clicks logout
2. Session deleted from database
3. Cookie cleared
4. Redirected to login page

## Technical Implementation

### Session Management
- Sessions stored in PostgreSQL `sessions` table
- 64-character random token (32 bytes hex encoded)
- 7-day expiration
- HttpOnly, Secure (production), SameSite=Lax cookies

### Password Security
- Bcrypt hashing with default cost (10)
- Passwords validated server-side only

### Database Tables

**sessions**
| Column | Type | Description |
|--------|------|-------------|
| id | UUID | Primary key |
| user_id | UUID | Foreign key to users |
| token | VARCHAR(64) | Session token (indexed) |
| expires_at | TIMESTAMPTZ | Expiration time |
| created_at | TIMESTAMPTZ | Creation time |

## Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/login` | GET | No | Login page |
| `/login` | POST | No | Login form submission |
| `/signup` | GET | No | Signup + create workspace |
| `/signup` | POST | No | Signup form submission |
| `/join` | GET | No | Join workspace page |
| `/join` | POST | No | Join form submission |
| `/logout` | POST | Yes | End session |

## Files

### Database
- `internal/db/migrations/006_create_sessions.sql`
- `internal/db/queries/sessions.sql`

### Backend
- `internal/config/config.go` - Configuration loading
- `internal/service/auth.go` - Authentication logic
- `internal/service/workspace.go` - Workspace creation
- `internal/handler/middleware.go` - Auth middleware
- `internal/handler/auth.go` - HTTP handlers

### Frontend
- `pages/__layout.go` - Base HTML layout
- `pages/login.go` - Login page
- `pages/signup.go` - Signup page
- `pages/join.go` - Join workspace page
- `partials/auth/login_form.go` - Login form partial
- `partials/auth/signup_form.go` - Signup form partial
- `partials/auth/join_form.go` - Join form partial
