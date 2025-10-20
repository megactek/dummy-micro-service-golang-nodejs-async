# Auth Service (Go)

A high-performance authentication microservice built with Go and Echo framework.

## Features

- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: Bcrypt password hashing for security
- **Input Validation**: Comprehensive request validation
- **Rate Limiting**: Built-in rate limiting to prevent abuse
- **Structured Logging**: JSON logging with context
- **Health Checks**: Built-in health monitoring
- **Graceful Shutdown**: Proper cleanup on termination
- **Middleware Support**: CORS, security, logging, and custom middleware

## API Endpoints

### Authentication
- `POST /auth/signup` - User registration
- `POST /auth/login` - User authentication
- `POST /auth/refresh` - Token refresh (requires JWT)

### User Management
- `GET /users/profile` - Get user profile (requires JWT)
- `PUT /users/profile` - Update user profile (requires JWT)

### Health
- `GET /health` - Service health check

## Request/Response Examples

### Signup
```bash
curl -X POST http://localhost:3005/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "username": "johndoe",
    "password": "SecurePass123!"
  }'
```

### Login
```bash
curl -X POST http://localhost:3005/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

### Get Profile (with JWT)
```bash
curl -X GET http://localhost:3005/users/profile \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Environment Variables

- `PORT` - Server port (default: 3005)
- `JWT_SECRET` - JWT signing secret
- `KAFKA_BROKER` - Kafka broker URL
- `DB_HOST` - Database host
- `DB_PORT` - Database port
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name

## Development

### Prerequisites
- Go 1.21+
- Docker (for containerized development)

### Local Development
```bash
# Install dependencies
go mod download

# Run with hot reload (requires air)
go install github.com/cosmtrek/air@latest
air

# Or run directly
go run main.go
```

### Docker Development
```bash
# Build development image
docker build -f Dockerfile.dev -t auth-service:dev .

# Run with hot reload
docker run -p 3005:3005 -v $(pwd):/app auth-service:dev
```

## Architecture

```
├── internal/
│   ├── config/          # Configuration management
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # Custom middleware
│   ├── models/          # Data models
│   ├── repository/      # Data access layer
│   └── services/        # Business logic
├── pkg/
│   ├── logger/          # Logging utilities
│   └── validator/       # Input validation
├── main.go             # Application entry point
├── Dockerfile          # Production image
├── Dockerfile.dev      # Development image
└── .air.toml          # Hot reload configuration
```

## Security Features

- **Password Requirements**: Minimum 8 characters with complexity rules
- **JWT Security**: Secure token generation and validation
- **Rate Limiting**: Prevents brute force attacks
- **Input Validation**: Comprehensive request validation
- **CORS Protection**: Configurable cross-origin policies
- **Security Headers**: Standard security headers

## Performance

- **In-Memory Storage**: Fast user data access (development)
- **Connection Pooling**: Efficient database connections
- **Middleware Optimization**: Minimal overhead middleware
- **Graceful Shutdown**: Clean resource cleanup

## Monitoring

- **Health Endpoint**: `/health` for service monitoring
- **Structured Logging**: JSON logs with context
- **Request Tracking**: Request ID correlation
- **Performance Metrics**: Request duration logging
