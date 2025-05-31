package service

import (
	"context"
	"errors"
	"fmt"

	"go-user-api/internal/domain/user"
	"go-user-api/internal/infrastructure/logger"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// UserService implements the user.Service interface
type UserService struct {
	userRepo  user.Repository
	validator *validator.Validate
	logger    *logger.Logger
}

// NewUserService creates a new user service
func NewUserService(userRepo user.Repository, validator *validator.Validate, logger *logger.Logger) user.Service {
	return &UserService{
		userRepo:  userRepo,
		validator: validator,
		logger:    logger,
	}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.User, error) {
	s.logger.LogInfo("Creating new user", logrus.Fields{
		"email": req.Email,
	})

	// Validate request
	if err := s.ValidateUser(req); err != nil {
		s.logger.LogError(err, "User validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Check if user with email already exists
	exists, err := s.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		s.logger.LogError(err, "Failed to check user existence by email")
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}

	if exists {
		s.logger.LogWarning("User with email already exists", logrus.Fields{
			"email": req.Email,
		})
		return nil, errors.New("user with this email already exists")
	}

	// Convert request to user entity
	newUser := req.ToUser()

	// Create user
	if err := s.userRepo.Create(ctx, newUser); err != nil {
		s.logger.LogError(err, "Failed to create user")
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.LogInfo("User created successfully", logrus.Fields{
		"user_id": newUser.ID,
		"email":   newUser.Email,
	})

	return newUser, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	s.logger.LogDebug("Getting user by ID", logrus.Fields{
		"user_id": id,
	})

	u, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.LogError(err, "Failed to get user by ID")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if u == nil {
		s.logger.LogWarning("User not found", logrus.Fields{
			"user_id": id,
		})
		return nil, errors.New("user not found")
	}

	return u, nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*user.User, error) {
	s.logger.LogDebug("Getting user by email", logrus.Fields{
		"email": email,
	})

	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		s.logger.LogError(err, "Failed to get user by email")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if u == nil {
		s.logger.LogWarning("User not found", logrus.Fields{
			"email": email,
		})
		return nil, errors.New("user not found")
	}

	return u, nil
}

// GetAllUsers retrieves all users with pagination
func (s *UserService) GetAllUsers(ctx context.Context, limit, offset int) ([]*user.User, int64, error) {
	s.logger.LogDebug("Getting all users", logrus.Fields{
		"limit":  limit,
		"offset": offset,
	})

	// Set default limit if not provided or invalid
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	// Set default offset if negative
	if offset < 0 {
		offset = 0
	}

	users, total, err := s.userRepo.GetAll(ctx, limit, offset)
	if err != nil {
		s.logger.LogError(err, "Failed to get users")
		return nil, 0, fmt.Errorf("failed to get users: %w", err)
	}

	s.logger.LogInfo("Retrieved users successfully", logrus.Fields{
		"count": len(users),
		"total": total,
	})

	return users, total, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, id uuid.UUID, req *user.UpdateUserRequest) (*user.User, error) {
	s.logger.LogInfo("Updating user", logrus.Fields{
		"user_id": id,
	})

	// Validate request
	if err := s.ValidateUser(req); err != nil {
		s.logger.LogError(err, "User validation failed")
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get existing user
	existingUser, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		s.logger.LogError(err, "Failed to get user for update")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if existingUser == nil {
		s.logger.LogWarning("User not found for update", logrus.Fields{
			"user_id": id,
		})
		return nil, errors.New("user not found")
	}

	// Check if email is being updated and if it already exists
	if req.Email != nil && *req.Email != existingUser.Email {
		exists, err := s.userRepo.ExistsByEmail(ctx, *req.Email)
		if err != nil {
			s.logger.LogError(err, "Failed to check email existence")
			return nil, fmt.Errorf("failed to check email existence: %w", err)
		}

		if exists {
			s.logger.LogWarning("Email already exists", logrus.Fields{
				"email": *req.Email,
			})
			return nil, errors.New("user with this email already exists")
		}
	}

	// Apply updates
	existingUser.ApplyUpdates(req)

	// Update user
	if err := s.userRepo.Update(ctx, existingUser); err != nil {
		s.logger.LogError(err, "Failed to update user")
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.LogInfo("User updated successfully", logrus.Fields{
		"user_id": existingUser.ID,
	})

	return existingUser, nil
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	s.logger.LogInfo("Deleting user", logrus.Fields{
		"user_id": id,
	})

	// Check if user exists
	exists, err := s.userRepo.Exists(ctx, id)
	if err != nil {
		s.logger.LogError(err, "Failed to check user existence")
		return fmt.Errorf("failed to check user existence: %w", err)
	}

	if !exists {
		s.logger.LogWarning("User not found for deletion", logrus.Fields{
			"user_id": id,
		})
		return errors.New("user not found")
	}

	// Delete user
	if err := s.userRepo.Delete(ctx, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		s.logger.LogError(err, "Failed to delete user")
		return fmt.Errorf("failed to delete user: %w", err)
	}

	s.logger.LogInfo("User deleted successfully", logrus.Fields{
		"user_id": id,
	})

	return nil
}

// ValidateUser validates user data
func (s *UserService) ValidateUser(user interface{}) error {
	return s.validator.Struct(user)
}