package httpx

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Error writes a JSON error response with the given status and message.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

// InternalError logs err and writes a generic 500 response so internal
// details are never exposed to clients.
func InternalError(c *gin.Context, err error) {
	slog.Error("request failed",
		"method", c.Request.Method,
		"path", c.FullPath(),
		"error", err,
	)

	Error(c, http.StatusInternalServerError, "Internal server error")
}
