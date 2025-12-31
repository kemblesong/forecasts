# ADR-002: Use htmgo as the Web Framework

## Status

Superseded by [ADR-008: Migrate from htmgo to templ](./008-migrate-htmgo-to-templ.md)

## Context

We needed a web framework for building an internal prediction market platform. Key requirements:

- Fast development velocity for a small team
- Simple deployment (ideally single binary)
- Dynamic UI updates for real-time market prices
- Type safety to reduce runtime errors
- Minimal JavaScript complexity

Options considered:
1. Traditional SPA (React/Vue) + Go API
2. Go templates + vanilla JavaScript
3. htmgo (Go components with HTMX)

## Decision

We chose **htmgo** as our web framework.

htmgo compiles Go components directly to HTML and integrates HTMX for dynamic interactions. This gives us:

- Type-safe component system in Go
- Hot reload during development
- Single binary deployment
- No separate frontend build step
- Dynamic updates via HTMX without writing JavaScript

## Consequences

### Positive

- Single language (Go) for entire stack
- Type safety catches errors at compile time
- Simple deployment: one binary includes all templates
- HTMX handles dynamic UI without custom JavaScript
- Built-in Tailwind CSS support

### Negative

- Smaller ecosystem compared to React/Vue
- Team needs to learn htmgo conventions
- Less suitable if we later need complex client-side state
- Limited community resources for troubleshooting
