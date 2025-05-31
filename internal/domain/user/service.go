package user

import (
	"context"

	"github.com/google/uuid"
)

// Service defines the interface for user business logic
type Service interface {
	// CreateUser creates a new user
	CreateUser(ctx context.Context, req *CreateUserRequest) (*User, error)
	
	// GetUserByID retrieves a user by ID
	GetUserByID(ctx context.Context, id uuid.UUID) (*User, error)
	
	// GetUserByEmail retrieves a user by email
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	
	// GetAllUsers retrieves all users with pagination
	GetAllUsers(ctx context.Context, limit, offset int) ([]*User, int64, error)
	
	// UpdateUser updates an existing user
	UpdateUser(ctx context.Context, id uuid.UUID, req *UpdateUserRequest) (*User, error)
	
	// DeleteUser deletes a user by ID
	DeleteUser(ctx context.Context, id uuid.UUID) error
	
	// ValidateUser validates user data
	ValidateUser(user interface{}) error
}