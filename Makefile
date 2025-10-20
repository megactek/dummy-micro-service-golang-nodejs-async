# Microservices Makefile

.PHONY: help dev up down logs clean test

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Development commands
dev: ## Start all services in development mode with Docker
	docker-compose -f docker-compose.dev.yml up -d

build: ## Build all services in development mode with Docker
	make down
	docker-compose -f docker-compose.dev.yml build --no-cache

up: ## Start all services in production mode
	docker-compose up -d

down: ## Stop all services
	docker-compose down
	docker-compose -f docker-compose.dev.yml down

logs: ## Show logs for all services
	docker-compose logs -f

clean: ## Clean up containers and volumes
	docker-compose down -v
	docker-compose -f docker-compose.dev.yml down -v
	docker system prune -f

# Testing
test: ## Run tests for all services
	cd services/auth && go test ./...
	cd services/chat && pnpm test
	cd services/transactions && go test ./...
	cd infrastructure/api-gateway && go test ./...

# Health check
health: ## Check health of all services
	@echo "Checking service health..."
	@curl -s http://localhost:3000/health || echo "API Gateway: DOWN"
	@curl -s http://localhost:3005/health || echo "Auth Service: DOWN"
	@curl -s http://localhost:3002/health || echo "Chat Service: DOWN"
	@curl -s http://localhost:3004/health || echo "Transaction Service: DOWN"
