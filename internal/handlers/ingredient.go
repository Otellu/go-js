package handlers

import (
	"net/http"
	"strconv"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/services"
	"pizza-api-go/pkg/utils"

	"github.com/gin-gonic/gin"
)

type IngredientHandler struct {
	svc *services.IngredientService
}

func NewIngredientHandler(svc *services.IngredientService) *IngredientHandler {
	return &IngredientHandler{svc: svc}
}

// Admin: list all ingredients
func (h *IngredientHandler) List(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch ingredients", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// Admin: create
func (h *IngredientHandler) Create(c *gin.Context) {
	var req models.CreateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	it, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to create ingredient", "error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, it)
}

// Admin: update
func (h *IngredientHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req models.UpdateIngredientRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	it, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to update ingredient", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, it)
}

// Admin: delete
func (h *IngredientHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Ingredient not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

// Admin: +/- stock
func (h *IngredientHandler) Adjust(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req models.AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil || utils.ValidateStruct(req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}
	it, err := h.svc.Adjust(c.Request.Context(), id, req.Quantity)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "Insufficient stock or not found", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, it)
}
