package repository

import (
	"auth-service/internal/models"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

// UserRepository handles user data operations
type UserRepository struct {
	users map[string]*models.User
	mutex sync.RWMutex
}

// NewUserRepository creates a new user repository
func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]*models.User),
		mutex: sync.RWMutex{},
	}
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(userData *models.CreateUserRequest, hashedPassword string) (*models.User, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Check if user already exists
	for _, user := range r.users {
		if user.Email == userData.Email {
			return nil, errors.New("user already exists")
		}
	}

	now := time.Now()
	user := &models.User{
		ID:        uuid.New().String(),
		Email:     userData.Email,
		Username:  userData.Username,
		Password:  hashedPassword,
		CreatedAt: now,
		UpdatedAt: now,
	}

	r.users[user.ID] = user
	return user, nil
}

// FindByEmail finds a user by email
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, errors.New("user not found")
}

// FindByID finds a user by ID
func (r *UserRepository) FindByID(id string) (*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// UpdateUser updates a user
func (r *UserRepository) UpdateUser(id string, updates *models.UpdateUserRequest) (*models.User, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	// Update fields if provided
	if updates.Username != "" {
		user.Username = updates.Username
	}
	if updates.Email != "" {
		// Check if email is already taken by another user
		for _, u := range r.users {
			if u.Email == updates.Email && u.ID != id {
				return nil, errors.New("email already taken")
			}
		}
		user.Email = updates.Email
	}

	user.UpdatedAt = time.Now()
	r.users[id] = user

	return user, nil
}

// DeleteUser deletes a user
func (r *UserRepository) DeleteUser(id string) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[id]; !exists {
		return errors.New("user not found")
	}

	delete(r.users, id)
	return nil
}

// GetAllUsers returns all users (for admin purposes)
func (r *UserRepository) GetAllUsers() ([]*models.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	users := make([]*models.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}

	return users, nil
}
