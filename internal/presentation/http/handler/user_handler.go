package handler

import (
	"net/http"
	"strconv"

	"go-user-api/internal/domain/user"
	"go-user-api/internal/infrastructure/logger"
	"go-user-api/internal/presentation/http/response"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// UserHandler handles HTTP requests for user operations
type UserHandler struct {
	userService user.Service
	logger      *logger.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService user.Service, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req user.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.LogError(err, "Failed to bind JSON")
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	createdUser, err := h.userService.CreateUser(c.Request.Context(), &req)
	if err != nil {
		h.logger.LogError(err, "Failed to create user")
		if err.Error() == "user with this email already exists" {
			response.ErrorResponse(c, http.StatusConflict, "User already exists", err.Error())
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err.Error())
		return
	}

	h.logger.LogInfo("User created successfully", logrus.Fields{
		"user_id": createdUser.ID,
	})

	response.SuccessResponse(c, http.StatusCreated, "User created successfully", createdUser)
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		h.logger.LogError(err, "Invalid user ID")
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), id)
	if err != nil {
		h.logger.LogError(err, "Failed to get user")
		if err.Error() == "user not found" {
			response.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user", err.Error())
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// GetUsers handles GET /users
func (h *UserHandler) GetUsers(c *gin.Context) {
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	users, total, err := h.userService.GetAllUsers(c.Request.Context(), limit, offset)
	if err != nil {
		h.logger.LogError(err, "Failed to get users")
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get users", err.Error())
		return
	}

	// Create pagination response
	paginationData := map[string]interface{}{
		"users":  users,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	response.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", paginationData)
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		h.logger.LogError(err, "Invalid user ID")
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	var req user.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.LogError(err, "Failed to bind JSON")
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	updatedUser, err := h.userService.UpdateUser(c.Request.Context(), id, &req)
	if err != nil {
		h.logger.LogError(err, "Failed to update user")
		if err.Error() == "user not found" {
			response.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		if err.Error() == "user with this email already exists" {
			response.ErrorResponse(c, http.StatusConflict, "Email already exists", err.Error())
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err.Error())
		return
	}

	h.logger.LogInfo("User updated successfully", logrus.Fields{
		"user_id": updatedUser.ID,
	})

	response.SuccessResponse(c, http.StatusOK, "User updated successfully", updatedUser)
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		h.logger.LogError(err, "Invalid user ID")
		response.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err.Error())
		return
	}

	err = h.userService.DeleteUser(c.Request.Context(), id)
	if err != nil {
		h.logger.LogError(err, "Failed to delete user")
		if err.Error() == "user not found" {
			response.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user", err.Error())
		return
	}

	h.logger.LogInfo("User deleted successfully", logrus.Fields{
		"user_id": id,
	})

	response.SuccessResponse(c, http.StatusOK, "User deleted successfully", nil)
}

// GetUserByEmail handles GET /users/email/:email
func (h *UserHandler) GetUserByEmail(c *gin.Context) {
	email := c.Param("email")
	if email == "" {
		response.ErrorResponse(c, http.StatusBadRequest, "Email is required", "")
		return
	}

	user, err := h.userService.GetUserByEmail(c.Request.Context(), email)
	if err != nil {
		h.logger.LogError(err, "Failed to get user by email")
		if err.Error() == "user not found" {
			response.ErrorResponse(c, http.StatusNotFound, "User not found", err.Error())
			return
		}
		response.ErrorResponse(c, http.StatusInternalServerError, "Failed to get user", err.Error())
		return
	}

	response.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}