package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the API Gateway
type Config struct {
	Port        string
	Environment string
	LogLevel    string

	// Service URLs
	AuthServiceURL        string
	ChatServiceURL        string
	TransactionServiceURL string

	// Proxy settings
	ProxyTimeout time.Duration
	MaxRetries   int
}

// Load loads configuration from environment variables
func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "3000"),
		Environment: getEnv("NODE_ENV", "development"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		AuthServiceURL:        getEnv("AUTH_SERVICE_URL", "http://localhost:3005"),
		ChatServiceURL:        getEnv("CHAT_SERVICE_URL", "http://localhost:3002"),
		TransactionServiceURL: getEnv("TRANSACTION_SERVICE_URL", "http://localhost:3003"),

		ProxyTimeout: getDurationEnv("PROXY_TIMEOUT", 2*time.Second), // Reduced for speed
		MaxRetries:   getIntEnv("MAX_RETRIES", 1),                    // Single retry for speed
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
