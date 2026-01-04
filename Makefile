# Load environment variables from .env if it exists
-include .env
export

# Database configuration
DB_URL ?= postgres://forecasts:forecasts@localhost:5433/forecasts?sslmode=disable
MIGRATIONS_DIR = internal/db/migrations

# Tool commands (using go run ensures correct versions from go.mod)
GOOSE = go run github.com/pressly/goose/v3/cmd/goose
SQLC = go run github.com/sqlc-dev/sqlc/cmd/sqlc
TEMPL = go run github.com/a-h/templ/cmd/templ

# Tailwind/DaisyUI/HTMX versions
TAILWIND_VERSION = 4.1.8
DAISYUI_VERSION = 5.0.38
HTMX_VERSION = 2.0.4

.PHONY: help db-up db-down db-logs db-shell db-reset db-seed db-reset-seed migrate-up migrate-down migrate-down-all migrate-status migrate-create generate templ-generate setup test build build-server run dev clean assets css css-watch css-deps worker build-worker up down logs-worker

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sed 's/^[^:]*://' | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Docker commands
db-up: ## Start PostgreSQL container
	docker compose up -d postgres
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker compose exec -T postgres pg_isready -U forecasts -d forecasts > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL is ready!"

db-down: ## Stop PostgreSQL container
	docker compose down

db-logs: ## Show PostgreSQL logs
	docker compose logs -f postgres

db-shell: ## Open psql shell
	docker compose exec postgres psql -U forecasts -d forecasts

db-reset: ## Reset database (WARNING: destroys all data)
	docker compose down -v
	docker compose up -d postgres
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker compose exec -T postgres pg_isready -U forecasts -d forecasts > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL is ready!"

db-seed: ## Load seed data (requires migrations to be applied first)
	@cd $(CURDIR) && psql "$(DB_URL)" -f internal/db/seed/seed.sql

db-reset-seed: db-reset migrate-up db-seed ## Reset database and load seed data

# Migration commands
migrate-up: ## Run all pending migrations
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" up

migrate-down: ## Rollback last migration
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" down

migrate-down-all: ## Rollback all migrations
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" reset

migrate-status: ## Show migration status
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DB_URL)" status

migrate-create: ## Create new migration (usage: make migrate-create name=create_foo)
	@if [ -z "$(name)" ]; then echo "Error: name is required. Usage: make migrate-create name=create_foo"; exit 1; fi
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(name) sql

# Code generation
generate: ## Generate sqlc code
	$(SQLC) generate

templ-generate: ## Generate templ code
	$(TEMPL) generate

# CSS dependencies (standalone tailwindcss + daisyui)
css-deps: ## Download Tailwind CSS and DaisyUI
	@echo "Downloading Tailwind CSS v$(TAILWIND_VERSION)..."
	@if [ "$$(uname)" = "Darwin" ]; then \
		if [ "$$(uname -m)" = "arm64" ]; then \
			curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-macos-arm64; \
			mv tailwindcss-macos-arm64 tailwindcss; \
		else \
			curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-macos-x64; \
			mv tailwindcss-macos-x64 tailwindcss; \
		fi; \
	elif [ "$$(uname)" = "Linux" ]; then \
		if [ "$$(uname -m)" = "aarch64" ]; then \
			curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-linux-arm64; \
			mv tailwindcss-linux-arm64 tailwindcss; \
		else \
			curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v$(TAILWIND_VERSION)/tailwindcss-linux-x64; \
			mv tailwindcss-linux-x64 tailwindcss; \
		fi; \
	else \
		echo "Unsupported OS. Download manually from https://github.com/tailwindlabs/tailwindcss/releases"; \
		exit 1; \
	fi
	@chmod +x tailwindcss
	@echo "Downloading DaisyUI v$(DAISYUI_VERSION)..."
	@curl -sL -o assets/css/daisyui.mjs https://github.com/saadeghi/daisyui/releases/download/v$(DAISYUI_VERSION)/daisyui.mjs
	@curl -sL -o assets/css/daisyui-theme.mjs https://github.com/saadeghi/daisyui/releases/download/v$(DAISYUI_VERSION)/daisyui-theme.mjs
	@echo "CSS dependencies installed!"

# Static assets
assets: ## Copy static assets to dist
	@mkdir -p assets/dist
	@cp assets/*.ico assets/*.png assets/*.svg assets/*.webmanifest assets/dist/ 2>/dev/null || true
	@echo "Downloading HTMX v$(HTMX_VERSION)..."
	@curl -sL -o assets/dist/htmx.min.js https://unpkg.com/htmx.org@$(HTMX_VERSION)/dist/htmx.min.js
	@curl -sL -o assets/dist/response-targets.js https://unpkg.com/htmx-ext-response-targets@$(HTMX_VERSION)/response-targets.js

# CSS (standalone tailwindcss with daisyui)
css: assets ## Build CSS once
	./tailwindcss -i assets/css/input.css -o assets/dist/main.css --minify

css-watch: assets ## Watch and rebuild CSS on changes
	./tailwindcss -i assets/css/input.css -o assets/dist/main.css --watch

# Development
setup: db-up migrate-up generate templ-generate css ## Complete development setup

test: ## Run tests
	go test ./...

build: templ-generate css build-server build-worker ## Build both server and worker

build-server: ## Build the server binary
	go build -o bin/server ./cmd/server

run: ## Run the server
	go run ./cmd/server

dev: ## Run development server with templ watch (run 'make css-watch' in another terminal)
	$(TEMPL) generate --watch --proxy="http://localhost:8080" --cmd="go run ./cmd/server"

clean: ## Clean generated files and build artifacts
	rm -rf bin/
	rm -rf assets/dist/main.css

# Worker commands
worker: ## Run the pulse worker locally
	go run ./cmd/worker

build-worker: ## Build the worker binary
	go build -o bin/worker ./cmd/worker

# Docker commands for full stack
up: ## Start all services (postgres + worker)
	docker compose up -d

down: ## Stop all services
	docker compose down

logs-worker: ## Show worker logs
	docker compose logs -f worker
