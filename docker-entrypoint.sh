#!/bin/sh
set -e

echo "Running database migrations..."
goose -dir ./migrations postgres "$DATABASE_URL" up

echo "Starting application..."
exec ./forecasts
