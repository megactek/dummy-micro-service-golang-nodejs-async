package main

import (
	"api-gateway/internal/config"
	"api-gateway/internal/handlers"
	"api-gateway/internal/middleware"
	"api-gateway/internal/proxy"
	"api-gateway/internal/services"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found, using system environment variables")
	}

	// Initialize configuration
	cfg := config.Load()

	// Set up logging
	setupLogging(cfg.LogLevel)

	// Initialize services
	serviceRegistry := services.NewRegistry(cfg)

	// Initialize proxy manager
	proxyManager := proxy.NewManager(serviceRegistry)

	// Initialize handlers
	handlers := handlers.New(serviceRegistry, proxyManager)

	// Set up Echo router
	e := setupEcho(cfg, handlers)

	// Start server
	logrus.Infof("API Gateway starting on port %s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupLogging(level string) {
	logrus.SetFormatter(&logrus.JSONFormatter{})

	switch level {
	case "debug":
		logrus.SetLevel(logrus.DebugLevel)
	case "info":
		logrus.SetLevel(logrus.InfoLevel)
	case "warn":
		logrus.SetLevel(logrus.WarnLevel)
	case "error":
		logrus.SetLevel(logrus.ErrorLevel)
	default:
		logrus.SetLevel(logrus.InfoLevel)
	}
}

func setupEcho(cfg *config.Config, handlers *handlers.Handlers) *echo.Echo {
	e := echo.New()

	// Hide banner
	e.HideBanner = true

	// Performance optimizations
	e.Server.ReadTimeout = 5 * time.Second
	e.Server.WriteTimeout = 5 * time.Second
	e.Server.IdleTimeout = 60 * time.Second

	// Global middleware (minimal for maximum performance)
	e.Use(middleware.Recovery()) // Recovery first for safety
	e.Use(middleware.CORS())     // CORS
	e.Use(middleware.Security()) // Security headers

	// Health check
	e.GET("/health", handlers.Health)

	// Service routes
	e.Any("/api/auth/*", handlers.ProxyToAuth)
	e.Any("/api/chat/*", handlers.ProxyToChat)
	e.Any("/api/transactions/*", handlers.ProxyToTransactions)

	// Root endpoint
	e.GET("/", handlers.Root)

	// 404 handler
	e.RouteNotFound("*", handlers.NotFound)

	return e
}
