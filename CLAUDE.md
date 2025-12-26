# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Internal prediction market platform for teams. Users create binary YES/NO questions, buy shares using virtual credits, and the market price reflects collective probability estimates. Uses LMSR (Logarithmic Market Scoring Rule) for automated market making.

## Documentation

- `docs/prd.md` - Full product requirements including data model, LMSR formulas, and UI specifications
- `docs/adrs/` - Architecture Decision Records documenting significant technical decisions
- `docs/features/` - Feature specifications with user flows, routes, and implementation details

## Build and Run Commands

```bash
# Quick setup (starts DB, runs migrations, generates code)
make setup

# Run the development server (htmgo includes hot reload)
make run

# Build for production
make build

# Run tests
make test

# Run a single test
go test -run TestName ./path/to/package

# Database commands
make db-up          # Start PostgreSQL
make db-down        # Stop PostgreSQL
make db-shell       # Open psql shell
make db-reset       # Reset database (destroys data)

# Migration commands
make migrate-up     # Run pending migrations
make migrate-down   # Rollback last migration
make migrate-status # Show migration status
make migrate-create name=create_foo  # Create new migration

# Code generation
make generate       # Generate sqlc code from queries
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
- **goose** - Database migrations
- **sqlc** - Type-safe SQL code generation

## Domain Entities

- **Workspace** - Organization container with invite codes
- **User** - Member of a workspace with credit balance
- **Question** - Binary prediction with YES/NO shares and LMSR pricing
- **Position** - User's share holdings for a question
- **Trade** - Individual buy transaction with price impact
