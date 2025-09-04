#!/bin/bash

# PostgreSQL initialization script for Pizza Shop
# This script runs after the database is created and migrations are complete

set -e

echo "Starting database seeding process..."

# Wait for the database to be ready
echo "Waiting for database to be ready..."
until pg_isready -h localhost -p 5432 -U dev; do
  echo "PostgreSQL is unavailable - sleeping"
  sleep 2
done

echo "Database is ready, starting seeding..."

# Run the seed script
psql -h localhost -p 5432 -U dev -d app -f /docker-entrypoint-initdb.d/seed.sql

echo "Database seeding completed successfully!"
echo "Admin user: admin@pizzashop.com (password: admin123)"
echo "Sample pizzas and ingredients have been inserted."
