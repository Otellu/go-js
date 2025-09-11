package models

import (
	"time"
)

type Order struct {
	ID              int         `json:"id" db:"id"`
	UserID          int         `json:"user_id" db:"user_id"`
	Status          string      `json:"status" db:"status"`
	DeliveryAddress string      `json:"delivery_address" db:"delivery_address"`
	TotalAmount     float64     `json:"total_amount" db:"total_amount"`
	CreatedAt       time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at" db:"updated_at"`
	Items           []OrderItem `json:"items,omitempty"`
	User            *User       `json:"user,omitempty"`
}

// TODO: Add business logic methods
// TODO: Add status transition validation
// TODO: Add order modification restrictions

type OrderItem struct {
	ID        int     `json:"id" db:"id"`
	OrderID   int     `json:"order_id" db:"order_id"`
	PizzaID   int     `json:"pizza_id" db:"pizza_id"`
	PizzaName string  `json:"pizza_name" db:"pizza_name"`
	Price     float64 `json:"price" db:"price"`
	Quantity  int     `json:"quantity" db:"quantity"`
}

type CreateOrderRequest struct {
	Items           []OrderItemRequest `json:"items" validate:"required,min=1"`
	DeliveryAddress string             `json:"delivery_address" validate:"required"`
	TotalAmount     float64            `json:"total_amount" validate:"required,gt=0"`
}

type OrderItemRequest struct {
	PizzaID  int `json:"pizza_id" validate:"required"`
	Quantity int `json:"quantity" validate:"required,gt=0"`
}

type DeliveryUpdateRequest struct {
	OrderID               string    `json:"orderId" validate:"required"`
	Status                string    `json:"status" validate:"required,oneof=pending confirmed preparing out_for_delivery delivered cancelled"`
	EstimatedDeliveryTime time.Time `json:"estimatedDeliveryTime"`
	DeliveryNotes         string    `json:"deliveryNotes"`
	Timestamp             time.Time `json:"timestamp"`
}
