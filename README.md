# Forecasts

AI-powered research platform for teams. Create questions and let AI agents continuously research, analyze, and update probability estimates with reasoning and sources.

## Prerequisites

- Go 1.22+
- Docker (for PostgreSQL)
- curl (for downloading CSS tools)
- OpenAI API key
- Tavily API key

## Quick Start

```bash
make css-deps  # Download Tailwind CSS + DaisyUI (first time only)
make setup     # Starts PostgreSQL, runs migrations, generates code, builds CSS
make run       # Start web server
make worker    # Start AI research worker (in separate terminal)
```

## Environment Variables

Copy `.env.example` to `.env` and configure:

```bash
# Required for AI research
OPENAI_API_KEY=sk-...
TAVILY_API_KEY=tvly-...

# Optional (defaults work for local development)
OPENAI_MODEL=gpt-6-luna
DATABASE_URL=postgres://forecasts:forecasts@localhost:5433/forecasts?sslmode=disable
PORT=8080
```

## Setup (Step by Step)

1. Copy `.env.example` to `.env` and add your API keys

2. Download CSS dependencies (first time only):
   ```bash
   make css-deps
   ```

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

6. Build CSS:
   ```bash
   make css
   ```

7. Start the web server:
   ```bash
   make run
   ```

8. Start the AI worker (in a separate terminal):
   ```bash
   make worker
   ```

## How It Works

1. **Create a Question** - Ask any yes/no question (e.g., "Will Competitor X launch their SDK in Q1?")
2. **Set Research Frequency** - Choose how often the AI researches (30min, hourly, 6h, daily)
3. **AI Researches** - The worker searches the web, analyzes findings, and updates probability
4. **View Timeline** - See probability changes over time with reasoning and source links
5. **Resolve** - Mark the final outcome when the question resolves

## Make Commands

Run `make help` to see all available commands:

| Command | Description |
|---------|-------------|
| `make setup` | Complete dev setup (db + migrations + codegen + css) |
| `make run` | Run the web server |
| `make worker` | Run the AI research worker |
| `make dev` | Run development server with templ hot reload |
| `make test` | Run tests |
| `make build` | Build for production (server + worker) |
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

## Architecture

```
cmd/
  server/     # Web server
  worker/     # AI research worker (processes questions on schedule)
internal/
  service/
    pulse.go  # AI research logic (Tavily search + OpenAI analysis)
templates/    # templ HTML templates
```

## CSS Toolchain

This project uses **Tailwind CSS v4** with **DaisyUI v5** for styling, without Node.js:

- **Tailwind CSS**: Uses the [standalone CLI](https://tailwindcss.com/blog/standalone-cli) binary
- **DaisyUI**: Loaded as an ESM plugin via `@plugin` directive

Run `make css-deps` to download dependencies (not checked into git).

## Tech Stack

- **Backend:** Go + Chi router
- **Templating:** templ (type-safe Go HTML)
- **Frontend:** HTMX + Tailwind CSS v4 + DaisyUI v5
- **Database:** PostgreSQL (pgx driver)
- **Migrations:** Goose
- **Query Generation:** sqlc
- **AI:** OpenAI (`gpt-6-luna` by default) + Tavily Search API
