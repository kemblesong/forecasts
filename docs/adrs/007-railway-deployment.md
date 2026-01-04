# ADR-007: Railway Deployment

## Status

Accepted

## Context

We need a deployment strategy for the prediction market platform. Requirements:

- PostgreSQL database support
- Automatic TLS termination
- Simple CI/CD from GitHub
- Support for Go + htmgo build process (CSS compilation, binary build)
- Database migrations on deploy

Options considered:
1. **Railway** - PaaS with PostgreSQL plugin, Dockerfile support
2. **Fly.io** - Similar PaaS with more regions
3. **Self-hosted VPS** - More control, more maintenance

## Decision

We chose **Railway.com** with a Dockerfile-based deployment.

Railway provides:

- Managed PostgreSQL with automatic `DATABASE_URL` injection
- Native Dockerfile support for custom build process
- GitHub integration for automatic deploys
- Automatic TLS/HTTPS termination
- Simple environment variable management

The platform has two services, each with its own Dockerfile:

| Service | Dockerfile | Description |
|---------|------------|-------------|
| Server | `Dockerfile.server` | Web server (runs migrations on startup) |
| Worker | `Dockerfile.worker` | Background pulse worker for AI-driven updates |

`Dockerfile.server` handles:

- Downloading standalone Tailwind CSS binary (no Node.js required)
- Compiling CSS with DaisyUI
- Building the Go web server
- Installing goose for migrations

`Dockerfile.worker` handles:

- Building the Go pulse worker binary

Migrations run automatically on server startup via an entrypoint script.

## Consequences

### Positive

- Zero-ops PostgreSQL management
- Simple deploy: push to GitHub
- No Node.js in build (standalone Tailwind)
- Migrations run automatically on each deploy
- Built-in HTTPS

### Negative

- Vendor lock-in to Railway's platform
- Cold start latency on free/hobby tiers
- Limited to Railway's supported regions
- Docker build adds complexity vs native buildpacks
