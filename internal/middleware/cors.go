package middleware

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORSMiddleware() gin.HandlerFunc {
	config := cors.DefaultConfig()
	
	// Check if running in GitHub Codespaces
	if os.Getenv("CODESPACES") == "true" {
		// In Codespaces, allow dynamic origins
		config.AllowOriginFunc = func(origin string) bool {
			// Allow any GitHub Codespaces domain
			if strings.Contains(origin, ".github.dev") ||
				strings.Contains(origin, ".preview.app.github.dev") ||
				strings.Contains(origin, ".app.github.dev") {
				return true
			}
			// Also allow localhost for port forwarding
			if strings.HasPrefix(origin, "http://localhost:") ||
				strings.HasPrefix(origin, "https://localhost:") {
				return true
			}
			return false
		}
	} else {
		// Local development - allow specific origins
		config.AllowOrigins = []string{
			"http://localhost:3000",
			"http://localhost:5173",
			"http://localhost:5174", // In case port 5173 is busy
			"http://127.0.0.1:5173",
			"http://127.0.0.1:5174",
		}
	}
	
	// Allow all standard methods
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	
	// Allow common headers including those needed for auth
	config.AllowHeaders = []string{
		"Origin",
		"Content-Type",
		"Accept",
		"Authorization",
		"X-Requested-With",
		"Access-Control-Request-Method",
		"Access-Control-Request-Headers",
	}
	
	// Allow credentials for cookies and auth headers
	config.AllowCredentials = true
	
	// Expose headers for the frontend
	config.ExposeHeaders = []string{"Content-Length", "Content-Type"}

	return cors.New(config)
}