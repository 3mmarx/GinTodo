package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserID returns the authenticated user's ID set by AuthMiddleware.
// It writes a 401 response and returns false when the middleware did not run.
func UserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return "", false
	}

	id, ok := userID.(string)
	if !ok || id == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
		return "", false
	}

	return id, true
}
