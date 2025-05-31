package repository

import (
	"context"
	"errors"

	"go-user-api/internal/domain/user"
	"go-user-api/internal/infrastructure/logger"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// UserRepository implements the user.Repository interface
type UserRepository struct {
	db     *gorm.DB
	logger *logger.Logger
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB, logger *logger.Logger) user.Repository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

// Create creates a new user
func (r *UserRepository) Create(ctx context.Context, user *user.User) error {
	r.logger.LogInfo("Creating new user", logrus.Fields{
		"user_id": user.ID,
		"email":   user.Email,
	})

	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		r.logger.LogError(err, "Failed to create user")
		return err
	}

	r.logger.LogInfo("User created successfully", logrus.Fields{
		"user_id": user.ID,
	})

	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	r.logger.LogDebug("Getting user by ID", logrus.Fields{
		"user_id": id,
	})

	var u user.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.LogWarning("User not found", logrus.Fields{
				"user_id": id,
			})
			return nil, nil
		}
		r.logger.LogError(err, "Failed to get user by ID")
		return nil, err
	}

	return &u, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	r.logger.LogDebug("Getting user by email", logrus.Fields{
		"email": email,
	})

	var u user.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			r.logger.LogWarning("User not found", logrus.Fields{
				"email": email,
			})
			return nil, nil
		}
		r.logger.LogError(err, "Failed to get user by email")
		return nil, err
	}

	return &u, nil
}

// GetAll retrieves all users with pagination
func (r *UserRepository) GetAll(ctx context.Context, limit, offset int) ([]*user.User, int64, error) {
	r.logger.LogDebug("Getting all users", logrus.Fields{
		"limit":  limit,
		"offset": offset,
	})

	var users []*user.User
	var total int64

	// Get total count
	if err := r.db.WithContext(ctx).Model(&user.User{}).Count(&total).Error; err != nil {
		r.logger.LogError(err, "Failed to count users")
		return nil, 0, err
	}

	// Get users with pagination
	if err := r.db.WithContext(ctx).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&users).Error; err != nil {
		r.logger.LogError(err, "Failed to get users")
		return nil, 0, err
	}

	r.logger.LogInfo("Retrieved users successfully", logrus.Fields{
		"count": len(users),
		"total": total,
	})

	return users, total, nil
}

// Update updates an existing user
func (r *UserRepository) Update(ctx context.Context, user *user.User) error {
	r.logger.LogInfo("Updating user", logrus.Fields{
		"user_id": user.ID,
	})

	if err := r.db.WithContext(ctx).Save(user).Error; err != nil {
		r.logger.LogError(err, "Failed to update user")
		return err
	}

	r.logger.LogInfo("User updated successfully", logrus.Fields{
		"user_id": user.ID,
	})

	return nil
}

// Delete deletes a user by ID
func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.logger.LogInfo("Deleting user", logrus.Fields{
		"user_id": id,
	})

	result := r.db.WithContext(ctx).Delete(&user.User{}, "id = ?", id)
	if result.Error != nil {
		r.logger.LogError(result.Error, "Failed to delete user")
		return result.Error
	}

	if result.RowsAffected == 0 {
		r.logger.LogWarning("User not found for deletion", logrus.Fields{
			"user_id": id,
		})
		return gorm.ErrRecordNotFound
	}

	r.logger.LogInfo("User deleted successfully", logrus.Fields{
		"user_id": id,
	})

	return nil
}

// Exists checks if a user exists by ID
func (r *UserRepository) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&user.User{}).Where("id = ?", id).Count(&count).Error; err != nil {
		r.logger.LogError(err, "Failed to check user existence")
		return false, err
	}
	return count > 0, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&user.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		r.logger.LogError(err, "Failed to check user existence by email")
		return false, err
	}
	return count > 0, nil
}