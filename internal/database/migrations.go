package database

import (
	"context"
	"fmt"
	"log"
)

func (db *DB) RunMigrations(ctx context.Context) error {
	log.Println("Running database migrations...")

	// Create users table
	if err := db.createUsersTable(ctx); err != nil {
		return fmt.Errorf("failed to create users table: %v", err)
	}

	// Create pizzas table
	if err := db.createPizzasTable(ctx); err != nil {
		return fmt.Errorf("failed to create pizzas table: %v", err)
	}

	// Create pizza ingredients table
	if err := db.createPizzaIngredientsTable(ctx); err != nil {
		return fmt.Errorf("failed to create pizza ingredients table: %v", err)
	}
	// Create ingredients table (stock)
	if err := db.createIngredientsTable(ctx); err != nil {
		return fmt.Errorf("failed to create ingredients table: %v", err)
	}

	// Migrate pizza_ingredients: varchar -> ingredient_id FK + units_needed
	if err := db.migratePizzaIngredientsToFK(ctx); err != nil {
		return fmt.Errorf("failed to migrate pizza_ingredients to FK: %v", err)
	}

	// Create orders table
	if err := db.createOrdersTable(ctx); err != nil {
		return fmt.Errorf("failed to create orders table: %v", err)
	}

	// Create order items table
	if err := db.createOrderItemsTable(ctx); err != nil {
		return fmt.Errorf("failed to create order items table: %v", err)
	}

	// Create indexes
	if err := db.createIndexes(ctx); err != nil {
		return fmt.Errorf("failed to create indexes: %v", err)
	}

	// TODO: Add composite indexes for performance
	// TODO: Add index for pizza filtering (is_veg + available)
	// TODO: Add index for order queries (user_id + status + created_at)

	log.Println("Database migrations completed successfully")
	return nil
}

func (db *DB) createUsersTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			address TEXT NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(50) DEFAULT 'user' CHECK (role IN ('user', 'admin')),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(ctx, query)
	return err
}

func (db *DB) createPizzasTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS pizzas (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			price DECIMAL(10, 2) NOT NULL,
			available BOOLEAN DEFAULT true,
			image_url VARCHAR(500),
			is_veg BOOLEAN NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(ctx, query)
	return err
}

func (db *DB) createPizzaIngredientsTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS pizza_ingredients (
			id SERIAL PRIMARY KEY,
			pizza_id INTEGER REFERENCES pizzas(id) ON DELETE CASCADE,
			ingredient VARCHAR(255) NOT NULL
		);
	`
	_, err := db.Exec(ctx, query)
	return err
}

func (db *DB) createOrdersTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS orders (
			id SERIAL PRIMARY KEY,
			user_id INTEGER REFERENCES users(id) ON DELETE CASCADE,
			status VARCHAR(50) DEFAULT 'pending' CHECK (
				status IN ('pending', 'confirmed', 'preparing', 'out_for_delivery', 'delivered', 'cancelled')
			),
			delivery_address TEXT NOT NULL,
			total_amount DECIMAL(10, 2) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	_, err := db.Exec(ctx, query)
	return err
}

func (db *DB) createOrderItemsTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS order_items (
			id SERIAL PRIMARY KEY,
			order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
			pizza_id INTEGER REFERENCES pizzas(id),
			pizza_name VARCHAR(255) NOT NULL,
			price DECIMAL(10, 2) NOT NULL,
			quantity INTEGER NOT NULL CHECK (quantity > 0)
		);
	`
	_, err := db.Exec(ctx, query)
	return err
}

func (db *DB) createIndexes(ctx context.Context) error {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);",
		"CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);",
		"CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);",
		"CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);",
	}

	for _, index := range indexes {
		if _, err := db.Exec(ctx, index); err != nil {
			return fmt.Errorf("failed to create index: %v", err)
		}
	}

	return nil
}

func (db *DB) createIngredientsTable(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS ingredients (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) UNIQUE NOT NULL,
			quantity INT NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_ingredients_name ON ingredients(name);`,
		`CREATE OR REPLACE FUNCTION touch_ingredients_updated_at()
		 RETURNS TRIGGER AS $$
		 BEGIN
		   NEW.updated_at = NOW();
		   RETURN NEW;
		 END; $$ LANGUAGE plpgsql;`,
		`DROP TRIGGER IF EXISTS trg_touch_ingredients_updated_at ON ingredients;`,
		`CREATE TRIGGER trg_touch_ingredients_updated_at
		 BEFORE UPDATE ON ingredients
		 FOR EACH ROW EXECUTE FUNCTION touch_ingredients_updated_at();`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return fmt.Errorf("createIngredientsTable: %w", err)
		}
	}
	return nil
}

func (db *DB) migratePizzaIngredientsToFK(ctx context.Context) error {
	stmts := []string{
		`ALTER TABLE pizza_ingredients ADD COLUMN IF NOT EXISTS ingredient_id INT;`,
		`ALTER TABLE pizza_ingredients ADD COLUMN IF NOT EXISTS units_needed INT NOT NULL DEFAULT 1;`,

		`INSERT INTO ingredients (name, quantity)
		 SELECT DISTINCT ingredient, 0 FROM pizza_ingredients
		 ON CONFLICT (name) DO NOTHING;`,

		`UPDATE pizza_ingredients pi
		 SET ingredient_id = ing.id
		 FROM ingredients ing
		 WHERE pi.ingredient_id IS NULL AND pi.ingredient = ing.name;`,

		`ALTER TABLE pizza_ingredients ALTER COLUMN ingredient_id SET NOT NULL;`,

		`ALTER TABLE pizza_ingredients DROP CONSTRAINT IF EXISTS fk_pizza_ingredients_ingredient;`,
		`ALTER TABLE pizza_ingredients
		 ADD CONSTRAINT fk_pizza_ingredients_ingredient
		 FOREIGN KEY (ingredient_id) REFERENCES ingredients(id);`,
	}

	for _, q := range stmts {
		if _, err := db.Exec(ctx, q); err != nil {
			return fmt.Errorf("migratePizzaIngredientsToFK step failed: %w in [%s]", err, q)
		}
	}
	return nil
}
