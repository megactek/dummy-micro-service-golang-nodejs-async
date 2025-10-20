package services

import (
	"api-gateway/internal/config"
	"time"
)

// Service represents a microservice configuration
type Service struct {
	Name    string
	BaseURL string
	Timeout time.Duration
}

// Registry manages service configurations
type Registry struct {
	config   *config.Config
	services map[string]*Service
}

// NewRegistry creates a new service registry
func NewRegistry(cfg *config.Config) *Registry {
	registry := &Registry{
		config:   cfg,
		services: make(map[string]*Service),
	}

	// Register services
	registry.services["auth"] = &Service{
		Name:    "auth",
		BaseURL: cfg.AuthServiceURL,
		Timeout: cfg.ProxyTimeout,
	}

	registry.services["chat"] = &Service{
		Name:    "chat",
		BaseURL: cfg.ChatServiceURL,
		Timeout: cfg.ProxyTimeout,
	}

	registry.services["transactions"] = &Service{
		Name:    "transactions",
		BaseURL: cfg.TransactionServiceURL,
		Timeout: cfg.ProxyTimeout,
	}

	return registry
}

// GetService returns a service by name
func (r *Registry) GetService(name string) (*Service, bool) {
	service, exists := r.services[name]
	return service, exists
}

// GetAllServices returns all registered services
func (r *Registry) GetAllServices() map[string]*Service {
	return r.services
}
