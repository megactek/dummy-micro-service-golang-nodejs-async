package config

import (
	"os"
)

type Config struct {
	JWTSecret   string
	KafkaBroker string
	Port        string
}

func Load() *Config {
	return &Config{
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key"),
		KafkaBroker: getEnv("KAFKA_BROKER", "localhost:9092"),
		Port:        getEnv("PORT", "3003"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
