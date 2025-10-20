package proxy

import (
	"api-gateway/internal/services"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

// Manager handles HTTP proxying to microservices
type Manager struct {
	registry *services.Registry
	client   *http.Client
}

// NewManager creates a new proxy manager
func NewManager(registry *services.Registry) *Manager {
	// Minimal HTTP client for maximum speed
	transport := &http.Transport{
		MaxIdleConns:        50,               // Keep connections alive
		MaxIdleConnsPerHost: 5,                // Per-host connection pool
		IdleConnTimeout:     30 * time.Second, // Keep idle connections
		DisableKeepAlives:   false,            // Enable keep-alive
		DisableCompression:  true,             // Skip compression for speed
	}

	return &Manager{
		registry: registry,
		client: &http.Client{
			Transport: transport,
			Timeout:   2 * time.Second, // Very short timeout for speed
		},
	}
}

// ProxyRequest proxies a request to the specified service
func (m *Manager) ProxyRequest(c echo.Context, serviceName string, pathRewrite func(string) string) error {
	service, exists := m.registry.GetService(serviceName)
	if !exists {
		return c.JSON(http.StatusBadGateway, map[string]string{
			"error": fmt.Sprintf("Service %s not found", serviceName),
		})
	}

	// Build target URL
	targetPath := c.Request().URL.Path
	if pathRewrite != nil {
		targetPath = pathRewrite(targetPath)
	}

	targetURL := service.BaseURL + targetPath
	if c.Request().URL.RawQuery != "" {
		targetURL += "?" + c.Request().URL.RawQuery
	}

	logrus.Infof("[%s] %s %s -> %s", strings.ToUpper(serviceName), c.Request().Method, c.Request().URL.Path, targetURL)

	// Create new request
	req, err := http.NewRequestWithContext(
		context.Background(),
		c.Request().Method,
		targetURL,
		c.Request().Body,
	)
	if err != nil {
		logrus.Errorf("Failed to create request: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to create request",
		})
	}

	// Copy headers
	for key, values := range c.Request().Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Make request
	resp, err := m.client.Do(req)
	if err != nil {
		logrus.Errorf("Service %s error: %v", serviceName, err)
		return c.JSON(http.StatusServiceUnavailable, map[string]string{
			"error": fmt.Sprintf("%s service unavailable", serviceName),
		})
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Response().Header().Add(key, value)
		}
	}

	// Set status code
	c.Response().Status = resp.StatusCode

	// Stream response body directly for better performance
	_, err = io.Copy(c.Response().Writer, resp.Body)
	if err != nil {
		logrus.Errorf("Failed to copy response body: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to copy response",
		})
	}

	return nil
}

// ProxyToAuth proxies requests to auth service
func (m *Manager) ProxyToAuth(c echo.Context) error {
	return m.ProxyRequest(c, "auth", func(path string) string {
		// Rewrite /api/auth/* to /auth/*
		return strings.Replace(path, "/api/auth", "/auth", 1)
	})
}

// ProxyToChat proxies requests to chat service
func (m *Manager) ProxyToChat(c echo.Context) error {
	return m.ProxyRequest(c, "chat", func(path string) string {
		// Rewrite /api/chat/* to /*
		return strings.Replace(path, "/api/chat", "", 1)
	})
}

// ProxyToTransactions proxies requests to transaction service
func (m *Manager) ProxyToTransactions(c echo.Context) error {
	return m.ProxyRequest(c, "transactions", func(path string) string {
		// Rewrite /api/transactions/* to /api/v1/* (except for health)
		if strings.Contains(path, "/health") {
			return strings.Replace(path, "/api/transactions", "", 1)
		}
		// Handle the case where client sends /api/transactions/api/v1/transactions
		// We need to extract just the /api/v1/transactions part
		if strings.Contains(path, "/api/transactions/api/v1/") {
			return strings.Replace(path, "/api/transactions", "", 1)
		}
		// For normal paths like /api/transactions/transactions, replace with /api/v1/transactions
		return strings.Replace(path, "/api/transactions", "/api/v1", 1)
	})
}
