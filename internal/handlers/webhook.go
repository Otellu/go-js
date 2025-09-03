package handlers

import (
	"net/http"

	"pizza-api-go/internal/models"
	"pizza-api-go/internal/services"
	"pizza-api-go/pkg/utils"

	"github.com/gin-gonic/gin"
)

type WebhookHandler struct {
	deliveryService *services.DeliveryService
}

func NewWebhookHandler(deliveryService *services.DeliveryService) *WebhookHandler {
	return &WebhookHandler{
		deliveryService: deliveryService,
	}
}

func (h *WebhookHandler) HandleDeliveryUpdate(c *gin.Context) {
	// TODO: Add enhanced payload validation
	// TODO: Validate orderId is valid integer
	// TODO: Validate status is allowed value

	var req models.DeliveryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request body", "error": err.Error()})
		return
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Validation failed", "error": err.Error()})
		return
	}

	// TODO: Add status transition validation
	// TODO: Return proper HTTP status codes (400, 404, 409)
	// TODO: Return enhanced response with previous status

	if err := h.deliveryService.ProcessDeliveryUpdate(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Failed to process delivery update", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Delivery update processed successfully"})
}
