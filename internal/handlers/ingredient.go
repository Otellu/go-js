package handlers

import (
	"net/http"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/services"
	"pizza-api-go/pkg/utils"

	"github.com/gin-gonic/gin"
)

type IngredientHandler struct {
	ingredientService *services.IngredientService
}

func NewIngredientHandler(ingredientService *services.IngredientService) *IngredientHandler {
	return &IngredientHandler{
		ingredientService: ingredientService,
	}
}

func (h *IngredientHandler) GetIngredient(c *gin.Context) {
	// TODO: Extract query parameters (veg, sort_by, sort_order, page, limit)
	// TODO: Pass parameters to pizza service for filtering/sorting/pagination
	// TODO: Return paginated response with metadata

	ingredients, err := h.ingredientService.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch pizzas", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ingredients)
}

func (h *IngredientHandler) CreateIngredients(c *gin.Context) {
	var req models.CreateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Validation failed", "error": err.Error()})
		return
	}

	ingredients, err := h.ingredientService.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create ingredients", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ingredients)
}

func (h *IngredientHandler) UpdateIngredients(c *gin.Context) {
	var req models.UpdateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Validation failed", "error": err.Error()})
		return
	}

	ingredients, err := h.ingredientService.Update(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create ingredients", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ingredients)
}

func (h *IngredientHandler) RemoveIngredient(c *gin.Context,) {
	// TODO: Extract query parameters (veg, sort_by, sort_order, page, limit)
	// TODO: Pass parameters to pizza service for filtering/sorting/pagination
	// TODO: Return paginated response with metadata

	var req models.RemoveIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	ingredients, err := h.ingredientService.Remove(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to remove ingredients", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ingredients)
}
