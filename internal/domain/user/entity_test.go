package user

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestCreateUserRequest_ToUser(t *testing.T) {
	req := &CreateUserRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Phone:     "1234567890",
		Age:       30,
	}

	user := req.ToUser()

	assert.NotEqual(t, uuid.Nil, user.ID)
	assert.Equal(t, "John", user.FirstName)
	assert.Equal(t, "Doe", user.LastName)
	assert.Equal(t, "john.doe@example.com", user.Email)
	assert.Equal(t, "1234567890", user.Phone)
	assert.Equal(t, 30, user.Age)
	assert.True(t, user.IsActive)
}

func TestUser_ApplyUpdates(t *testing.T) {
	user := &User{
		ID:        uuid.New(),
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Phone:     "1234567890",
		Age:       30,
		IsActive:  true,
	}

	newFirstName := "Jane"
	newAge := 31
	newIsActive := false

	req := &UpdateUserRequest{
		FirstName: &newFirstName,
		Age:       &newAge,
		IsActive:  &newIsActive,
	}

	user.ApplyUpdates(req)

	assert.Equal(t, "Jane", user.FirstName)
	assert.Equal(t, "Doe", user.LastName) // Should remain unchanged
	assert.Equal(t, "john.doe@example.com", user.Email) // Should remain unchanged
	assert.Equal(t, "1234567890", user.Phone) // Should remain unchanged
	assert.Equal(t, 31, user.Age)
	assert.False(t, user.IsActive)
}

func TestUser_ApplyUpdates_NilValues(t *testing.T) {
	user := &User{
		ID:        uuid.New(),
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john.doe@example.com",
		Phone:     "1234567890",
		Age:       30,
		IsActive:  true,
	}

	originalUser := *user

	req := &UpdateUserRequest{
		// All fields are nil
	}

	user.ApplyUpdates(req)

	// Nothing should change
	assert.Equal(t, originalUser.FirstName, user.FirstName)
	assert.Equal(t, originalUser.LastName, user.LastName)
	assert.Equal(t, originalUser.Email, user.Email)
	assert.Equal(t, originalUser.Phone, user.Phone)
	assert.Equal(t, originalUser.Age, user.Age)
	assert.Equal(t, originalUser.IsActive, user.IsActive)
}

func TestUser_TableName(t *testing.T) {
	user := User{}
	assert.Equal(t, "users", user.TableName())
}