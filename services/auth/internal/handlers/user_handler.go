package handlers

import (
	"auth-service/internal/models"
	"auth-service/internal/services"
	"auth-service/pkg/logger"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// UserHandler handles user HTTP requests
type UserHandler struct {
	userService *services.UserService
	logger      *logger.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *services.UserService, logger *logger.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		logger:      logger,
	}
}

// GetProfile retrieves the current user's profile
func (h *UserHandler) GetProfile(c echo.Context) error {
	// Get user from JWT token
	user := c.Get("user").(*jwt.Token)
	userID, err := h.extractUserIDFromToken(user)
	if err != nil {
		h.logger.Error("Failed to extract user ID from token", "error", err)
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success: false,
			Error:   "Invalid token",
			Message: "Unable to extract user information",
		})
	}

	// Get user profile
	profile, err := h.userService.GetUserByID(userID)
	if err != nil {
		h.logger.Error("Failed to get user profile", "error", err, "userID", userID)
		return c.JSON(http.StatusNotFound, models.ErrorResponse{
			Success: false,
			Error:   "User not found",
			Message: "Unable to retrieve user profile",
		})
	}

	h.logger.Info("User profile retrieved", "userID", userID)
	return c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    profile,
		Message: "Profile retrieved successfully",
	})
}

// UpdateProfile updates the current user's profile
func (h *UserHandler) UpdateProfile(c echo.Context) error {
	// Get user from JWT token
	user := c.Get("user").(*jwt.Token)
	userID, err := h.extractUserIDFromToken(user)
	if err != nil {
		h.logger.Error("Failed to extract user ID from token", "error", err)
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success: false,
			Error:   "Invalid token",
			Message: "Unable to extract user information",
		})
	}

	var req models.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Error("Failed to bind update profile request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Invalid request format",
			Message: "Please provide valid update data",
		})
	}

	// Validate request
	if err := c.Validate(&req); err != nil {
		h.logger.Error("Validation failed for update profile request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Validation failed",
			Message: err.Error(),
		})
	}

	// Update user profile
	updatedProfile, err := h.userService.UpdateUser(userID, &req)
	if err != nil {
		h.logger.Error("Failed to update user profile", "error", err, "userID", userID)
		return c.JSON(http.StatusConflict, models.ErrorResponse{
			Success: false,
			Error:   "Update failed",
			Message: err.Error(),
		})
	}

	h.logger.Info("User profile updated", "userID", userID)
	return c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    updatedProfile,
		Message: "Profile updated successfully",
	})
}

// extractUserIDFromToken extracts user ID from JWT token
func (h *UserHandler) extractUserIDFromToken(token *jwt.Token) (string, error) {
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", echo.NewHTTPError(http.StatusUnauthorized, "Invalid token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", echo.NewHTTPError(http.StatusUnauthorized, "User ID not found in token")
	}

	return userID, nil
}
