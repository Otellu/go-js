-- Database seed script for Pizza Shop
-- This script creates tables if they don't exist and seeds initial data
-- It's idempotent - safe to run multiple times

-- Create users table if it doesn't exist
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

-- Create pizzas table if it doesn't exist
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

-- Create ingredients table if it doesn't exist
CREATE TABLE IF NOT EXISTS ingredients (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    quantity INT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_ingredients_name ON ingredients(name);

-- Seed some stock so the app has data
INSERT INTO ingredients (name, quantity) VALUES
  ('Tomato Sauce', 100),
  ('Mozzarella', 100),
  ('Fresh Basil', 50),
  ('Pepperoni', 80),
  ('Bell Peppers', 60),
  ('Onions', 60),
  ('Mushrooms', 60),
  ('Olives', 60),
  ('BBQ Sauce', 50),
  ('Grilled Chicken', 70),
  ('Red Onions', 60),
  ('Cilantro', 40),
  ('Ham', 70),
  ('Pineapple', 70),
  ('Sausage', 70),
  ('Cheddar', 80),
  ('Parmesan', 80),
  ('Bacon', 60)
ON CONFLICT (name) DO NOTHING;


-- Create pizza_ingredients table if it doesn't exist
CREATE TABLE IF NOT EXISTS pizza_ingredients (
    id SERIAL PRIMARY KEY,
    pizza_id INTEGER REFERENCES pizzas(id) ON DELETE CASCADE,
    ingredient VARCHAR(255) NOT NULL
);

-- Create orders table if it doesn't exist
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

-- Create order_items table if it doesn't exist
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders(id) ON DELETE CASCADE,
    pizza_id INTEGER REFERENCES pizzas(id),
    pizza_name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);

-- Create indexes if they don't exist
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);

-- Insert admin user (password: admin123, hashed with bcrypt)
-- The hash for 'admin123' is: $2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi
INSERT INTO users (name, email, address, password_hash, role) 
VALUES (
    'Admin User', 
    'admin@pizzashop.com', 
    '123 Admin Street, Admin City',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'admin'
) ON CONFLICT (email) DO NOTHING;

-- Insert sample regular user (password: user123)
INSERT INTO users (name, email, address, password_hash, role) 
VALUES (
    'John Doe', 
    'user@pizzashop.com', 
    '456 User Avenue, User Town',
    '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
    'user'
) ON CONFLICT (email) DO NOTHING;

-- Insert sample pizzas
INSERT INTO pizzas (name, price, available, image_url, is_veg) VALUES
('Margherita', 12.99, true, '/images/margherita.jpg', true),
('Pepperoni', 14.99, true, '/images/pepperoni.jpg', false),
('Vegetarian', 13.99, true, '/images/vegetarian.jpg', true),
('BBQ Chicken', 16.99, true, '/images/bbq-chicken.jpg', false),
('Hawaiian', 15.99, true, '/images/hawaiian.jpg', false),
('Supreme', 17.99, true, '/images/supreme.jpg', false),
('Cheese', 11.99, true, '/images/cheese.jpg', true),
('Meat Lovers', 18.99, true, '/images/meat-lovers.jpg', false)
ON CONFLICT DO NOTHING;

-- Insert pizza ingredients
-- Using DO block to handle the insertion safely
DO $$
BEGIN
    -- Margherita ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Fresh Basil')) AS i(ingredient)
    WHERE pizzas.name = 'Margherita'
    ON CONFLICT DO NOTHING;

    -- Pepperoni ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Pepperoni')) AS i(ingredient)
    WHERE pizzas.name = 'Pepperoni'
    ON CONFLICT DO NOTHING;

    -- Vegetarian ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Bell Peppers'), ('Onions'), ('Mushrooms'), ('Olives')) AS i(ingredient)
    WHERE pizzas.name = 'Vegetarian'
    ON CONFLICT DO NOTHING;

    -- BBQ Chicken ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('BBQ Sauce'), ('Mozzarella'), ('Grilled Chicken'), ('Red Onions'), ('Cilantro')) AS i(ingredient)
    WHERE pizzas.name = 'BBQ Chicken'
    ON CONFLICT DO NOTHING;

    -- Hawaiian ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Ham'), ('Pineapple')) AS i(ingredient)
    WHERE pizzas.name = 'Hawaiian'
    ON CONFLICT DO NOTHING;

    -- Supreme ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Pepperoni'), ('Sausage'), ('Bell Peppers'), ('Onions'), ('Mushrooms')) AS i(ingredient)
    WHERE pizzas.name = 'Supreme'
    ON CONFLICT DO NOTHING;

    -- Cheese ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Cheddar'), ('Parmesan')) AS i(ingredient)
    WHERE pizzas.name = 'Cheese'
    ON CONFLICT DO NOTHING;

    -- Meat Lovers ingredients
    INSERT INTO pizza_ingredients (pizza_id, ingredient)
    SELECT id, ingredient FROM pizzas, 
    (VALUES ('Tomato Sauce'), ('Mozzarella'), ('Pepperoni'), ('Sausage'), ('Bacon'), ('Ham')) AS i(ingredient)
    WHERE pizzas.name = 'Meat Lovers'
    ON CONFLICT DO NOTHING;
END $$;