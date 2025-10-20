package services

import (
	"auth-service/internal/models"
	"auth-service/pkg/logger"
	"fmt"
)

// EventHandler handles incoming Kafka events
type EventHandler struct {
	logger *logger.Logger
}

// NewEventHandler creates a new event handler
func NewEventHandler(logger *logger.Logger) *EventHandler {
	return &EventHandler{
		logger: logger,
	}
}

// HandleUserEvent handles user events from Kafka
func (h *EventHandler) HandleUserEvent(event *models.UserEvent) error {
	h.logger.Info("Received user event",
		"event_type", event.EventType,
		"user_id", event.UserID,
		"timestamp", event.Timestamp)

	switch event.EventType {
	case "user.created":
		return h.handleUserCreated(event)
	case "user.login":
		return h.handleUserLogin(event)
	case "user.updated":
		return h.handleUserUpdated(event)
	case "user.deleted":
		return h.handleUserDeleted(event)
	default:
		h.logger.Warn("Unknown event type", "event_type", event.EventType)
		return fmt.Errorf("unknown event type: %s", event.EventType)
	}
}

// handleUserCreated handles user created events
func (h *EventHandler) handleUserCreated(event *models.UserEvent) error {
	h.logger.Info("Processing user created event", "user_id", event.UserID)

	// Here you can add business logic for user creation
	// For example: send welcome email, create user profile, etc.

	return nil
}

// handleUserLogin handles user login events
func (h *EventHandler) handleUserLogin(event *models.UserEvent) error {
	h.logger.Info("Processing user login event", "user_id", event.UserID)

	// Here you can add business logic for user login
	// For example: update last login time, log security events, etc.

	return nil
}

// handleUserUpdated handles user updated events
func (h *EventHandler) handleUserUpdated(event *models.UserEvent) error {
	h.logger.Info("Processing user updated event", "user_id", event.UserID)

	// Here you can add business logic for user updates
	// For example: sync user data with other services, etc.

	return nil
}

// handleUserDeleted handles user deleted events
func (h *EventHandler) handleUserDeleted(event *models.UserEvent) error {
	h.logger.Info("Processing user deleted event", "user_id", event.UserID)

	// Here you can add business logic for user deletion
	// For example: cleanup user data, send notifications, etc.

	return nil
}
