#!/usr/bin/env bash
set -euo pipefail

# PostgreSQL initialization script for Pizza Shop
# This script runs inside the Postgres container on first initialization
# when the data directory is empty

echo "Running 20-init-seed.sh..."

# Use environment variables from container
: "${POSTGRES_USER:=dev}"
: "${POSTGRES_PASSWORD:=dev}"
: "${POSTGRES_DB:=app}"

# Wait for server to accept connections (paranoid guard)
echo "Waiting for PostgreSQL to be ready..."
until pg_isready -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" -h localhost -p 5432 >/dev/null 2>&1; do
  echo "PostgreSQL is unavailable - sleeping"
  sleep 1
done

echo "Database is ready, checking if seeding is needed..."

# Check if we've already seeded (make it idempotent)
ALREADY_SEEDED=$(psql "postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:5432/${POSTGRES_DB}?sslmode=disable" -tAc "SELECT COUNT(*) FROM information_schema.tables WHERE table_name='users'" 2>/dev/null || echo "0")

if [ "$ALREADY_SEEDED" = "0" ]; then
  echo "First initialization, running seed script..."
  psql "postgresql://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:5432/${POSTGRES_DB}?sslmode=disable" -f /docker-entrypoint-initdb.d/10-seed.sql
  echo "Database seeding completed successfully!"
  echo "Admin user: admin@pizzashop.com (password: admin123)"
  echo "Sample pizzas and ingredients have been inserted."
else
  echo "Database already seeded, skipping..."
fi

echo "20-init-seed.sh done."