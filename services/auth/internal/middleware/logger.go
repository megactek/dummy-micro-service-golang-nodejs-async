package middleware

import (
	"auth-service/pkg/logger"
	"time"

	"github.com/labstack/echo/v4"
)

// RequestLogger creates a request logging middleware
func RequestLogger(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			// Process request
			err := next(c)

			// Calculate duration
			duration := time.Since(start)

			// Log request details
			log.Info("HTTP Request",
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"status", c.Response().Status,
				"duration", duration.String(),
				"remote_addr", c.Request().RemoteAddr,
				"user_agent", c.Request().UserAgent(),
			)

			return err
		}
	}
}
