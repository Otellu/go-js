package services

import (
	"context"
	"fmt"
	"time"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
)

type OrderService struct {
	orderRepo *repository.OrderRepository
	pizzaRepo *repository.PizzaRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, pizzaRepo *repository.PizzaRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		pizzaRepo: pizzaRepo,
	}
}

func (s *OrderService) Create(ctx context.Context, userID int, req models.CreateOrderRequest) (*models.Order, error) {
	// Validate items
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("order must contain at least one item")
	}

	// Build order items with pizza details
	var orderItems []models.OrderItem
	var totalAmount float64

	for _, itemReq := range req.Items {
		// Get pizza details
		pizza, err := s.pizzaRepo.GetByID(ctx, itemReq.PizzaID)
		if err != nil {
			return nil, fmt.Errorf("pizza not found: %v", err)
		}

		if !pizza.Available {
			return nil, fmt.Errorf("pizza %s is not available", pizza.Name)
		}

		itemTotal := pizza.Price * float64(itemReq.Quantity)
		totalAmount += itemTotal

		orderItem := models.OrderItem{
			PizzaID:   pizza.ID,
			PizzaName: pizza.Name,
			Price:     pizza.Price,
			Quantity:  itemReq.Quantity,
		}
		orderItems = append(orderItems, orderItem)
	}

	// Validate total amount
	if totalAmount != req.TotalAmount {
		return nil, fmt.Errorf("total amount mismatch: calculated %f, provided %f", totalAmount, req.TotalAmount)
	}

	// Create order
	now := time.Now()
	order := &models.Order{
		UserID:          userID,
		Status:          "pending",
		DeliveryAddress: req.DeliveryAddress,
		TotalAmount:     totalAmount,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.orderRepo.Create(ctx, order, orderItems); err != nil {
		return nil, fmt.Errorf("failed to create order: %v", err)
	}

	// Add items to response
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
