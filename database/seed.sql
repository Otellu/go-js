-- Database seed script for Pizza Shop
-- This script will be automatically executed when PostgreSQL starts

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
-- Note: We need to get the pizza IDs after insertion
-- Using a more robust approach with subqueries

-- Margherita ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Margherita'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Margherita'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Basil' FROM pizzas WHERE name = 'Margherita'
ON CONFLICT DO NOTHING;

-- Pepperoni ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Pepperoni'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Pepperoni'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Pepperoni' FROM pizzas WHERE name = 'Pepperoni'
ON CONFLICT DO NOTHING;

-- Vegetarian ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Bell peppers' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mushrooms' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Onions' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Olives' FROM pizzas WHERE name = 'Vegetarian'
ON CONFLICT DO NOTHING;

-- BBQ Chicken ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'BBQ sauce' FROM pizzas WHERE name = 'BBQ Chicken'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'BBQ Chicken'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Chicken' FROM pizzas WHERE name = 'BBQ Chicken'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Red onions' FROM pizzas WHERE name = 'BBQ Chicken'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Cilantro' FROM pizzas WHERE name = 'BBQ Chicken'
ON CONFLICT DO NOTHING;

-- Hawaiian ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Hawaiian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Hawaiian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Ham' FROM pizzas WHERE name = 'Hawaiian'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Pineapple' FROM pizzas WHERE name = 'Hawaiian'
ON CONFLICT DO NOTHING;

-- Supreme ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Pepperoni' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Sausage' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Bell peppers' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mushrooms' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Onions' FROM pizzas WHERE name = 'Supreme'
ON CONFLICT DO NOTHING;

-- Cheese ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Cheese'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Cheese'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Cheddar' FROM pizzas WHERE name = 'Cheese'
ON CONFLICT DO NOTHING;

-- Meat Lovers ingredients
INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Tomato sauce' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Mozzarella' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Pepperoni' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Sausage' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Bacon' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

INSERT INTO pizza_ingredients (pizza_id, ingredient) 
SELECT id, 'Ham' FROM pizzas WHERE name = 'Meat Lovers'
ON CONFLICT DO NOTHING;

-- Log completion
DO $$
BEGIN
    RAISE NOTICE 'Database seeding completed successfully!';
    RAISE NOTICE 'Admin user created: admin@pizzashop.com (password: admin123)';
    RAISE NOTICE 'Sample pizzas and ingredients inserted.';
END $$;
