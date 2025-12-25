# Forecasts

Internal prediction market platform for teams. Uses LMSR (Logarithmic Market Scoring Rule) for instant liquidity pricing.

## Prerequisites

- Go 1.22+
- PostgreSQL
- [htmgo](https://htmgo.dev) CLI: `go install github.com/maddalax/htmgo/cli/htmgo@latest`

## Setup

1. Create a PostgreSQL database

2. Copy `.env.example` to `.env` and configure:
   ```
   DATABASE_URL=postgres://user:pass@localhost:5432/forecasts
   ```

3. Run migrations:
   ```bash
   # TODO: Add migration command once goose/migrate is set up
   ```

4. Start the dev server:
   ```bash
   htmgo run
   ```

## Tech Stack

- **Backend:** Go + htmgo + Chi
- **Frontend:** HTMX + Tailwind CSS
- **Database:** PostgreSQL (pgx driver)
