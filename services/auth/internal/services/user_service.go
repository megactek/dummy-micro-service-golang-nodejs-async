package services

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
)

// UserService handles user business logic
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(userID string) (*models.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// UpdateUser updates a user's information
func (s *UserService) UpdateUser(userID string, updates *models.UpdateUserRequest) (*models.UserResponse, error) {
	user, err := s.userRepo.UpdateUser(userID, updates)
	if err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(userID string) error {
	return s.userRepo.DeleteUser(userID)
}

// GetAllUsers retrieves all users (admin function)
func (s *UserService) GetAllUsers() ([]*models.UserResponse, error) {
	users, err := s.userRepo.GetAllUsers()
	if err != nil {
		return nil, err
	}

	responses := make([]*models.UserResponse, len(users))
	for i, user := range users {
		response := user.ToResponse()
		responses[i] = &response
	}

	return responses, nil
}
