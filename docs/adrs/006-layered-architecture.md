# ADR-006: Layered Architecture Pattern

## Status

Accepted

## Context

We needed an application structure that supports:

- Clear separation of concerns
- Testability without database dependencies
- Maintainability as the codebase grows

Options considered:
1. Flat structure (all code in one package)
2. Feature-based modules
3. Layered/Clean architecture

## Decision

We adopted a **layered architecture**:

```
cmd/server/           → Application entry point
internal/
  ├── config/         → Configuration loading
  ├── db/             → Database connection and migrations
  ├── domain/         → Core entities and interfaces
  ├── repository/     → Data access layer
  ├── service/        → Business logic
  └── handler/        → HTTP handlers
pages/                → Full page components (htmgo)
partials/             → HTMX fragment components
```

Dependency flow: `handler → service → repository → db`

## Consequences

### Positive

- Clear responsibilities per layer
- Services can be tested with mock repositories
- Can swap database without changing business logic
- Familiar pattern for Go developers
- `internal/` prevents external imports

### Negative

- More files than flat structure
- Some boilerplate for simple CRUD operations

### Layer Responsibilities

| Layer | Responsibility |
|-------|---------------|
| handler | Parse requests, call services, render responses |
| service | Business logic, validation, orchestration |
| repository | CRUD operations, SQL queries |
| domain | Entity definitions, interfaces |
