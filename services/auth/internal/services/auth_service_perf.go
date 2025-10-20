package services

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
	"auth-service/pkg/logger"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthServicePerf is a performance-monitored version of AuthService
type AuthServicePerf struct {
	userRepo     *repository.UserRepository
	jwtSecret    string
	kafkaService *KafkaService
	logger       *logger.Logger
}

// NewAuthServicePerf creates a new performance-monitored auth service
func NewAuthServicePerf(userRepo *repository.UserRepository, jwtSecret string, kafkaService *KafkaService, logger *logger.Logger) *AuthServicePerf {
	return &AuthServicePerf{
		userRepo:     userRepo,
		jwtSecret:    jwtSecret,
		kafkaService: kafkaService,
		logger:       logger,
	}
}

// Signup creates a new user account with performance monitoring
func (s *AuthServicePerf) Signup(req *models.CreateUserRequest) (*models.AuthToken, error) {
	start := time.Now()
	s.logger.Info("Signup started", "email", req.Email)

	// Step 1: Email validation
	stepStart := time.Now()
	if !s.isValidEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}
	s.logger.Info("Email validation completed", "duration", time.Since(stepStart))

	// Step 2: Password validation
	stepStart = time.Now()
	if err := s.validatePassword(req.Password); err != nil {
		return nil, err
	}
	s.logger.Info("Password validation completed", "duration", time.Since(stepStart))

	// Step 3: Check if user exists
	stepStart = time.Now()
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}
	s.logger.Info("User existence check completed", "duration", time.Since(stepStart))

	// Step 4: Hash password (likely bottleneck)
	stepStart = time.Now()
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	s.logger.Info("Password hashing completed", "duration", time.Since(stepStart))

	// Step 5: Create user
	stepStart = time.Now()
	user, err := s.userRepo.CreateUser(req, string(hashedPassword))
	if err != nil {
		return nil, err
	}
	s.logger.Info("User creation completed", "duration", time.Since(stepStart))

	// Step 6: Publish Kafka event (potential bottleneck)
	stepStart = time.Now()
	if s.kafkaService != nil {
		userCreatedData := models.UserCreatedData{
			ID:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			CreatedAt: user.CreatedAt,
		}
		if err := s.kafkaService.PublishUserEvent("user.created", user.ID, userCreatedData); err != nil {
			s.logger.Error("Kafka publish failed", "error", err)
		}
	}
	s.logger.Info("Kafka event publishing completed", "duration", time.Since(stepStart))

	// Step 7: Generate tokens
	stepStart = time.Now()
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}
	s.logger.Info("Token generation completed", "duration", time.Since(stepStart))

	totalDuration := time.Since(start)
	s.logger.Info("Signup completed", "total_duration", totalDuration, "email", req.Email)

	return tokens, nil
}

// generateTokens creates JWT tokens for a user
func (s *AuthServicePerf) generateTokens(user *models.User) (*models.AuthToken, error) {
	// Create access token
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      user.ID,
		"email":    user.Email,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour).Unix(),
		"iat":      time.Now().Unix(),
		"type":     "access",
	})

	accessTokenString, err := accessToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	// Create refresh token
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"exp":  time.Now().Add(7 * 24 * time.Hour).Unix(), // 7 days
		"iat":  time.Now().Unix(),
		"type": "refresh",
	})

	refreshTokenString, err := refreshToken.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	return &models.AuthToken{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    3600, // 1 hour
		TokenType:    "Bearer",
	}, nil
}

// isValidEmail validates email format
func (s *AuthServicePerf) isValidEmail(email string) bool {
	return len(email) > 0 && len(email) < 255
}

// validatePassword validates password strength
func (s *AuthServicePerf) validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	return nil
}
