package models

import "time"

type Ingredient struct {
	ID        int       `json:"id" db:"id"`
	PizzaID   int       `json:"pizza_id" db:"pizza_id"`
	Name      string    `json:"name" db:"name"`
	Quantity  int       `json:"quantity" db:"quantity"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	User      *User     `json:"user,omitempty"`
}

type CreateIngredientRequest struct {
	PizzaID  int    `json:"pizza_id" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
}

type UpdateIngredientRequest struct {
	Name         string `json:"name" binding:"required"`
	Quantity     int    `json:"quantity" binding:"required,min=1"`
}
