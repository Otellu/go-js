#!/usr/bin/env bash
set -euo pipefail

# PostgreSQL initialization script
# This runs inside the Postgres container during first initialization
# The seed.sql file (10-seed.sql) runs before this (20-init-seed.sh)

echo "Running 20-init-seed.sh..."

# The seed.sql file already handles everything including:
# - Creating tables if they don't exist
# - Inserting initial data with ON CONFLICT DO NOTHING
# So this script just logs success

echo "Database initialization completed successfully!"
echo ""
echo "========================================="
echo "Pizza Shop Database Ready!"
echo "========================================="
echo "Admin credentials:"
echo "  Email: admin@pizzashop.com"
echo "  Password: password"
echo ""
echo "Sample user credentials:"
echo "  Email: user@pizzashop.com" 
echo "  Password: password"
echo ""
echo "Sample pizzas and ingredients have been loaded."
echo "========================================="