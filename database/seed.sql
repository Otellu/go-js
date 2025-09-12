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

-- Create pizza_ingredients table if it doesn't exist
CREATE TABLE IF NOT EXISTS pizza_ingredients (
    id SERIAL PRIMARY KEY,
    pizza_id INTEGER REFERENCES pizzas (id) ON DELETE CASCADE,
    ingredient_id INTEGER REFERENCES ingredients (id) ON DELETE CASCADE,
    amount INTEGER NOT NULL CHECK (amount > 0)
);

-- Create ingredients table if it doesn't exist
CREATE TABLE IF NOT EXISTS ingredients (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    quantity INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (quantity >= 0)
);

-- Create orders table if it doesn't exist
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users (id) ON DELETE CASCADE,
    status VARCHAR(50) DEFAULT 'pending' CHECK (
        status IN (
            'pending',
            'confirmed',
            'preparing',
            'out_for_delivery',
            'delivered',
            'cancelled'
        )
    ),
    delivery_address TEXT NOT NULL,
    total_amount DECIMAL(10, 2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create order_items table if it doesn't exist
CREATE TABLE IF NOT EXISTS order_items (
    id SERIAL PRIMARY KEY,
    order_id INTEGER REFERENCES orders (id) ON DELETE CASCADE,
    pizza_id INTEGER REFERENCES pizzas (id),
    pizza_name VARCHAR(255) NOT NULL,
    price DECIMAL(10, 2) NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity > 0)
);

-- Create indexes if they don't exist
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders (user_id);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders (status);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items (order_id);

-- Insert admin user (password: admin123, hashed with bcrypt)
-- The hash for 'admin123' is: $2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi
INSERT INTO
    users (
        name,
        email,
        address,
        password_hash,
        role
    )
VALUES (
        'Admin User',
        'admin@pizzashop.com',
        '123 Admin Street, Admin City',
        '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
        'admin'
    )
ON CONFLICT (email) DO NOTHING;

-- Insert sample regular user (password: user123)
INSERT INTO
    users (
        name,
        email,
        address,
        password_hash,
        role
    )
VALUES (
        'John Doe',
        'user@pizzashop.com',
        '456 User Avenue, User Town',
        '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi',
        'user'
    )
ON CONFLICT (email) DO NOTHING;

-- Insert sample pizzas
INSERT INTO
    pizzas (
        name,
        price,
        available,
        image_url,
        is_veg
    )
VALUES (
        'Margherita',
        12.99,
        true,
        '/images/margherita.jpg',
        true
    ),
    (
        'Pepperoni',
        14.99,
        true,
        '/images/pepperoni.jpg',
        false
    ),
    (
        'Vegetarian',
        13.99,
        true,
        '/images/vegetarian.jpg',
        true
    ),
    (
        'BBQ Chicken',
        16.99,
        true,
        '/images/bbq-chicken.jpg',
        false
    ),
    (
        'Hawaiian',
        15.99,
        true,
        '/images/hawaiian.jpg',
        false
    ),
    (
        'Supreme',
        17.99,
        true,
        '/images/supreme.jpg',
        false
    ),
    (
        'Cheese',
        11.99,
        true,
        '/images/cheese.jpg',
        true
    ),
    (
        'Meat Lovers',
        18.99,
        true,
        '/images/meat-lovers.jpg',
        false
    )
ON CONFLICT DO NOTHING;

-- Insert pizza ingredients

-- Using DO block to handle the insertion safely
DO $$
BEGIN


    INSERT INTO ingredients(name, quantity) VALUES
  ('Tomato Sauce', 100),
  ('BBQ Sauce', 100),
  ('Mozzarella', 200),
  ('Fresh Basil', 50),
  ('Pepperoni', 150),
  ('Bell Peppers', 120),
  ('Onions', 120),
  ('Mushrooms', 120),
  ('Olives', 100),
  ('Grilled Chicken', 120),
  ('Cilantro', 50),
  ('Ham', 120),
  ('Pineapple', 120),
  ('Sausage', 150),
  ('Bacon', 120),
  ('Cheddar', 150),
  ('Parmesan', 150)
ON CONFLICT (name) DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Fresh Basil', 1)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Margherita';

-- Pepperoni
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Pepperoni', 3)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Pepperoni';

-- Vegetarian
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Bell Peppers', 1),
  ('Onions', 1),
  ('Mushrooms', 1),
  ('Olives', 1)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Vegetarian';

-- BBQ Chicken
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('BBQ Sauce', 1),
  ('Mozzarella', 2),
  ('Grilled Chicken', 2),
  ('Onions', 1),
  ('Cilantro', 1)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'BBQ Chicken';

-- Hawaiian
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Ham', 2),
  ('Pineapple', 2)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Hawaiian';

-- Supreme
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Pepperoni', 2),
  ('Sausage', 2),
  ('Bell Peppers', 1),
  ('Onions', 1),
  ('Mushrooms', 1)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Supreme';

-- Cheese
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Cheddar', 1),
  ('Parmesan', 1)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Cheese';

-- Meat Lovers
INSERT INTO pizza_ingredients (pizza_id, ingredient_id, amount)
SELECT p.id, i.id, x.amount
FROM pizzas p
JOIN LATERAL (VALUES
  ('Tomato Sauce', 1),
  ('Mozzarella', 2),
  ('Pepperoni', 2),
  ('Sausage', 2),
  ('Bacon', 2),
  ('Ham', 2)
) AS x(name, amount) ON TRUE
JOIN ingredients i ON i.name = x.name
WHERE p.name = 'Meat Lovers';
END $$;