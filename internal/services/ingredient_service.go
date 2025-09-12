package services

import (
	"context"
	"fmt"
	"time"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
)

type IngredientService struct {
	ingredientRepo *repository.IngredientRepository
}

func NewIngredientService(ingredientRepo *repository.IngredientRepository) *IngredientService {
	return &IngredientService{
		ingredientRepo: ingredientRepo,
	}
}

func (s *IngredientService) GetAll(ctx context.Context) ([]models.Ingredient, error) {
	return s.ingredientRepo.GetAll(ctx)
}

// TODO: Implement GetPizzasWithFilters method
// TODO: Handle veg/non-veg filtering logic
// TODO: Handle sorting by price and created_at
// TODO: Calculate pagination metadata (total pages, has next, etc.)

func (s *IngredientService) Create(ctx context.Context, req models.CreateIngredientRequest) (*models.Ingredient, error) {
	now := time.Now()
	pizza := &models.Ingredient{
		Name:      req.Name,
		Quantity:  req.Quantity,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.ingredientRepo.Create(ctx, pizza, req.Ingredients); err != nil {
		return nil, fmt.Errorf("failed to create ingredient: %v", err)
	}

	return pizza, nil
}

func (s *IngredientService) GetByID(ctx context.Context, id int) (*models.Ingredient, error) {
	return s.ingredientRepo.GetByID(ctx, id)
}

// Update & Remove
func (s *IngredientService) Update(ctx context.Context, req models.UpdateIngredientRequest) (*models.Ingredient, error) {
	ingredient, err := s.ingredientRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("ingredient not found: %v", err)
	}
	ingredient.Name = req.Name
	ingredient.Quantity = req.Quantity
	ingredient.UpdatedAt = time.Now()

	if err := s.ingredientRepo.Update(ctx, ingredient); err != nil {
		return nil, fmt.Errorf("failed to update ingredient: %v", err)
	}

	return ingredient, nil
}

func (s *IngredientService) Remove(ctx context.Context, req models.RemoveIngredientRequest) (*models.Ingredient, error) {

	ingredient, err := s.ingredientRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("ingredient not found: %v", err)
	}

	if err := s.ingredientRepo.Remove(ctx, ingredient.ID); err != nil {
		return nil, fmt.Errorf("failed to remove ingredient: %v", err)
	}

	return ingredient, nil
}
