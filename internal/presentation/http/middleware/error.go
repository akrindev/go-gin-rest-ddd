package middleware

import (
	"net/http"

	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/presentation/http/response"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// ErrorHandlingMiddleware creates an error handling middleware
func ErrorHandlingMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.LogError(err.(error), "Panic recovered")
				response.ErrorResponse(c, http.StatusInternalServerError, "Internal server error", "An unexpected error occurred")
				c.Abort()
			}
		}()

		c.Next()

		// Handle errors from handlers
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			logger.WithFields(logrus.Fields{
				"error": err.Error(),
				"path":  c.Request.URL.Path,
			}).Error("Request error")

			response.ErrorResponse(c, http.StatusInternalServerError, "Internal server error", err.Error())
		}
	}
}