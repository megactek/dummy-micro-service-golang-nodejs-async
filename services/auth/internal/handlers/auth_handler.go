package handlers

import (
	"auth-service/internal/models"
	"auth-service/internal/services"
	"auth-service/pkg/logger"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// AuthHandler handles authentication HTTP requests
type AuthHandler struct {
	authService *services.AuthService
	logger      *logger.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *services.AuthService, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Signup handles user registration
func (h *AuthHandler) Signup(c echo.Context) error {
	var req models.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Error("Failed to bind signup request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Invalid request format",
			Message: "Please provide valid email, username, and password",
		})
	}

	// Validate request
	if err := c.Validate(&req); err != nil {
		h.logger.Error("Validation failed for signup request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Validation failed",
			Message: err.Error(),
		})
	}

	// Create user
	token, err := h.authService.Signup(&req)
	if err != nil {
		h.logger.Error("Signup failed", "error", err, "email", req.Email)
		return c.JSON(http.StatusConflict, models.ErrorResponse{
			Success: false,
			Error:   "Signup failed",
			Message: err.Error(),
		})
	}

	h.logger.Info("User signed up successfully", "email", req.Email)
	return c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    token,
		Message: "User created successfully",
	})
}

// Login handles user authentication
func (h *AuthHandler) Login(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		h.logger.Error("Failed to bind login request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Invalid request format",
			Message: "Please provide valid email and password",
		})
	}

	// Validate request
	if err := c.Validate(&req); err != nil {
		h.logger.Error("Validation failed for login request", "error", err)
		return c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   "Validation failed",
			Message: err.Error(),
		})
	}

	// Authenticate user
	token, err := h.authService.Login(&req)
	if err != nil {
		h.logger.Error("Login failed", "error", err, "email", req.Email)
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success: false,
			Error:   "Authentication failed",
			Message: "Invalid credentials",
		})
	}

	h.logger.Info("User logged in successfully", "email", req.Email)
	return c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    token,
		Message: "Login successful",
	})
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	// Get user from JWT token
	user := c.Get("user").(*jwt.Token)
	userID, err := h.authService.ExtractUserIDFromToken(user)
	if err != nil {
		h.logger.Error("Failed to extract user ID from token", "error", err)
		return c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success: false,
			Error:   "Invalid token",
			Message: "Unable to extract user information",
		})
	}

	// Generate new tokens
	token, err := h.authService.RefreshToken(userID)
	if err != nil {
		h.logger.Error("Token refresh failed", "error", err, "userID", userID)
		return c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success: false,
			Error:   "Token refresh failed",
			Message: "Unable to generate new tokens",
		})
	}

	h.logger.Info("Token refreshed successfully", "userID", userID)
	return c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    token,
		Message: "Token refreshed successfully",
	})
}
