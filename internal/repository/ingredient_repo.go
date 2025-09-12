package repository

import (
	"context"
	"fmt"

	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"
)

type IngredientRepository struct {
	db *database.DB
}

func NewIngredientRepository(db *database.DB) *IngredientRepository {
	return &IngredientRepository{db: db}
}

// Create a new ingredient
func (r *IngredientRepository) Create(ctx context.Context, ingredient *models.Ingredient) error {
	query := `
		INSERT INTO ingredients (name, quantity, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	err := r.db.QueryRow(ctx, query,
		ingredient.Name,
		ingredient.Quantity,
		ingredient.CreatedAt,
		ingredient.UpdatedAt,
	).Scan(&ingredient.ID)

	if err != nil {
		return fmt.Errorf("failed to create ingredient: %v", err)
	}

	return nil
}

// GetAll retrieves all ingredients
func (r *IngredientRepository) GetAll(ctx context.Context) ([]models.Ingredient, error) {
	query := `
		SELECT id, name, quantity, created_at, updated_at
		FROM ingredients ORDER BY name`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query ingredients: %v", err)
	}
	defer rows.Close()

	var ingredients []models.Ingredient
	for rows.Next() {
		var ing models.Ingredient
		err := rows.Scan(
			&ing.ID, &ing.Name, &ing.Quantity,
			&ing.CreatedAt, &ing.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ingredient: %v", err)
		}
		ingredients = append(ingredients, ing)
	}

	return ingredients, nil
}

// GetByID retrieves one ingredient by ID
func (r *IngredientRepository) GetByID(ctx context.Context, id int) (*models.Ingredient, error) {
	query := `
		SELECT id, name, quantity, created_at, updated_at
		FROM ingredients WHERE id = $1`

	var ing models.Ingredient
	err := r.db.QueryRow(ctx, query, id).Scan(
		&ing.ID, &ing.Name, &ing.Quantity,
		&ing.CreatedAt, &ing.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get ingredient by ID: %v", err)
	}

	return &ing, nil
}

// Adjust updates stock by a delta (can be positive or negative).
// Returns error if resulting quantity would be negative.
func (r *IngredientRepository) Adjust(ctx context.Context, id int, delta int) error {
	query := `
		UPDATE ingredients
		SET quantity = quantity + $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2 AND quantity + $1 >= 0`

	res, err := r.db.Exec(ctx, query, delta, id)
	if err != nil {
		return fmt.Errorf("failed to adjust ingredient: %v", err)
	}

	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("insufficient stock or invalid ingredient id=%d", id)
	}

	return nil
}
