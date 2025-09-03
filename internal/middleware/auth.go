package middleware

import (
	"net/http"
	"strings"

	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"
	"pizza-api-go/pkg/utils"

	"github.com/gin-gonic/gin"
)

type UserContext struct {
	ID   int    `json:"id"`
	Role string `json:"role"`
}

func AuthMiddleware(db *database.DB, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "No token provided"})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid token format"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ValidateToken(tokenString, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Token verification failed"})
			c.Abort()
			return
		}

		// Get user from database
		var user models.User
		err = db.QueryRow(c.Request.Context(),
			"SELECT id, name, email, address, role FROM users WHERE id = $1",
			claims.UserID).Scan(&user.ID, &user.Name, &user.Email, &user.Address, &user.Role)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "User not found"})
			c.Abort()
			return
		}

		// Set user context
		c.Set("user", UserContext{
			ID:   user.ID,
			Role: user.Role,
		})

		c.Next()
	}
}
