# ADR-005: Session-Based Authentication with Bcrypt

## Status

Accepted

## Context

We needed authentication for the internal prediction market. Requirements:

- Secure password storage
- Session management for logged-in users
- Simple enough for MVP without external dependencies

Options considered:
1. OAuth/OIDC with external provider (Google, Okta)
2. JWT tokens (stateless)
3. Session-based auth with secure cookies
4. Magic links (passwordless)

## Decision

We chose **session-based authentication** with:

- **Bcrypt** for password hashing (via `golang.org/x/crypto`)
- **Secure, HttpOnly cookies** for session tokens

## Consequences

### Positive

- No external dependencies
- Simple mental model: login creates session, logout destroys it
- HttpOnly cookies prevent XSS from stealing tokens
- Bcrypt is battle-tested for password hashing
- Easy session invalidation

### Negative

- Users must remember another password
- No SSO with existing corporate identity
- Server must store session state

If corporate SSO is later required, we can add OAuth as an additional auth method.
