package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Set test environment variables
	os.Setenv("PORT", "8080")
	os.Setenv("AUTH_SERVICE_URL", "http://test-auth:3005")
	os.Setenv("LOG_LEVEL", "debug")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("Expected port 8080, got %s", cfg.Port)
	}

	if cfg.AuthServiceURL != "http://test-auth:3005" {
		t.Errorf("Expected auth service URL http://test-auth:3005, got %s", cfg.AuthServiceURL)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("Expected log level debug, got %s", cfg.LogLevel)
	}

	// Test default values
	if cfg.Environment != "development" {
		t.Errorf("Expected default environment development, got %s", cfg.Environment)
	}

	if cfg.ProxyTimeout != 30*time.Second {
		t.Errorf("Expected default proxy timeout 30s, got %v", cfg.ProxyTimeout)
	}

	// Clean up
	os.Unsetenv("PORT")
	os.Unsetenv("AUTH_SERVICE_URL")
	os.Unsetenv("LOG_LEVEL")
}
