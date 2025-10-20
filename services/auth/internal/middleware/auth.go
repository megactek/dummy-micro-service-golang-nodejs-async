package middleware

import (
	"auth-service/internal/services"
	"auth-service/pkg/logger"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// JWTMiddleware creates JWT authentication middleware
func JWTMiddleware(authService *services.AuthService, logger *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				logger.Error("Missing authorization header")
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "Missing authorization header",
					"message": "Please provide a valid token",
				})
			}

			// Check if header starts with "Bearer "
			if !strings.HasPrefix(authHeader, "Bearer ") {
				logger.Error("Invalid authorization header format")
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "Invalid authorization header",
					"message": "Authorization header must start with 'Bearer '",
				})
			}

			// Extract token
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			// Parse and validate token
			token, err := authService.ParseToken(tokenString)
			if err != nil {
				logger.Error("Invalid token", "error", err)
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "Invalid token",
					"message": "Token is invalid or expired",
				})
			}

			// Check if token is valid
			if !token.Valid {
				logger.Error("Token is not valid")
				return c.JSON(http.StatusUnauthorized, map[string]interface{}{
					"success": false,
					"error":   "Invalid token",
					"message": "Token is not valid",
				})
			}

			// Set user in context
			c.Set("user", token)
			return next(c)
		}
	}
}
