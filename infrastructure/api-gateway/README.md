# API Gateway (Go)

A high-performance API Gateway built with Go and Echo framework for the microservices architecture.

## Features

- **HTTP Proxy**: Routes requests to appropriate microservices
- **Service Discovery**: Configurable service endpoints
- **Middleware**: CORS, Security, Logging, and Recovery
- **Health Checks**: Built-in health monitoring
- **Configuration**: Environment-based configuration
- **Hot Reload**: Development mode with Air for hot reloading

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   API Gateway   │───▶│  Auth Service   │    │  Chat Service   │
│   (Port 3000)   │    │  (Port 3005)    │    │  (Port 3002)    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │
         └───────────────▶ Transaction Service (Port 3003)
```

## Service Routing

| Route | Target Service | Path Rewrite |
|-------|---------------|--------------|
| `/api/auth/*` | Auth Service | `/api/auth` → `/auth` |
| `/api/chat/*` | Chat Service | `/api/chat` → `/` |
| `/api/transactions/*` | Transaction Service | `/api/transactions` → `/api/v1` |

## Configuration

Environment variables:

```bash
# Server
PORT=3000
NODE_ENV=development
LOG_LEVEL=info

# Service URLs
AUTH_SERVICE_URL=http://localhost:3005
CHAT_SERVICE_URL=http://localhost:3002
TRANSACTION_SERVICE_URL=http://localhost:3003

# Proxy Settings
PROXY_TIMEOUT=30s
MAX_RETRIES=3
```

## Development

### Prerequisites

- Go 1.21+
- Docker & Docker Compose

### Local Development

```bash
# Install dependencies
go mod download

# Run with hot reload
go install github.com/cosmtrek/air@latest
air

# Or run directly
go run main.go
```

### Docker Development

```bash
# Build and run with hot reload
docker-compose -f docker-compose.dev.yml up api-gateway

# Or build production image
docker build -t api-gateway .
```

## API Endpoints

### Health Check
```http
GET /health
```

Response:
```json
{
  "status": "ok",
  "service": "api-gateway",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### Root
```http
GET /
```

Response:
```json
{
  "message": "Microservices API Gateway",
  "services": {
    "auth": "/api/auth",
    "chat": "/api/chat", 
    "transactions": "/api/transactions"
  },
  "health": "/health",
  "note": "WebSocket connections (chat) should connect directly to chat service on port 3002"
}
```

## Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -run TestLoad ./internal/config
```

## Production Deployment

The API Gateway is designed for production use with:

- **Security Headers**: XSS protection, content type options, frame options
- **CORS Support**: Configurable cross-origin resource sharing
- **Request Logging**: Structured JSON logging with request/response details
- **Error Handling**: Graceful error handling and recovery
- **Health Monitoring**: Built-in health check endpoint

## Performance

- **Low Latency**: Go's high-performance HTTP handling
- **Memory Efficient**: Minimal memory footprint
- **Concurrent**: Handles thousands of concurrent requests
- **Fast Startup**: Quick container startup times

## Monitoring

The gateway provides structured logging in JSON format:

```json
{
  "level": "info",
  "msg": "Request completed",
  "method": "GET",
  "uri": "/api/auth/health",
  "status": 200,
  "latency": "1.234ms",
  "remote_ip": "127.0.0.1",
  "user_agent": "curl/7.68.0"
}
```
