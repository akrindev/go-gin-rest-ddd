package main

import (
	"context"
	"log"

	"go-user-api/internal/domain/user"
	"go-user-api/internal/infrastructure/config"
	"go-user-api/internal/infrastructure/database"
	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/infrastructure/repository"

	"github.com/google/uuid"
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

	// Initialize repository
	userRepo := repository.NewUserRepository(db.GetDB(), appLogger)

	// Create sample users
	sampleUsers := []*user.User{
		{
			ID:        uuid.New(),
			FirstName: "John",
			LastName:  "Doe",
			Email:     "john.doe@example.com",
			Phone:     "1234567890",
			Age:       30,
			IsActive:  true,
		},
		{
			ID:        uuid.New(),
			FirstName: "Jane",
			LastName:  "Smith",
			Email:     "jane.smith@example.com",
			Phone:     "0987654321",
			Age:       25,
			IsActive:  true,
		},
		{
			ID:        uuid.New(),
			FirstName: "Bob",
			LastName:  "Johnson",
			Email:     "bob.johnson@example.com",
			Phone:     "5555555555",
			Age:       35,
			IsActive:  true,
		},
		{
			ID:        uuid.New(),
			FirstName: "Alice",
			LastName:  "Williams",
			Email:     "alice.williams@example.com",
			Phone:     "1111111111",
			Age:       28,
			IsActive:  false,
		},
		{
			ID:        uuid.New(),
			FirstName: "Charlie",
			LastName:  "Brown",
			Email:     "charlie.brown@example.com",
			Phone:     "2222222222",
			Age:       42,
			IsActive:  true,
		},
	}

	ctx := context.Background()

	appLogger.LogInfo("Starting user seeding", map[string]interface{}{
		"count": len(sampleUsers),
	})

	// Insert sample users
	for _, u := range sampleUsers {
		// Check if user already exists
		exists, err := userRepo.ExistsByEmail(ctx, u.Email)
		if err != nil {
			appLogger.LogError(err, "Failed to check user existence")
			continue
		}

		if exists {
			appLogger.LogInfo("User already exists, skipping", map[string]interface{}{
				"email": u.Email,
			})
			continue
		}

		// Create user
		if err := userRepo.Create(ctx, u); err != nil {
			appLogger.LogError(err, "Failed to create user")
			continue
		}

		appLogger.LogInfo("User created successfully", map[string]interface{}{
			"id":    u.ID,
			"email": u.Email,
			"name":  u.FirstName + " " + u.LastName,
		})
	}

	appLogger.LogInfo("User seeding completed", nil)
}