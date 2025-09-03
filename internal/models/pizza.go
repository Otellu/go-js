package models

import (
	"time"
)

type Pizza struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name" validate:"required"`
	Price     float64   `json:"price" db:"price" validate:"required,gt=0"`
	Available bool      `json:"available" db:"available"`
	ImageURL  string    `json:"image_url" db:"image_url"`
	IsVeg     bool      `json:"is_veg" db:"is_veg" validate:"required"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type CreatePizzaRequest struct {
	Name        string   `json:"name" validate:"required"`
	Price       float64  `json:"price" validate:"required,gt=0"`
	Available   bool     `json:"available"`
	ImageURL    string   `json:"image_url"`
	IsVeg       bool     `json:"is_veg" validate:"required"`
	Ingredients []string `json:"ingredients"`
}
