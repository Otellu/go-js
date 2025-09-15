package services

import (
	"context"
	"fmt"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
)

type IngredientService struct {
	ingredientRepo *repository.IngredientRepository
	// pizzaRepo *repository.PizzaRepository // keep this if later we need recipe validations
}

func NewIngredientService(ingredientRepo *repository.IngredientRepository) *IngredientService {
	return &IngredientService{
		ingredientRepo: ingredientRepo,
	}
}

func (s *IngredientService) List(ctx context.Context) ([]models.Ingredient, error) {
	return s.ingredientRepo.List(ctx)
}

func (s *IngredientService) Create(ctx context.Context, req models.CreateIngredientRequest) (*models.Ingredient, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("ingredient name required")
	}
	if req.Quantity < 0 {
		return nil, fmt.Errorf("quantity must be >= 0")
	}
	return s.ingredientRepo.Create(ctx, req.Name, req.Quantity)
}

func (s *IngredientService) Update(ctx context.Context, id int, req models.UpdateIngredientRequest) (*models.Ingredient, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("ingredient name required")
	}
	if req.Quantity < 0 {
		return nil, fmt.Errorf("quantity must be >= 0")
	}
	return s.ingredientRepo.Update(ctx, id, req.Name, req.Quantity)
}

func (s *IngredientService) Delete(ctx context.Context, id int) error {
	return s.ingredientRepo.Delete(ctx, id)
}

func (s *IngredientService) Adjust(ctx context.Context, id, delta int) (*models.Ingredient, error) {
	return s.ingredientRepo.Adjust(ctx, id, delta)
}
