package user

import (
	"context"

	"github.com/google/uuid"
)

// Repository defines the interface for user data operations
type Repository interface {
	// Create creates a new user
	Create(ctx context.Context, user *User) error
	
	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	
	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*User, error)
	
	// GetAll retrieves all users with pagination
	GetAll(ctx context.Context, limit, offset int) ([]*User, int64, error)
	
	// Update updates an existing user
	Update(ctx context.Context, user *User) error
	
	// Delete deletes a user by ID
	Delete(ctx context.Context, id uuid.UUID) error
	
	// Exists checks if a user exists by ID
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	
	// ExistsByEmail checks if a user exists by email
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}