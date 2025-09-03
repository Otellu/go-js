#!/bin/bash

# Data Migration Script: MongoDB to PostgreSQL
# This script helps migrate data from the old Node.js/MongoDB backend to the new Go/PostgreSQL backend

echo "🚀 Starting Pizza Shop Backend Migration from MongoDB to PostgreSQL..."

# Check if required tools are installed
if ! command -v mongoexport &> /dev/null; then
    echo "❌ mongoexport not found. Please install MongoDB tools first."
    exit 1
fi

if ! command -v psql &> /dev/null; then
    echo "❌ psql not found. Please install PostgreSQL client first."
    exit 1
fi

# Configuration
MONGO_URI="mongodb://pizzauser:pizzapass@mongo-db:27017/testdb?authSource=testdb"
POSTGRES_URI="postgres://dev:dev@localhost:5432/pizza_shop?sslmode=disable"
EXPORT_DIR="./migration-data"

echo "📊 Exporting data from MongoDB..."

# Create export directory
mkdir -p $EXPORT_DIR

# Export collections
echo "📤 Exporting users..."
mongoexport --uri="$MONGO_URI" --collection=users --out=$EXPORT_DIR/users.json

echo "📤 Exporting pizzas..."
mongoexport --uri="$MONGO_URI" --collection=pizzas --out=$EXPORT_DIR/pizzas.json

echo "📤 Exporting orders..."
mongoexport --uri="$MONGO_URI" --collection=orders --out=$EXPORT_DIR/orders.json

echo "✅ Data export completed!"
echo ""
echo "📁 Exported files:"
ls -la $EXPORT_DIR/
echo ""
echo "🔧 Next steps:"
echo "1. Start the Go backend: make run"
echo "2. Run database seeding: make seed"
echo "3. The Go backend will automatically create the PostgreSQL schema"
echo "4. You can manually import the exported JSON data if needed"
echo ""
echo "📝 Note: The Go backend includes sample data seeding, so you may not need to import the MongoDB data immediately."
