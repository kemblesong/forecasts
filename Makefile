# Load environment variables from .env if it exists
-include .env
export

# Database configuration
DB_URL ?= postgres://forecasts:forecasts@localhost:5433/forecasts?sslmode=disable
MIGRATIONS_DIR = internal/db/migrations

# Tool commands (using go run ensures correct versions from go.mod)
GOOSE = go run github.com/pressly/goose/v3/cmd/goose
SQLC = go run github.com/sqlc-dev/sqlc/cmd/sqlc
HTMGO = go run github.com/maddalax/htmgo/cli/htmgo

.PHONY: help db-up db-down db-logs db-shell db-reset migrate-up migrate-down migrate-down-all migrate-status migrate-create generate setup test build run clean css css-watch

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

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

# CSS (standalone tailwindcss with daisyui)
css: ## Build CSS once
	./tailwindcss -i assets/css/input.css -o assets/dist/main.css --minify

css-watch: ## Watch and rebuild CSS on changes
	./tailwindcss -i assets/css/input.css -o assets/dist/main.css --watch

# Development
setup: db-up migrate-up generate css ## Complete development setup

test: ## Run tests
	go test ./...

build: css ## Build the application
	$(HTMGO) build

run: ## Run development server (run 'make css-watch' in another terminal)
	$(HTMGO) run

clean: ## Clean generated files and build artifacts
	rm -rf dist/
	rm -rf .htmgo/
	rm -rf assets/dist/main.css
