package repository

import (
	"context"
	"fmt"

	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"

	"github.com/jackc/pgx/v5"
)

type IngredientRepository struct {
	db *database.DB
}

func NewIngredientRepository(db *database.DB) *IngredientRepository {
	return &IngredientRepository{db: db}
}

func (r *IngredientRepository) List(ctx context.Context) ([]models.Ingredient, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, quantity, updated_at FROM ingredients ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list ingredients: %w", err)
	}
	defer rows.Close()

	var out []models.Ingredient
	for rows.Next() {
		var i models.Ingredient
		if err := rows.Scan(&i.ID, &i.Name, &i.Quantity, &i.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan ingredient: %w", err)
		}
		out = append(out, i)
	}
	if out == nil {
		out = []models.Ingredient{}
	}
	return out, rows.Err()
}

func (r *IngredientRepository) Create(ctx context.Context, name string, qty int) (*models.Ingredient, error) {
	var i models.Ingredient
	err := r.db.QueryRow(ctx,
		`INSERT INTO ingredients(name, quantity) VALUES ($1,$2)
		 RETURNING id, name, quantity, updated_at`, name, qty).
		Scan(&i.ID, &i.Name, &i.Quantity, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create ingredient: %w", err)
	}
	return &i, nil
}

func (r *IngredientRepository) Update(ctx context.Context, id int, name string, qty int) (*models.Ingredient, error) {
	var i models.Ingredient
	err := r.db.QueryRow(ctx,
		`UPDATE ingredients SET name=$1, quantity=$2
		 WHERE id=$3 RETURNING id, name, quantity, updated_at`, name, qty, id).
		Scan(&i.ID, &i.Name, &i.Quantity, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update ingredient: %w", err)
	}
	return &i, nil
}

func (r *IngredientRepository) Delete(ctx context.Context, id int) error {
	if _, err := r.db.Exec(ctx, `DELETE FROM ingredients WHERE id=$1`, id); err != nil {
		return fmt.Errorf("delete ingredient: %w", err)
	}
	return nil
}

// Atomic adjust; prevents negative stock.
func (r *IngredientRepository) Adjust(ctx context.Context, id, delta int) (*models.Ingredient, error) {
	var i models.Ingredient
	err := r.db.QueryRow(ctx, `
		UPDATE ingredients
		SET quantity = quantity + $2
		WHERE id = $1 AND quantity + $2 >= 0
		RETURNING id, name, quantity, updated_at
	`, id, delta).Scan(&i.ID, &i.Name, &i.Quantity, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("adjust ingredient: %w", err)
	}
	return &i, nil
}

func (r *IngredientRepository) LockForUpdate(ctx context.Context, tx pgx.Tx, ingredientIDs []int) (map[int]int, error) {
	if len(ingredientIDs) == 0 {
		return map[int]int{}, nil
	}
	rows, err := tx.Query(ctx, `
		SELECT id, quantity
		FROM ingredients
		WHERE id = ANY($1)
		FOR UPDATE
	`, ingredientIDs)
	if err != nil {
		return nil, fmt.Errorf("lock ingredients: %w", err)
	}
	defer rows.Close()

	out := make(map[int]int)
	for rows.Next() {
		var id, qty int
		if err := rows.Scan(&id, &qty); err != nil {
			return nil, fmt.Errorf("scan locked ingredient: %w", err)
		}
		out[id] = qty
	}
	return out, rows.Err()
}

func (r *IngredientRepository) Deduct(ctx context.Context, tx pgx.Tx, totals map[int]int) error {
	// totals: ingredient_id -> units_to_deduct (already validated)
	for id, need := range totals {
		ct, err := tx.Exec(ctx, `
			UPDATE ingredients
			SET quantity = quantity - $1, updated_at = NOW()
			WHERE id = $2
		`, need, id)
		if err != nil {
			return fmt.Errorf("deduct ingredient %d: %w", id, err)
		}
		if ct.RowsAffected() != 1 {
			return fmt.Errorf("deduct ingredient %d: no rows affected", id)
		}
	}
	return nil
}