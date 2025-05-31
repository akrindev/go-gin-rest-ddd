package routes

import (
	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/presentation/http/handler"
	"go-user-api/internal/presentation/http/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all routes for the application
func SetupRoutes(
	router *gin.Engine,
	userHandler *handler.UserHandler,
	logger *logger.Logger,
) {
	// Apply global middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.ErrorHandlingMiddleware(logger))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// User routes
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)           // POST /api/v1/users
			users.GET("", userHandler.GetUsers)              // GET /api/v1/users
			users.GET("/:id", userHandler.GetUser)           // GET /api/v1/users/:id
			users.PUT("/:id", userHandler.UpdateUser)        // PUT /api/v1/users/:id
			users.DELETE("/:id", userHandler.DeleteUser)     // DELETE /api/v1/users/:id
			users.GET("/email/:email", userHandler.GetUserByEmail) // GET /api/v1/users/email/:email
		}
	}

	// API documentation endpoint (placeholder)
	router.GET("/docs", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API Documentation",
			"version": "v1",
			"endpoints": map[string]interface{}{
				"health": "GET /health",
				"users": map[string]string{
					"create":        "POST /api/v1/users",
					"list":          "GET /api/v1/users",
					"get":           "GET /api/v1/users/:id",
					"update":        "PUT /api/v1/users/:id",
					"delete":        "DELETE /api/v1/users/:id",
					"get_by_email":  "GET /api/v1/users/email/:email",
				},
			},
		})
	})
}