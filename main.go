package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pizza-api-go/internal/config"
	"pizza-api-go/internal/database"
	"pizza-api-go/internal/handlers"
	"pizza-api-go/internal/middleware"
	"pizza-api-go/internal/repository"
	"pizza-api-go/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	ctx := context.Background()
	if err := db.RunMigrations(ctx); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	pizzaRepo := repository.NewPizzaRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	ingredientRepo := repository.NewIngredientRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	pizzaService := services.NewPizzaService(pizzaRepo)
	orderService := services.NewOrderService(orderRepo, pizzaRepo, ingredientRepo)
	deliveryService := services.NewDeliveryService(orderService)
	ingredientService := services.NewIngredientService(ingredientRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	pizzaHandler := handlers.NewPizzaHandler(pizzaService)
	orderHandler := handlers.NewOrderHandler(orderService)
	webhookHandler := handlers.NewWebhookHandler(deliveryService)
	adminHandler := handlers.NewAdminHandler(pizzaService, orderService)
	healthHandler := handlers.NewHealthHandler(db)
	ingredientHandler := handlers.NewIngredientHandler(ingredientService)

	// Set up Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(gin.Recovery())

	// Global OPTIONS handler for all preflight requests
	// This ensures all OPTIONS requests get a quick 204 response
	router.OPTIONS("/*path", func(c *gin.Context) {
		c.Status(204) // No Content
	})

	// Health check
	router.GET("/api/health", healthHandler.HealthCheck)

	// Public routes
	// TODO: Enhance pizza endpoint to support filtering, sorting, and pagination
	router.GET("/api/pizzas", pizzaHandler.GetPizzas)

	// Auth routes
	auth := router.Group("/api/auth")
	{
		auth.POST("/signup", authHandler.Signup)
		auth.POST("/login", authHandler.Login)
	}

	// Protected routes
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware(db, cfg.JWTSecret))
	{
		// Order routes
		orders := protected.Group("/orders")
		{
			orders.POST("/", orderHandler.CreateOrder)
			orders.GET("/mine", orderHandler.GetMyOrders)
			orders.GET("/:orderId", orderHandler.GetOrderById)
		}
	}

	// Admin routes
	admin := router.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(db, cfg.JWTSecret))
	admin.Use(middleware.AdminMiddleware())
	{
		admin.GET("/dashboard", adminHandler.GetDashboardStats)
		admin.POST("/pizzas", pizzaHandler.CreatePizza)
		admin.GET("/orders", orderHandler.GetOrders)
		admin.GET("/ingredients", ingredientHandler.List)
		admin.POST("/ingredients", ingredientHandler.Create)
		admin.PUT("/ingredients/:id", ingredientHandler.Update)
		admin.DELETE("/ingredients/:id", ingredientHandler.Delete)
		admin.PATCH("/ingredients/:id/adjust", ingredientHandler.Adjust)
	}

	// Webhook routes
	webhook := router.Group("/api/webhook")
	{
		webhook.POST("/delivery-update", webhookHandler.HandleDeliveryUpdate)
	}

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}