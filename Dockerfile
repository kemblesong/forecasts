# Build stage (Debian-based for glibc compatibility with Tailwind binary)
FROM golang:1.25-bookworm AS builder

WORKDIR /app

# Install build dependencies
RUN apt-get update && apt-get install -y --no-install-recommends curl make && rm -rf /var/lib/apt/lists/*

# Copy go mod files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Install goose for migrations (static build for Alpine runtime)
RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@latest

# Generate templ code, build CSS, and compile application (static build for Alpine runtime)
RUN CGO_ENABLED=0 make css-deps build

# Runtime stage
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk add --no-cache ca-certificates

# Copy goose binary from builder
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Copy application binary
COPY --from=builder /app/bin/server ./server

# Copy assets and migrations
COPY --from=builder /app/assets/dist ./assets/dist
COPY --from=builder /app/internal/db/migrations ./migrations

# Copy entrypoint script
COPY --from=builder /app/docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

EXPOSE 3000

ENTRYPOINT ["./docker-entrypoint.sh"]
