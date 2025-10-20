package handlers

import (
	"api-gateway/internal/proxy"
	"api-gateway/internal/services"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

// Handlers contains all HTTP handlers
type Handlers struct {
	registry     *services.Registry
	proxyManager *proxy.Manager
}

// New creates a new handlers instance
func New(registry *services.Registry, proxyManager *proxy.Manager) *Handlers {
	return &Handlers{
		registry:     registry,
		proxyManager: proxyManager,
	}
}

// Health handles health check requests
func (h *Handlers) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status":    "ok",
		"service":   "api-gateway",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// Root handles root endpoint requests
func (h *Handlers) Root(c echo.Context) error {
	services := h.registry.GetAllServices()
	serviceURLs := make(map[string]string)

	for name := range services {
		serviceURLs[name] = "/api/" + name
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":  "Microservices API Gateway",
		"services": serviceURLs,
		"health":   "/health",
		"note":     "WebSocket connections (chat) should connect directly to chat service on port 3002",
	})
}

// ProxyToAuth proxies requests to auth service
func (h *Handlers) ProxyToAuth(c echo.Context) error {
	return h.proxyManager.ProxyToAuth(c)
}

// ProxyToChat proxies requests to chat service
func (h *Handlers) ProxyToChat(c echo.Context) error {
	return h.proxyManager.ProxyToChat(c)
}

// ProxyToTransactions proxies requests to transaction service
func (h *Handlers) ProxyToTransactions(c echo.Context) error {
	return h.proxyManager.ProxyToTransactions(c)
}

// NotFound handles 404 requests
func (h *Handlers) NotFound(c echo.Context) error {
	return c.JSON(http.StatusNotFound, map[string]interface{}{
		"error": "Route not found",
		"path":  c.Request().URL.Path,
	})
}
