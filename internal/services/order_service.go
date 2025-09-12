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
	var orderChan = make(chan models.OrderItemRequest, len(req.Items))
	var orderItemChan = make(chan models.OrderItem, len(req.Items))

	go func() {
		for itemReq := range orderChan {
			// Get pizza details
			pizza, _ := s.pizzaRepo.GetByID(ctx, itemReq.PizzaID)

			if pizza != nil && pizza.Available {
				orderItem := models.OrderItem{
					PizzaID:   pizza.ID,
					PizzaName: pizza.Name,
					Price:     pizza.Price,
					Quantity:  itemReq.Quantity,
				}
				orderItemChan <- orderItem
			}
		}
	}()

	for _, itemReq := range req.Items {
		orderChan <- itemReq
	}

	close(orderChan)

	for i := 0; i < len(req.Items); i++ {
		orderItem := <-orderItemChan
		orderItems = append(orderItems, orderItem)
		totalAmount += orderItem.Price * float64(orderItem.Quantity)
	}

	/*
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

			// TODO: task 4 -- add ingredients check
			orderItem := models.OrderItem{
				PizzaID:   pizza.ID,
				PizzaName: pizza.Name,
				Price:     pizza.Price,
				Quantity:  itemReq.Quantity,
			}
			orderItems = append(orderItems, orderItem)
		}
	*/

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

	if status == "confirmed" {
		// Simulate inventory check and reservation
		items, err := s.orderRepo.GetOrderItems(ctx, orderID)
		if err != nil {
			return fmt.Errorf("failed to get order items: %v", err)
		}

		updateChan := make(chan models.OrderItem, len(items))

		go func() {
			for item := range updateChan {
				ingredients, _ := s.ingredientRepo.GetByIngredients(ctx, item.PizzaID)
				// Simulate inventory check
				for _, ingredient := range ingredients {
					if ingredient.Quantity < item.Quantity {
						break
					}
				}
				// Simulate reservation (in real scenario, update inventory in DB)
				for _, ingredient := range ingredients {
					ingredient.Quantity -= item.Quantity
					s.ingredientRepo.Update(ctx, ingredient.ID, &models.UpdateIngredientRequest{
						Name:     ingredient.Name,
						Quantity: ingredient.Quantity,
					})
				}
			}
		}()

		for _, item := range items {
			updateChan <- item
		}
	}

	return s.orderRepo.UpdateStatus(ctx, orderID, status)
}
