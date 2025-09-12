package services

import (
	"context"
	"fmt"
	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
	"time"
)

type IngredientService struct {
	ingredientRepo *repository.IngredientRepository
}

func NewIngredientService(ingredientRepo *repository.IngredientRepository) *IngredientService {
	return &IngredientService{
		ingredientRepo: ingredientRepo,
	}
}

func (s *IngredientService) Create(ctx context.Context, userID int, req models.CreateIngredientRequest) (*models.Ingredient, error) {
	now := time.Now()
	ingredient := &models.Ingredient{
		PizzaID:   req.PizzaID,
		Name:      req.Name,
		Quantity:  req.Quantity,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.ingredientRepo.Create(ctx, ingredient); err != nil {
		return nil, fmt.Errorf("failed to create ingredient: %v", err)
	}

	return ingredient, nil
}

func (s *IngredientService) GetByPizza(ctx context.Context, pizzaID int) ([]*models.Ingredient, error) {
	ingredients, err := s.ingredientRepo.GetByIngredients(ctx, pizzaID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ingredients: %v", err)
	}
	return ingredients, nil
}

func (s *IngredientService) Update(ctx context.Context, ingredientID int, req *models.UpdateIngredientRequest) error {
	return s.ingredientRepo.Update(ctx, ingredientID, req)
}
