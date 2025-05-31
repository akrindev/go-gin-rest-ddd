package user

import (
	"time"

	"github.com/google/uuid"
)

// User represents the user entity in the domain
type User struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	FirstName string    `json:"first_name" gorm:"not null" validate:"required,min=2,max=50"`
	LastName  string    `json:"last_name" gorm:"not null" validate:"required,min=2,max=50"`
	Email     string    `json:"email" gorm:"unique;not null" validate:"required,email"`
	Phone     string    `json:"phone" gorm:"unique" validate:"omitempty,min=10,max=15"`
	Age       int       `json:"age" gorm:"not null" validate:"required,min=1,max=120"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName returns the table name for the User entity
func (User) TableName() string {
	return "users"
}

// CreateUserRequest represents the request payload for creating a user
type CreateUserRequest struct {
	FirstName string `json:"first_name" validate:"required,min=2,max=50"`
	LastName  string `json:"last_name" validate:"required,min=2,max=50"`
	Email     string `json:"email" validate:"required,email"`
	Phone     string `json:"phone" validate:"omitempty,min=10,max=15"`
	Age       int    `json:"age" validate:"required,min=1,max=120"`
}

// UpdateUserRequest represents the request payload for updating a user
type UpdateUserRequest struct {
	FirstName *string `json:"first_name,omitempty" validate:"omitempty,min=2,max=50"`
	LastName  *string `json:"last_name,omitempty" validate:"omitempty,min=2,max=50"`
	Email     *string `json:"email,omitempty" validate:"omitempty,email"`
	Phone     *string `json:"phone,omitempty" validate:"omitempty,min=10,max=15"`
	Age       *int    `json:"age,omitempty" validate:"omitempty,min=1,max=120"`
	IsActive  *bool   `json:"is_active,omitempty"`
}

// ToUser converts CreateUserRequest to User entity
func (r *CreateUserRequest) ToUser() *User {
	return &User{
		ID:        uuid.New(),
		FirstName: r.FirstName,
		LastName:  r.LastName,
		Email:     r.Email,
		Phone:     r.Phone,
		Age:       r.Age,
		IsActive:  true,
	}
}

// ApplyUpdates applies the updates from UpdateUserRequest to the User entity
func (u *User) ApplyUpdates(req *UpdateUserRequest) {
	if req.FirstName != nil {
		u.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		u.LastName = *req.LastName
	}
	if req.Email != nil {
		u.Email = *req.Email
	}
	if req.Phone != nil {
		u.Phone = *req.Phone
	}
	if req.Age != nil {
		u.Age = *req.Age
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}
}