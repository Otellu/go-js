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

	if err := db.createIngredientsTable(ctx); err != nil {
		return fmt.Errorf("failed to create ingredients table: %v", err)
	}

	// Create pizza ingredients table
	if err := db.createPizzaIngredientsTable(ctx); err != nil {
		return fmt.Errorf("failed to create pizza ingredients table: %v", err)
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

func (db *DB) createIngredientsTable(ctx context.Context) error {
	query := `
        CREATE TABLE IF NOT EXISTS ingredients (
            id SERIAL PRIMARY KEY,
            name VARCHAR(50) NOT NULL UNIQUE,
            quantity INT NOT NULL DEFAULT 0,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            CHECK (quantity >= 0)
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
			ingredient_id INTEGER REFERENCES ingredients (id) ON DELETE CASCADE,
    		amount INTEGER NOT NULL CHECK (amount > 0)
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
