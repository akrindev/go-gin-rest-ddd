package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-user-api/internal/application/service"
	"go-user-api/internal/infrastructure/config"
	"go-user-api/internal/infrastructure/database"
	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/infrastructure/repository"
	"go-user-api/internal/presentation/http"
	"go-user-api/internal/presentation/http/handler"

	"github.com/go-playground/validator/v10"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	appLogger, err := logger.NewLogger(&cfg.Log)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	appLogger.LogInfo("Starting application", map[string]interface{}{
		"env": cfg.Server.Env,
	})

	// Initialize database
	db, err := database.NewDatabase(&cfg.Database)
	if err != nil {
		appLogger.LogError(err, "Failed to connect to database")
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			appLogger.LogError(err, "Failed to close database connection")
		}
	}()

	// Test database connection
	if err := db.Ping(); err != nil {
		appLogger.LogError(err, "Failed to ping database")
		log.Fatalf("Failed to ping database: %v", err)
	}

	appLogger.LogInfo("Database connected successfully", nil)

	// Run database migrations
	if err := db.AutoMigrate(); err != nil {
		appLogger.LogError(err, "Failed to run database migrations")
		log.Fatalf("Failed to run database migrations: %v", err)
	}

	appLogger.LogInfo("Database migrations completed successfully", nil)

	// Initialize validator
	validate := validator.New()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.GetDB(), appLogger)

	// Initialize services
	userService := service.NewUserService(userRepo, validate, appLogger)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, appLogger)

	// Initialize HTTP server
	server := http.NewServer(cfg, appLogger, userHandler)

	// Start server in a goroutine
	go func() {
		if err := server.Start(); err != nil {
			appLogger.LogError(err, "Server failed to start")
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	appLogger.LogInfo("Server started successfully", map[string]interface{}{
		"port": cfg.Server.Port,
	})

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.LogInfo("Shutting down server...", nil)

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server
	if err := server.Stop(ctx); err != nil {
		appLogger.LogError(err, "Server forced to shutdown")
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	appLogger.LogInfo("Server exited", nil)
}