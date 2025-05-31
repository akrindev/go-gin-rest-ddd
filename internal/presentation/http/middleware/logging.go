package middleware

import (
	"time"

	"go-user-api/internal/infrastructure/logger"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware creates a logging middleware
func LoggingMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Log request
		logger.LogRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Writer.Status(),
			latency.String(),
		)
	}
}