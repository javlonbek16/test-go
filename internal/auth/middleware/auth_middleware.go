package middleware

import (
	"myid-go-backend/internal/auth/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func BasicAuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password, ok := c.Request.BasicAuth()
		if !ok {
			c.Header("WWW-Authenticate", `Basic realm="restricted"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
			return
		}

		user, valid := authService.ValidateUser(username, password)
		if !valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
			return
		}

		// Save user info into context
		c.Set("user", user)
		c.Next()
	}
}
