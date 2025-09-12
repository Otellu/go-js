package repository

import (
	"context"
	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"
	"time"
)

type IngredientRepository struct {
	db *database.DB
}

func NewIngredientRepository(db *database.DB) *IngredientRepository {
	return &IngredientRepository{db: db}
}

func (r *IngredientRepository) Create(ctx context.Context, ingredient *models.Ingredient) error {
	query := `
		INSERT INTO ingredients (pizza_id, name, quantity, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING id`
	return r.db.QueryRow(ctx, query, ingredient.PizzaID, ingredient.Name, ingredient.Quantity, ingredient.CreatedAt, ingredient.UpdatedAt).Scan(&ingredient.ID)
}

func (r *IngredientRepository) GetByIngredients(ctx context.Context, pizzaID int) ([]*models.Ingredient, error) {
	query := `
		SELECT id, pizza_id, name, quantity, created_at, updated_at 
		FROM ingredients 
		WHERE pizza_id = $1`
	rows, err := r.db.Query(ctx, query, pizzaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ingredients []*models.Ingredient
	for rows.Next() {
		var ingredient models.Ingredient
		if err := rows.Scan(&ingredient.ID, &ingredient.PizzaID, &ingredient.Name, &ingredient.Quantity, &ingredient.CreatedAt, &ingredient.UpdatedAt); err != nil {
			return nil, err
		}
		ingredients = append(ingredients, &ingredient)
	}
	return ingredients, rows.Err()
}

func (r *IngredientRepository) Update(ctx context.Context, ingredientID int, ingredient *models.UpdateIngredientRequest) error {
	query := `
		UPDATE ingredients 
		SET name = $1, quantity = $2, updated_at = $3 
		WHERE id = $4`
	_, err := r.db.Exec(ctx, query, ingredient.Name, ingredient.Quantity, time.Now(), ingredientID)
	return err
}
