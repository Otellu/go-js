package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

/* ---------- Types ---------- */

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

/* ---------- DB ---------- */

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

/* ---------- Handlers ---------- */

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	dbStatus := "connected"
	if err := db.Ping(); err != nil {
		dbStatus = "disconnected"
	}
	json.NewEncoder(w).Encode(HealthResponse{
		Status:   "healthy",
		Service:  "go-api",
		Database: dbStatus,
		Time:     time.Now(),
	})
}

func apiInfoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(APIResponse{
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
	})
}

func corsDebugHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = "No Origin header present"
	}
	hcopy := make(map[string][]string, len(r.Header))
	for k, v := range r.Header {
		hcopy[k] = v
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"request": map[string]interface{}{
			"origin":  origin,
			"method":  r.Method,
			"headers": hcopy,
			"url":     r.URL.String(),
		},
		"environment": map[string]string{
			"CODESPACES":     os.Getenv("CODESPACES"),
			"CODESPACE_NAME": os.Getenv("CODESPACE_NAME"),
			"GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN": os.Getenv("GITHUB_CODESPACES_PORT_FORWARDING_DOMAIN"),
			"GO_ENV": os.Getenv("GO_ENV"),
		},
		"timestamp": time.Now(),
	})
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	users := []map[string]interface{}{
		{"id": 1, "name": "Example User", "email": "user@example.com"},
	}
	json.NewEncoder(w).Encode(APIResponse{Success: true, Data: users})
}

/* ---------- Utils / Middleware ---------- */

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
		if origin == "" {
			origin = "no-origin"
		}
		log.Printf("[%s] %s from %s - %s", r.Method, r.RequestURI, origin, time.Since(start))
		next.ServeHTTP(w, r)
	})
}

/* ---------- CORS ---------- */

// Always-on wildcard CORS for Codespaces dev.
// IMPORTANT: only safe because the frontend uses credentials: 'omit'.
func simpleWildcardCORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set on ALL responses, even if the proxy stripped Origin.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		// Let preflight ask for anything; browsers will send what they need.
		reqHeaders := r.Header.Get("Access-Control-Request-Headers")
		if reqHeaders == "" {
			reqHeaders = "Accept, Content-Type, Authorization, X-CSRF-Token"
		}
		w.Header().Set("Access-Control-Allow-Headers", reqHeaders)
		// Expose a couple of useful headers
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		// Cache preflight
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Short-circuit preflights
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Safer restricted CORS when NOT in Codespaces (local / prod)
func restrictedCORS(r http.Handler) http.Handler {
	allowed := []string{
		"http://localhost:5173", "http://127.0.0.1:5173",
		"http://localhost:3000", "http://127.0.0.1:3000",
	}
	if raw := strings.TrimSpace(os.Getenv("CORS_ORIGINS")); raw != "" {
		parts := strings.Split(raw, ",")
		allowed = make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				allowed = append(allowed, s)
			}
		}
	}
	return cors.New(cors.Options{
		AllowedOrigins:   allowed,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Content-Length", "Content-Type"},
		AllowCredentials: true, // exact-origin echo
		MaxAge:           3600,
		Debug:            os.Getenv("GO_ENV") == "development",
	}).Handler(r)
}

/* ---------- main ---------- */

func main() {
	// DB
	if err := initDB(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
		log.Println("API will run without database features")
	} else {
		log.Println("Database connected successfully")
		defer db.Close()
	}

	// Router
	r := mux.NewRouter()

	api := r.PathPrefix("/api").Subrouter()
	api.Use(loggingMiddleware)

	api.HandleFunc("/health", healthHandler).Methods("GET", "OPTIONS")
	api.HandleFunc("/info", apiInfoHandler).Methods("GET", "OPTIONS")
	api.HandleFunc("/users", usersHandler).Methods("GET", "OPTIONS")
	api.HandleFunc("/cors-debug", corsDebugHandler).Methods("GET", "OPTIONS")

	// Catch-all OPTIONS (future-proof)
	api.Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	// CORS: wildcard in Codespaces, restricted otherwise
	var handler http.Handler = r
	if os.Getenv("CODESPACES") == "true" {
		log.Println("CORS mode: Codespaces (wildcard, no credentials)")
		handler = simpleWildcardCORSMiddleware(r)
	} else {
		handler = restrictedCORS(r)
	}

	// Start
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