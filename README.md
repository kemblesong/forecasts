# Forecasts

Internal prediction market platform for teams. Uses LMSR (Logarithmic Market Scoring Rule) for instant liquidity pricing.

## Prerequisites

- Go 1.22+
- Docker (for PostgreSQL)

## Quick Start

```bash
make setup  # Starts PostgreSQL, runs migrations, generates code, builds CSS
make run    # Start development server
```

## Setup (Step by Step)

1. Copy `.env.example` to `.env` (optional - defaults work out of the box)

2. Start the database:
   ```bash
   make db-up
   ```

3. Run migrations:
   ```bash
   make migrate-up
   ```

4. Generate database code:
   ```bash
   make generate
   ```

5. Build CSS (required before first run):
   ```bash
   make css
   ```

6. Start the dev server:
   ```bash
   make run
   ```

For active CSS development, run `make css-watch` in a separate terminal to rebuild CSS on changes.

## Make Commands

Run `make help` to see all available commands:

| Command | Description |
|---------|-------------|
| `make setup` | Complete dev setup (db + migrations + codegen + css) |
| `make run` | Run development server with hot reload |
| `make test` | Run tests |
| `make build` | Build for production |
| `make db-up` | Start PostgreSQL container |
| `make db-down` | Stop PostgreSQL container |
| `make db-shell` | Open psql shell |
| `make db-reset` | Reset database (destroys all data) |
| `make migrate-up` | Run pending migrations |
| `make migrate-down` | Rollback last migration |
| `make migrate-status` | Show migration status |
| `make migrate-create name=foo` | Create new migration |
| `make generate` | Generate sqlc code |
| `make css` | Build CSS once |
| `make css-watch` | Watch and rebuild CSS on changes |

## Tech Stack

- **Backend:** Go + htmgo + Chi
- **Frontend:** HTMX + Tailwind CSS
- **Database:** PostgreSQL (pgx driver)
- **Migrations:** Goose
- **Query Generation:** sqlc
