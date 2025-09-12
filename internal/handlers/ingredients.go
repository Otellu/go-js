package handlers

import (
	"net/http"
	"pizza-api-go/internal/middleware"
	"pizza-api-go/internal/models"
	"pizza-api-go/internal/services"
	"strconv"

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

func (h *IngredientHandler) CreateIngredient(c *gin.Context) {
	userContext, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	user, ok := userContext.(middleware.UserContext)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid user context"})
		return
	}

	var req models.CreateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	ingredient, err := h.ingredientService.Create(c.Request.Context(), user.ID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create ingredient", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ingredient)
}

func (h *IngredientHandler) GetIngredientsByPizza(c *gin.Context) {
	pizzaID, err := strconv.Atoi(c.Param("pizza_id"))
	if err != nil || pizzaID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid pizza ID"})
		return
	}

	ingredients, err := h.ingredientService.GetByPizza(c.Request.Context(), pizzaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch ingredients", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ingredients)
}

func (h *IngredientHandler) UpdateIngredient(c *gin.Context) {
	ingredientID, err := strconv.Atoi(c.Param("ingredient_id"))
	if err != nil || ingredientID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid ingredient ID"})
		return
	}

	var req models.UpdateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	if err := h.ingredientService.Update(c.Request.Context(), ingredientID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update ingredient", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ingredient updated successfully"})
}