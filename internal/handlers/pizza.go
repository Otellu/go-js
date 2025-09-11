package handlers

import (
	"net/http"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/services"
	"pizza-api-go/pkg/utils"

	"github.com/gin-gonic/gin"
)

type PizzaHandler struct {
	pizzaService *services.PizzaService
}

func NewPizzaHandler(pizzaService *services.PizzaService) *PizzaHandler {
	return &PizzaHandler{
		pizzaService: pizzaService,
	}
}

func (h *PizzaHandler) GetPizzas(c *gin.Context) {
	// TODO: Extract query parameters (veg, sort_by, sort_order, page, limit)
	// TODO: Pass parameters to pizza service for filtering/sorting/pagination
	// TODO: Return paginated response with metadata

	pizzas, err := h.pizzaService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch pizzas", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pizzas)
}

func (h *PizzaHandler) CreatePizza(c *gin.Context) {
	var req models.CreatePizzaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Validation failed", "error": err.Error()})
		return
	}

	pizza, err := h.pizzaService.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create pizza", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, pizza)
}
