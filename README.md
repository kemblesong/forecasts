# Forecasts

Team intelligence platform that combines crowdsourced forecasts with AI-driven research. Create questions answered by either human trading (Crowd Market) or autonomous AI agents (AI Pulse).

## Prerequisites

- Go 1.22+
- Docker (for PostgreSQL)
- curl (for downloading CSS tools)

## Quick Start

```bash
make css-deps  # Download Tailwind CSS + DaisyUI (first time only)
make setup     # Starts PostgreSQL, runs migrations, generates code, builds CSS
make run       # Start development server
```

## Setup (Step by Step)

1. Copy `.env.example` to `.env` (optional - defaults work out of the box)

2. Download CSS dependencies (first time only):
   ```bash
   make css-deps
   ```
   This downloads the standalone Tailwind CSS v4 binary and DaisyUI v5 plugin.

3. Start the database:
   ```bash
   make db-up
   ```

4. Run migrations:
   ```bash
   make migrate-up
   ```

5. Generate database code:
   ```bash
   make generate
   ```

6. Build CSS (required before first run):
   ```bash
   make css
   ```

7. Start the dev server:
   ```bash
   make run
   ```

For active CSS development, run `make css-watch` in a separate terminal to rebuild CSS on changes.

## Make Commands

Run `make help` to see all available commands:

| Command | Description |
|---------|-------------|
| `make setup` | Complete dev setup (db + migrations + codegen + css) |
| `make run` | Run the server |
| `make dev` | Run development server with templ hot reload |
| `make test` | Run tests |
| `make build` | Build for production |
| `make templ-generate` | Generate Go code from .templ files |
| `make db-up` | Start PostgreSQL container |
| `make db-down` | Stop PostgreSQL container |
| `make db-shell` | Open psql shell |
| `make db-reset` | Reset database (destroys all data) |
| `make migrate-up` | Run pending migrations |
| `make migrate-down` | Rollback last migration |
| `make migrate-status` | Show migration status |
| `make migrate-create name=foo` | Create new migration |
| `make generate` | Generate sqlc code |
| `make css-deps` | Download Tailwind CSS + DaisyUI |
| `make css` | Build CSS once |
| `make css-watch` | Watch and rebuild CSS on changes |

## CSS Toolchain

This project uses **Tailwind CSS v4** with **DaisyUI v5** for styling, without Node.js:

- **Tailwind CSS**: Uses the [standalone CLI](https://tailwindcss.com/blog/standalone-cli) binary (no npm required)
- **DaisyUI**: Loaded as an ESM plugin via `@plugin` directive in `assets/css/input.css`

The CSS dependencies are not checked into git. Run `make css-deps` to download them:
- `./tailwindcss` - Standalone Tailwind v4 binary for your platform
- `assets/css/daisyui.mjs` - DaisyUI v5 ESM plugin
- `assets/css/daisyui-theme.mjs` - DaisyUI theme utilities

## Tech Stack

- **Backend:** Go + Chi router
- **Templating:** templ (type-safe Go HTML)
- **Frontend:** HTMX + Tailwind CSS v4 + DaisyUI v5
- **Database:** PostgreSQL (pgx driver)
- **Migrations:** Goose
- **Query Generation:** sqlc
