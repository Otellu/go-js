# Database Seeding

This directory contains the database seeding setup for the Pizza Shop application.

## Files

- `seed.sql` - SQL script containing sample data (admin user, pizzas, ingredients)
- `init-seed.sh` - Shell script that runs the seeding process
- `README.md` - This documentation file

## How It Works

When PostgreSQL starts in Docker, it automatically executes any `.sql` and `.sh` files found in `/docker-entrypoint-initdb.d/`. Our setup:

1. **seed.sql** - Contains all the INSERT statements for sample data
2. **init-seed.sh** - Shell script that ensures proper execution order
3. **docker-compose.yml** - Mounts these files into the PostgreSQL container

## Sample Data

The seed script creates:

### Admin User

- **Email**: `admin@pizzashop.com`
- **Password**: `admin123`
- **Role**: `admin`

### Sample Pizzas

- Margherita ($12.99) - Vegetarian
- Pepperoni ($14.99) - Non-vegetarian
- Vegetarian ($13.99) - Vegetarian
- BBQ Chicken ($16.99) - Non-vegetarian
- Hawaiian ($15.99) - Non-vegetarian
- Supreme ($17.99) - Non-vegetarian
- Cheese ($11.99) - Vegetarian
- Meat Lovers ($18.99) - Non-vegetarian

Each pizza includes detailed ingredients.

## Usage

The seeding happens automatically when you start the PostgreSQL container:

```bash
# Start the database (seeding happens automatically)
docker-compose up postgres

# Or start everything
docker-compose up
```

## Manual Seeding

If you need to run the seed script manually:

```bash
# Connect to the database and run the seed script
psql -h localhost -p 5432 -U dev -d app -f database/seed.sql
```

## Notes

- The script uses `ON CONFLICT DO NOTHING` to prevent duplicate entries
- Password hash is pre-computed for `admin123` using bcrypt
- All timestamps are set automatically by the database
