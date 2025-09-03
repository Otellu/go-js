package services

import (
	"context"
	"fmt"
	"time"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
)

type PizzaService struct {
	pizzaRepo *repository.PizzaRepository
}

func NewPizzaService(pizzaRepo *repository.PizzaRepository) *PizzaService {
	return &PizzaService{
		pizzaRepo: pizzaRepo,
	}
}

func (s *PizzaService) GetAll(ctx context.Context) ([]models.Pizza, error) {
	return s.pizzaRepo.GetAll(ctx)
}

// TODO: Implement GetPizzasWithFilters method
// TODO: Handle veg/non-veg filtering logic
// TODO: Handle sorting by price and created_at
// TODO: Calculate pagination metadata (total pages, has next, etc.)

func (s *PizzaService) Create(ctx context.Context, req models.CreatePizzaRequest) (*models.Pizza, error) {
	now := time.Now()
	pizza := &models.Pizza{
		Name:      req.Name,
		Price:     req.Price,
		Available: req.Available,
		ImageURL:  req.ImageURL,
		IsVeg:     req.IsVeg,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.pizzaRepo.Create(ctx, pizza, req.Ingredients); err != nil {
		return nil, fmt.Errorf("failed to create pizza: %v", err)
	}

	return pizza, nil
}

func (s *PizzaService) GetByID(ctx context.Context, id int) (*models.Pizza, error) {
	return s.pizzaRepo.GetByID(ctx, id)
}
