# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Internal prediction market platform for teams. Users create binary YES/NO questions, buy shares using virtual credits, and the market price reflects collective probability estimates. Uses LMSR (Logarithmic Market Scoring Rule) for automated market making.

See `prd/internal-prediction-market.md` for full product requirements including data model, LMSR formulas, and UI specifications.

## Build and Run Commands

```bash
# Run the development server (htmgo includes hot reload)
htmgo run

# Build for production
htmgo build

# Run tests
go test ./...

# Run a single test
go test -run TestName ./path/to/package
```

## Architecture

This project follows htmgo conventions with a layered architecture:

- `cmd/server/` - Application entry point
- `internal/` - Private application code
  - `config/` - Configuration loading (uses godotenv)
  - `db/` - Database connection and migrations
  - `domain/` - Core business entities and interfaces
  - `repository/` - Data access layer (PostgreSQL via pgx)
  - `service/` - Business logic
  - `handler/` - HTTP handlers
- `pages/` - htmgo page components (full pages)
- `partials/` - htmgo partial components (HTMX fragments)
- `static/` - Static assets (CSS, JS, images)

## Key Dependencies

- **htmgo** - Go framework for building HTML components with HTMX
- **chi** - HTTP router
- **pgx** - PostgreSQL driver
- **godotenv** - Environment variable loading

## Domain Entities

- **Workspace** - Organization container with invite codes
- **User** - Member of a workspace with credit balance
- **Question** - Binary prediction with YES/NO shares and LMSR pricing
- **Position** - User's share holdings for a question
- **Trade** - Individual buy transaction with price impact
