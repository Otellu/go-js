package handlers

import (
	"net/http"

	"pizza-api-go/internal/services"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	pizzaService *services.PizzaService
	orderService *services.OrderService
}

func NewAdminHandler(pizzaService *services.PizzaService, orderService *services.OrderService) *AdminHandler {
	return &AdminHandler{
		pizzaService: pizzaService,
		orderService: orderService,
	}
}

func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	// TODO: Implement real dashboard statistics
	// TODO: Aggregate data from order, user, and pizza services
	// TODO: Add revenue calculation from orders
	// TODO: Add order status breakdown

	stats := gin.H{
		"total_orders": 0,
		"total_users":  0,
		"total_pizzas": 0,
		"revenue":      0.0,
	}

	c.JSON(http.StatusOK, stats)
}
