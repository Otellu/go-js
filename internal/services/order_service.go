package services

import (
	"context"
	"fmt"
	"time"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
)

type OrderService struct {
	orderRepo      *repository.OrderRepository
	pizzaRepo      *repository.PizzaRepository
	ingredientRepo *repository.IngredientRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, pizzaRepo *repository.PizzaRepository, ingredientRepo *repository.IngredientRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		pizzaRepo: pizzaRepo,
		ingredientRepo: ingredientRepo,
	}
}

func (s *OrderService) Create(ctx context.Context, userID int, req models.CreateOrderRequest) (*models.Order, error) {
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("order must contain at least one item")
	}

	// Build items & total using existing pizzaRepo logic
	var orderItems []models.OrderItem
	var totalAmount float64
	for _, it := range req.Items {
		pizza, err := s.pizzaRepo.GetByID(ctx, it.PizzaID)
		if err != nil {
			return nil, fmt.Errorf("pizza not found: %v", err)
		}
		if !pizza.Available {
			return nil, fmt.Errorf("pizza %s is not available", pizza.Name)
		}
		totalAmount += pizza.Price * float64(it.Quantity)
		orderItems = append(orderItems, models.OrderItem{
			PizzaID:   pizza.ID,
			PizzaName: pizza.Name,
			Price:     pizza.Price,
			Quantity:  it.Quantity,
		})
	}
	if totalAmount != req.TotalAmount {
		return nil, fmt.Errorf("total amount mismatch: calculated %f, provided %f", totalAmount, req.TotalAmount)
	}

	// Aggregate required ingredients: ingredient_id -> total units needed
	ingTotals, err := s.pizzaRepo.AggregateIngredientsForOrder(ctx, req.Items)
	if err != nil {
		return nil, err
	}

	// Begin transaction
	tx, err := s.orderRepo.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Lock the ingredient rows we will touch
	ids := make([]int, 0, len(ingTotals))
	for id := range ingTotals {
		ids = append(ids, id)
	}
	current, err := s.ingredientRepo.LockForUpdate(ctx, tx, ids)
	if err != nil {
		return nil, err
	}

	// Validate stock
	for id, need := range ingTotals {
		have := current[id]
		if have < need {
			return nil, fmt.Errorf("insufficient stock: ingredient_id=%d need=%d have=%d", id, need, have)
		}
	}

	// Deduct
	if err := s.ingredientRepo.Deduct(ctx, tx, ingTotals); err != nil {
		return nil, err
	}

	// Create order + items (inside same tx)
	now := time.Now()
	order := &models.Order{
		UserID:          userID,
		Status:          "pending",
		DeliveryAddress: req.DeliveryAddress,
		TotalAmount:     totalAmount,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.orderRepo.CreateWithTx(ctx, tx, order, orderItems); err != nil {
		return nil, err
	}

	// Commit
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	order.Items = orderItems
	return order, nil
}

func (s *OrderService) GetByUserID(ctx context.Context, userID int) ([]models.Order, error) {
	return s.orderRepo.GetByUserID(ctx, userID)
}

func (s *OrderService) GetByID(ctx context.Context, orderID, userID int) (*models.Order, error) {
	return s.orderRepo.GetByID(ctx, orderID, userID)
}

func (s *OrderService) UpdateStatus(ctx context.Context, orderID int, status string) error {
	// TODO: Validate status transition using business rules
	// TODO: Check if order can be modified
	// TODO: Log status change for audit trail

	return s.orderRepo.UpdateStatus(ctx, orderID, status)
}
