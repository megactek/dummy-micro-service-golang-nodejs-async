package main

// import (
// 	"auth-service/internal/models"
// 	"auth-service/internal/repository"
// 	"auth-service/internal/services"
// 	"auth-service/pkg/logger"
// 	"fmt"
// 	"time"

// 	"golang.org/x/crypto/bcrypt"
// )

// func main() {
// 	// Initialize components
// 	log := logger.New("perf-test")
// 	userRepo := repository.NewUserRepository()

// 	// Test without Kafka first
// 	authService := services.NewAuthService(userRepo, "test-secret", nil)

// 	// Test data
// 	req := &models.CreateUserRequest{
// 		Email:    "perf-test@example.com",
// 		Username: "perftest",
// 		Password: "TestPassword123!",
// 	}

// 	fmt.Println("=== Performance Test ===")

// 	// Test 1: bcrypt hashing performance
// 	fmt.Println("\n1. Testing bcrypt hashing performance...")
// 	start := time.Now()
// 	_, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
// 	bcryptDuration := time.Since(start)
// 	fmt.Printf("bcrypt hashing: %v\n", bcryptDuration)

// 	// Test 2: JWT generation performance
// 	fmt.Println("\n2. Testing JWT generation performance...")
// 	start = time.Now()
// 	// Create a dummy user for JWT testing
// 	user := &models.User{
// 		ID:       "test-id",
// 		Email:    req.Email,
// 		Username: req.Username,
// 	}
// 	_, err = authService.GenerateTokens(user)
// 	jwtDuration := time.Since(start)
// 	fmt.Printf("JWT generation: %v\n", jwtDuration)

// 	// Test 3: Full signup performance
// 	fmt.Println("\n3. Testing full signup performance...")
// 	start = time.Now()
// 	_, err = authService.Signup(req)
// 	signupDuration := time.Since(start)
// 	fmt.Printf("Full signup: %v\n", signupDuration)

// 	if err != nil {
// 		fmt.Printf("Error: %v\n", err)
// 	}

// 	// Test 4: Multiple signup attempts to see consistency
// 	fmt.Println("\n4. Testing multiple signup attempts...")
// 	for i := 0; i < 5; i++ {
// 		req.Email = fmt.Sprintf("perf-test-%d@example.com", i)
// 		start = time.Now()
// 		_, err = authService.Signup(req)
// 		duration := time.Since(start)
// 		fmt.Printf("Attempt %d: %v\n", i+1, duration)
// 	}

// 	fmt.Println("\n=== Performance Analysis ===")
// 	fmt.Printf("bcrypt cost: %d (default)\n", bcrypt.DefaultCost)
// 	fmt.Printf("bcrypt duration: %v\n", bcryptDuration)
// 	fmt.Printf("JWT duration: %v\n", jwtDuration)
// 	fmt.Printf("Total signup duration: %v\n", signupDuration)

// 	// Recommendations
// 	if bcryptDuration > 50*time.Millisecond {
// 		fmt.Println("\n⚠️  WARNING: bcrypt is taking too long!")
// 		fmt.Println("   Consider reducing bcrypt cost or using a faster hashing algorithm")
// 	}

// 	if signupDuration > 100*time.Millisecond {
// 		fmt.Println("\n⚠️  WARNING: Total signup is too slow!")
// 		fmt.Println("   Consider optimizing the slowest component")
// 	}
// }
