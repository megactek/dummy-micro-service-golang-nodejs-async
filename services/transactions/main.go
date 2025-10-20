package main

import (
	"log"
	"os"

	"transaction-service/internal/config"
	"transaction-service/internal/database"
	"transaction-service/internal/handlers"
	"transaction-service/internal/middleware"
	"transaction-service/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db := database.NewInMemoryDB()

	// Initialize services
	transactionService := services.NewTransactionService(db)
	messageService := services.NewMessageService(cfg)

	// Initialize Kafka
	if err := messageService.InitializeKafka(); err != nil {
		log.Fatal("Failed to initialize Kafka:", err)
	}

	// Start Kafka consumer
	messageService.StartKafkaConsumer()

	// Initialize handlers
	transactionHandler := handlers.NewTransactionHandler(transactionService, messageService)

	// Setup router
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "transaction-service"})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/transactions", transactionHandler.CreateTransaction)
			protected.GET("/transactions", transactionHandler.GetTransactions)
			protected.GET("/transactions/:id", transactionHandler.GetTransaction)
			protected.PUT("/transactions/:id/status", transactionHandler.UpdateTransactionStatus)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3003"
	}

	log.Printf("Transaction service running on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
