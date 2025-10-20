package main

import (
	"auth-service/internal/config"
	"auth-service/internal/handlers"
	authMiddleware "auth-service/internal/middleware"
	"auth-service/internal/repository"
	"auth-service/internal/services"
	"auth-service/pkg/logger"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Initialize logger
	log := logger.New("auth-service")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	// Initialize repository
	userRepo := repository.NewUserRepository()

	// Initialize Kafka service
	kafkaService, err := services.NewKafkaService(cfg.Kafka.Broker, log)
	if err != nil {
		log.Error("Failed to initialize Kafka service", "error", err)
		// Continue without Kafka if it fails
		kafkaService = nil
	}

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret, kafkaService)
	userService := services.NewUserService(userRepo)

	// Initialize event handler
	eventHandler := services.NewEventHandler(log)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, log)
	userHandler := handlers.NewUserHandler(userService, log)

	// Initialize Echo
	e := echo.New()

	// Register validator
	e.Validator = &CustomValidator{validator: validator.New()}

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(middleware.RequestID())
	e.Use(middleware.Secure())

	// Custom middleware
	e.Use(authMiddleware.RequestLogger(log))

	// Rate limiter
	rateLimiter := authMiddleware.NewRateLimiter(100, time.Minute) // 100 requests per minute
	e.Use(authMiddleware.RateLimiterMiddleware(rateLimiter))

	// Routes
	setupRoutes(e, authHandler, userHandler)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "healthy",
			"service": "auth-service",
		})
	})

	// Start server
	port := cfg.Port
	if port == "" {
		port = "3005"
	}

	log.Info("Starting auth service", "port", port)

	// Start Kafka consumer if Kafka service is available
	if kafkaService != nil {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		go func() {
			if err := kafkaService.StartConsuming(ctx, eventHandler); err != nil {
				log.Error("Kafka consumer error", "error", err)
			}
		}()
	}

	// Graceful shutdown
	go func() {
		if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start server", "error", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Close Kafka service if available
	if kafkaService != nil {
		if err := kafkaService.Close(); err != nil {
			log.Error("Error closing Kafka service", "error", err)
		}
	}

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", "error", err)
	}

	log.Info("Server exited")
}

func setupRoutes(e *echo.Echo, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler) {
	// Auth routes
	auth := e.Group("/auth")
	auth.POST("/signup", authHandler.Signup)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.RefreshToken, middleware.JWT([]byte(os.Getenv("JWT_SECRET"))))

	// User routes (protected)
	users := e.Group("/users")
	users.Use(middleware.JWT([]byte(os.Getenv("JWT_SECRET"))))
	users.GET("/profile", userHandler.GetProfile)
	users.PUT("/profile", userHandler.UpdateProfile)
}

// CustomValidator is a custom validator for Echo
type CustomValidator struct {
	validator *validator.Validate
}

// Validate validates a struct
func (cv *CustomValidator) Validate(i interface{}) error {
	return cv.validator.Struct(i)
}
