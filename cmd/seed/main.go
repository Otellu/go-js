package main

import (
	"context"
	"log"
	"time"

	"pizza-api-go/internal/config"
	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"
	"pizza-api-go/internal/repository"
	"pizza-api-go/pkg/utils"
)

func main() {
	log.Println("Starting database seeding...")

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

	// Seed admin user
	log.Println("Seeding admin user...")
	adminPassword, err := utils.HashPassword("admin123")
	if err != nil {
		log.Fatalf("Failed to hash admin password: %v", err)
	}

	adminUser := &models.User{
		Name:         "Admin User",
		Email:        "admin@pizzashop.com",
		Address:      "123 Admin Street, Admin City",
		PasswordHash: adminPassword,
		Role:         "admin",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := userRepo.Create(ctx, adminUser); err != nil {
		log.Printf("Admin user already exists or failed to create: %v", err)
	} else {
		log.Printf("Admin user created with ID: %d", adminUser.ID)
	}

	// Seed sample pizzas
	log.Println("Seeding sample pizzas...")
	samplePizzas := []struct {
		pizza       models.Pizza
		ingredients []string
	}{
		{
			pizza: models.Pizza{
				Name:      "Margherita",
				Price:     12.99,
				Available: true,
				ImageURL:  "/images/margherita.jpg",
				IsVeg:     true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			ingredients: []string{"Tomato sauce", "Mozzarella", "Basil"},
		},
		{
			pizza: models.Pizza{
				Name:      "Pepperoni",
				Price:     14.99,
				Available: true,
				ImageURL:  "/images/pepperoni.jpg",
				IsVeg:     false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			ingredients: []string{"Tomato sauce", "Mozzarella", "Pepperoni"},
		},
		{
			pizza: models.Pizza{
				Name:      "Vegetarian",
				Price:     13.99,
				Available: true,
				ImageURL:  "/images/vegetarian.jpg",
				IsVeg:     true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			ingredients: []string{"Tomato sauce", "Mozzarella", "Bell peppers", "Mushrooms", "Onions", "Olives"},
		},
		{
			pizza: models.Pizza{
				Name:      "BBQ Chicken",
				Price:     16.99,
				Available: true,
				ImageURL:  "/images/bbq-chicken.jpg",
				IsVeg:     false,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			ingredients: []string{"BBQ sauce", "Mozzarella", "Chicken", "Red onions", "Cilantro"},
		},
	}

	for _, sample := range samplePizzas {
		if err := pizzaRepo.Create(ctx, &sample.pizza, sample.ingredients); err != nil {
			log.Printf("Failed to create pizza %s: %v", sample.pizza.Name, err)
		} else {
			log.Printf("Pizza %s created with ID: %d", sample.pizza.Name, sample.pizza.ID)
		}
	}

	log.Println("Database seeding completed successfully!")
}
