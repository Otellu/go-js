package repository

import (
	"context"
	"fmt"

	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"
)

type PizzaRepository struct {
	db *database.DB
}

func NewPizzaRepository(db *database.DB) *PizzaRepository {
	return &PizzaRepository{db: db}
}

func (r *PizzaRepository) Create(ctx context.Context, pizza *models.Pizza, ingredients []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// Insert pizza
	query := `
		INSERT INTO pizzas (name, price, available, image_url, is_veg, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`

	err = tx.QueryRow(ctx, query,
		pizza.Name, pizza.Price, pizza.Available, pizza.ImageURL, pizza.IsVeg,
		pizza.CreatedAt, pizza.UpdatedAt).Scan(&pizza.ID)

	if err != nil {
		return fmt.Errorf("failed to create pizza: %v", err)
	}

	// Insert ingredients
	if len(ingredients) > 0 {
		ingredientQuery := `INSERT INTO pizza_ingredients (pizza_id, ingredient) VALUES ($1, $2)`
		for _, ingredient := range ingredients {
			_, err = tx.Exec(ctx, ingredientQuery, pizza.ID, ingredient)
			if err != nil {
				return fmt.Errorf("failed to insert ingredient: %v", err)
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *PizzaRepository) GetAll(ctx context.Context) ([]models.Pizza, error) {
	// TODO: Modify query to support filtering, sorting, and pagination
	// TODO: Add WHERE clause for veg/non-veg filtering
	// TODO: Add ORDER BY for price and created_at sorting
	// TODO: Add LIMIT and OFFSET for pagination
	// TODO: Add COUNT query for total results

	query := `
		SELECT id, name, price, available, image_url, is_veg, created_at, updated_at
		FROM pizzas ORDER BY name`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query pizzas: %v", err)
	}
	defer rows.Close()

	var pizzas []models.Pizza
	for rows.Next() {
		var pizza models.Pizza
		err := rows.Scan(
			&pizza.ID, &pizza.Name, &pizza.Price, &pizza.Available,
			&pizza.ImageURL, &pizza.IsVeg, &pizza.CreatedAt, &pizza.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pizza: %v", err)
		}
		pizzas = append(pizzas, pizza)
	}

	return pizzas, nil
}

func (r *PizzaRepository) GetByID(ctx context.Context, id int) (*models.Pizza, error) {
	query := `
		SELECT id, name, price, available, image_url, is_veg, created_at, updated_at
		FROM pizzas WHERE id = $1`

	var pizza models.Pizza
	err := r.db.QueryRow(ctx, query, id).Scan(
		&pizza.ID, &pizza.Name, &pizza.Price, &pizza.Available,
		&pizza.ImageURL, &pizza.IsVeg, &pizza.CreatedAt, &pizza.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get pizza by ID: %v", err)
	}

	return &pizza, nil
}

func (r *PizzaRepository) AggregateIngredientsForOrder(
	ctx context.Context,
	items []models.OrderItemRequest,
) (map[int]int, error) {
	result := make(map[int]int)
	if len(items) == 0 {
		return result, nil
	}

	// Build: unique pizzaIDs and quantity by pizzaID
	qtyByPizza := make(map[int]int)
	pizzaIDs := make([]int, 0, len(items))
	seen := make(map[int]struct{})

	for _, it := range items {
		qtyByPizza[it.PizzaID] += it.Quantity
		if _, ok := seen[it.PizzaID]; !ok {
			seen[it.PizzaID] = struct{}{}
			pizzaIDs = append(pizzaIDs, it.PizzaID)
		}
	}

	// Fetch recipe rows for all pizzas in one query.
	// Schema: pizza_ingredients(pizza_id, ingredient_id, units_needed, ...)
	const q = `
		SELECT pizza_id, ingredient_id, units_needed
		FROM pizza_ingredients
		WHERE pizza_id = ANY($1)
	`

	rows, err := r.db.Query(ctx, q, pizzaIDs)
	if err != nil {
		return nil, fmt.Errorf("aggregate ingredients: query pizza_ingredients: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pizzaID, ingredientID, unitsPerPizza int
		if err := rows.Scan(&pizzaID, &ingredientID, &unitsPerPizza); err != nil {
			return nil, fmt.Errorf("aggregate ingredients: scan: %w", err)
		}
		// Defensive: ingredient_id should be NOT NULL after migration.
		if ingredientID == 0 {
			return nil, fmt.Errorf("aggregate ingredients: missing ingredient_id for pizza_id=%d", pizzaID)
		}
		totalForThisPizza := unitsPerPizza * qtyByPizza[pizzaID]
		result[ingredientID] += totalForThisPizza
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("aggregate ingredients: rows: %w", err)
	}
	return result, nil
}
