package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	config := cors.DefaultConfig()
	
	// Check if running in GitHub Codespaces
	// if os.Getenv("CODESPACES") == "true" {
		// PERMISSIVE MODE for Codespaces
		// This works even when proxies strip the Origin header
		config.AllowAllOrigins = true        // Sets Access-Control-Allow-Origin: *
		config.AllowCredentials = false      // MUST be false when using wildcard origin
		
		// Allow all methods
		config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH", "HEAD"}
		
		// Allow all headers
		config.AllowHeaders = []string{"*"}
		
		// Expose all headers
		config.ExposeHeaders = []string{"*"}
		
		// Cache preflight requests for 1 hour
		config.MaxAge = time.Hour
		
	// } else {
	// 	// RESTRICTIVE MODE for local development and production
	// 	// Use specific origins and allow credentials
	// 	config.AllowOrigins = []string{
	// 		"http://localhost:3000",
	// 		"http://localhost:5173",
	// 		"http://localhost:5174", // In case port 5173 is busy
	// 		"http://127.0.0.1:5173",
	// 		"http://127.0.0.1:5174",
	// 	}
		
	// 	// Allow credentials for auth in local/production
	// 	config.AllowCredentials = true
		
	// 	// Allow standard methods
	// 	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
		
	// 	// Allow common headers including those needed for auth
	// 	config.AllowHeaders = []string{
	// 		"Origin",
	// 		"Content-Type",
	// 		"Accept",
	// 		"Authorization",
	// 		"X-Requested-With",
	// 		"Access-Control-Request-Method",
	// 		"Access-Control-Request-Headers",
	// 	}
		
	// 	// Expose headers for the frontend
	// 	config.ExposeHeaders = []string{"Content-Length", "Content-Type"}
		
	// 	// Cache preflight requests for 5 minutes
	// 	config.MaxAge = 5 * time.Minute
	// }

	return cors.New(config)
}