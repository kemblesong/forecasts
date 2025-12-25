# ADR-003: Use PostgreSQL with pgx Driver

## Status

Accepted

## Context

We needed a database for storing users, workspaces, prediction questions, trades, and credit balances. The prediction market involves financial-style transactions where data integrity is critical.

Options considered:
1. PostgreSQL with `database/sql`
2. PostgreSQL with pgx
3. SQLite
4. MySQL/MariaDB

## Decision

We chose **PostgreSQL** as our database with **pgx** as the driver.

PostgreSQL provides ACID compliance for transaction integrity. pgx provides better ergonomics and performance than the standard `database/sql` library.

## Consequences

### Positive

- ACID transactions ensure credit balances and share quantities stay consistent
- pgx is faster and more ergonomic than database/sql
- PostgreSQL-specific features available if needed
- Easy to find hosting providers
- Strong community and tooling

### Negative

- Requires running a separate database process
- Slightly more complex local development setup
- pgx API differs from standard library (less portable)
