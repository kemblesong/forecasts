# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache curl make

# Download Tailwind CSS standalone binary
RUN curl -sL https://github.com/tailwindlabs/tailwindcss/releases/download/v4.0.0/tailwindcss-linux-x64 -o /usr/local/bin/tailwindcss && \
    chmod +x /usr/local/bin/tailwindcss

# Copy go mod files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Download DaisyUI and build CSS
RUN curl -sL https://cdn.jsdelivr.net/npm/daisyui@5/daisyui.mjs -o assets/css/daisyui.mjs && \
    tailwindcss -i assets/css/input.css -o assets/dist/main.css --minify

# Install goose for migrations
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Build the application
RUN go run github.com/maddalax/htmgo/cli/htmgo@latest build

# Runtime stage
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk add --no-cache ca-certificates

# Copy goose binary from builder
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Copy application binary
COPY --from=builder /app/dist/forecasts .

# Copy assets and migrations
COPY --from=builder /app/assets/dist ./assets/dist
COPY --from=builder /app/internal/db/migrations ./migrations

# Copy entrypoint script
COPY --from=builder /app/docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

EXPOSE 3000

ENTRYPOINT ["./docker-entrypoint.sh"]
