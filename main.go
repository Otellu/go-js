package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

type HealthResponse struct {
	Status   string    `json:"status"`
	Service  string    `json:"service"`
	Database string    `json:"database"`
	Time     time.Time `json:"time"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

var db *sql.DB

func initDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("POSTGRES_URL")
	}
	if dsn == "" {
		dsn = "postgres://dev:dev@localhost:5432/app?sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return db.Ping()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	dbStatus := "connected"
	if err := db.Ping(); err != nil {
		dbStatus = "disconnected"
	}

	response := HealthResponse{
		Status:   "healthy",
		Service:  "go-api",
		Database: dbStatus,
		Time:     time.Now(),
	}

	json.NewEncoder(w).Encode(response)
}

func apiInfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	response := APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"version":     "1.0.0",
			"environment": getEnvironment(),
			"endpoints": []string{
				"/api/health",
				"/api/info",
				"/api/users",
				"/api/cors-debug",
			},
		},
	}

	json.NewEncoder(w).Encode(response)
}

func corsDebugHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = "No Origin header present"
	}
	
	response := map[string]interface{}{
		"request": map[string]interface{}{
			"origin":     origin,
			"method":     r.Method,
			"headers":    r.Header,
			"url":        r.URL.String(),
		},
		"environment": map[string]string{
			"CODESPACES":     os.Getenv("CODESPACES"),
			"CODESPACE_NAME": os.Getenv("CODESPACE_NAME"),
			"GO_ENV":         os.Getenv("GO_ENV"),
		},
		"cors_mode": getCORSMode(),
		"timestamp": time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

func getCORSMode() string {
	if os.Getenv("CODESPACES") == "true" && os.Getenv("GO_ENV") == "development" {
		return "codespaces-permissive"
	}
	return "standard"
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Example endpoint - replace with actual implementation
	users := []map[string]interface{}{
		{"id": 1, "name": "Example User", "email": "user@example.com"},
	}

	response := APIResponse{
		Success: true,
		Data:    users,
	}

	json.NewEncoder(w).Encode(response)
}

func getEnvironment() string {
	if os.Getenv("CODESPACES") == "true" {
		return "codespaces"
	}
	if os.Getenv("GO_ENV") == "development" {
		return "development"
	}
	return "production"
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		origin := r.Header.Get("Origin")
		forwardedHost := r.Header.Get("X-Forwarded-Host")
		
		if origin == "" {
			origin = "no-origin"
		}
		
		log.Printf("[%s] %s from %s (forwarded: %s) - %s", 
			r.Method, r.RequestURI, origin, forwardedHost, time.Since(start))
		
		next.ServeHTTP(w, r)
	})
}

// Custom CORS middleware for Codespaces
func customCORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In Codespaces, always add CORS headers
		if os.Getenv("CODESPACES") == "true" {
			origin := r.Header.Get("Origin")
			
			// If no origin, construct from forwarded headers
			if origin == "" && r.Header.Get("X-Forwarded-Host") != "" {
				// Try to construct the origin from the forwarded host
				proto := r.Header.Get("X-Forwarded-Proto")
				if proto == "" {
					proto = "https"
				}
				origin = proto + "://" + r.Header.Get("X-Forwarded-Host")
				log.Printf("Constructed origin from forwarded headers: %s", origin)
			}
			
			// Set CORS headers explicitly
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			} else {
				// Fallback for requests without any origin information
				w.Header().Set("Access-Control-Allow-Origin", "*")
			}
			
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization, X-CSRF-Token")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "3600")
			
			// Important: Don't use credentials with wildcard origin
			if w.Header().Get("Access-Control-Allow-Origin") != "*" {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			
			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Initialize database
	if err := initDB(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
		log.Println("API will run without database features")
	} else {
		log.Println("Database connected successfully")
		defer db.Close()
	}

	// Create router
	r := mux.NewRouter()
	
	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.Use(loggingMiddleware)
	api.HandleFunc("/health", healthHandler).Methods("GET")
	api.HandleFunc("/info", apiInfoHandler).Methods("GET")
	api.HandleFunc("/users", usersHandler).Methods("GET")
	api.HandleFunc("/cors-debug", corsDebugHandler).Methods("GET", "OPTIONS")

	// CORS configuration with best practices
	var handler http.Handler
	
	if os.Getenv("CODESPACES") == "true" {
		// Use custom middleware for Codespaces that manually sets headers
		log.Println("Using custom CORS middleware for Codespaces")
		handler = customCORSMiddleware(r)
	} else {
		// Use rs/cors for local/production with specific origins
		allowedOrigins := []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:3000",  // Common React port
			"http://127.0.0.1:3000",
		}
		
		log.Printf("Using rs/cors with allowed origins: %v", allowedOrigins)
		
		c := cors.New(cors.Options{
			AllowedOrigins:   allowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Content-Type", "Content-Length", "Accept-Encoding", "Authorization", "X-CSRF-Token"},
			ExposedHeaders:   []string{"Content-Length", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           3600,
			Debug:            os.Getenv("GO_ENV") == "development",
		})
		handler = c.Handler(r)
	}

	// Get port from environment or default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting Go API server on %s", addr)
	log.Printf("Environment: %s", getEnvironment())
	
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}