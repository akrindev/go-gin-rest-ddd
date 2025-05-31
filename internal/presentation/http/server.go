package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-user-api/internal/infrastructure/config"
	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/presentation/http/handler"
	"go-user-api/internal/presentation/http/routes"

	"github.com/gin-gonic/gin"
)

// Server represents the HTTP server
type Server struct {
	router *gin.Engine
	server *http.Server
	logger *logger.Logger
	config *config.Config
}

// NewServer creates a new HTTP server
func NewServer(
	cfg *config.Config,
	logger *logger.Logger,
	userHandler *handler.UserHandler,
) *Server {
	// Set Gin mode based on environment
	if !cfg.Server.IsDevelopment() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create Gin router
	router := gin.New()

	// Setup routes
	routes.SetupRoutes(router, userHandler, logger)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		router: router,
		server: server,
		logger: logger,
		config: cfg,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.LogInfo("Starting HTTP server", map[string]interface{}{
		"port": s.config.Server.Port,
		"host": s.config.Server.Host,
		"env":  s.config.Server.Env,
	})

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.LogError(err, "Failed to start HTTP server")
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully stops the HTTP server
func (s *Server) Stop(ctx context.Context) error {
	s.logger.LogInfo("Stopping HTTP server", nil)

	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.LogError(err, "Failed to stop HTTP server gracefully")
		return fmt.Errorf("failed to stop server: %w", err)
	}

	s.logger.LogInfo("HTTP server stopped successfully", nil)
	return nil
}

// GetRouter returns the Gin router (useful for testing)
func (s *Server) GetRouter() *gin.Engine {
	return s.router
}