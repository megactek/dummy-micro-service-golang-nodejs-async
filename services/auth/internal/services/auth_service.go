package services

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication business logic
type AuthService struct {
	userRepo     *repository.UserRepository
	jwtSecret    string
	kafkaService *KafkaService
}

// NewAuthService creates a new auth service
func NewAuthService(userRepo *repository.UserRepository, jwtSecret string, kafkaService *KafkaService) *AuthService {
	return &AuthService{
		userRepo:     userRepo,
		jwtSecret:    jwtSecret,
		kafkaService: kafkaService,
	}
}

// Signup creates a new user account
func (s *AuthService) Signup(req *models.CreateUserRequest) (*models.AuthToken, error) {
	// Validate email format
	if !s.isValidEmail(req.Email) {
		return nil, errors.New("invalid email format")
	}

	// Validate password strength
	if err := s.validatePassword(req.Password); err != nil {
		return nil, err
	}

	// Check if user already exists
	existingUser, _ := s.userRepo.FindByEmail(req.Email)
	if existingUser != nil {
		return nil, errors.New("user already exists")
	}

	// Hash password (configurable bcrypt cost)
	bcryptCost := s.getBcryptCost()
	fmt.Println("bcryptCost", bcryptCost)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user, err := s.userRepo.CreateUser(req, string(hashedPassword))
	if err != nil {
		return nil, err
	}

	// Publish user created event
	if s.kafkaService != nil {
		userCreatedData := models.UserCreatedData{
			ID:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			CreatedAt: user.CreatedAt,
		}
		if err := s.kafkaService.PublishUserEvent("user.created", user.ID, userCreatedData); err != nil {
			// Log error but don't fail the signup
			// In production, you might want to retry or use a dead letter queue
		}
	}

	// Generate tokens
	return s.generateTokens(user)
}

// Login authenticates a user
func (s *AuthService) Login(req *models.LoginRequest) (*models.AuthToken, error) {
	// Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Publish user login event
	if s.kafkaService != nil {
		userLoginData := models.UserLoginData{
			ID:        user.ID,
			Email:     user.Email,
			Username:  user.Username,
			LoginTime: time.Now(),
		}
		if err := s.kafkaService.PublishUserEvent("user.login", user.ID, userLoginData); err != nil {
			// Log error but don't fail the login
		}
	}

	// Generate tokens
	return s.generateTokens(user)
}

// ValidateUser validates a user by ID
func (s *AuthService) ValidateUser(userID string) (*models.User, error) {
	return s.userRepo.FindByID(userID)
}

// RefreshToken generates new tokens for a user
func (s *AuthService) RefreshToken(userID string) (*models.AuthToken, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return s.generateTokens(user)
}

// GenerateTokens is a public method for generating tokens (for testing)
func (s *AuthService) GenerateTokens(user *models.User) (*models.AuthToken, error) {
	return s.generateTokens(user)
}

// generateTokens creates JWT tokens for a user
func (s *AuthService) generateTokens(user *models.User) (*models.AuthToken, error) {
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

// ParseToken parses and validates a JWT token
func (s *AuthService) ParseToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtSecret), nil
	})
}

// ExtractUserIDFromToken extracts user ID from a JWT token
func (s *AuthService) ExtractUserIDFromToken(token *jwt.Token) (string, error) {
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("invalid token claims")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return "", errors.New("user ID not found in token")
	}

	return userID, nil
}

// isValidEmail validates email format
func (s *AuthService) isValidEmail(email string) bool {
	// Simple email validation - in production, use a proper email validation library
	return len(email) > 0 && len(email) < 255
}

// validatePassword validates password strength
func (s *AuthService) validatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	// Add more password validation rules as needed
	return nil
}

// getBcryptCost returns the bcrypt cost based on environment
func (s *AuthService) getBcryptCost() int {
	// Default to cost 4 for development (fast), 10+ for production (secure)
	cost := 4

	if envCost := os.Getenv("BCRYPT_COST"); envCost != "" {
		if parsedCost, err := strconv.Atoi(envCost); err == nil && parsedCost >= 4 && parsedCost <= 15 {
			cost = parsedCost
		}
	}

	return cost
}
