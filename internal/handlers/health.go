package handlers

import (
	"context"
	"net/http"
	"time"

	"pizza-api-go/internal/database"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db *database.DB
}

func NewHealthHandler(db *database.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	startTime := time.Now()
	
	// Check database connection
	dbStatus := "connected"
	var dbResponseTime time.Duration
	dbStartTime := time.Now()
	
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	
	err := h.db.Ping(ctx)
	dbResponseTime = time.Since(dbStartTime)
	
	if err != nil {
		dbStatus = "disconnected"
	}
	
	totalResponseTime := time.Since(startTime)
	
	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"service":  "pizza-api-go",
		"version":  "1.0.0",
		"time":     time.Now().UTC(),
		"database": gin.H{
			"status":       dbStatus,
			"responseTime": dbResponseTime.Milliseconds(),
			"type":         "PostgreSQL",
		},
		"responseTime": totalResponseTime.Milliseconds(),
	})
}

// Fallback for when DB is not passed (backward compatibility)
func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "pizza-api-go",
		"version": "1.0.0",
		"time":    time.Now().UTC(),
	})
}