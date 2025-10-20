package validator

import (
	"regexp"
	"strings"
)

// EmailRegex is a simple email validation regex
var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	if len(email) == 0 || len(email) > 254 {
		return false
	}
	return EmailRegex.MatchString(email)
}

// ValidatePassword validates password strength
func ValidatePassword(password string) (bool, []string) {
	var errors []string

	if len(password) < 8 {
		errors = append(errors, "password must be at least 8 characters long")
	}

	if len(password) > 128 {
		errors = append(errors, "password must be less than 128 characters")
	}

	// Check for at least one uppercase letter
	if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		errors = append(errors, "password must contain at least one uppercase letter")
	}

	// Check for at least one lowercase letter
	if !regexp.MustCompile(`[a-z]`).MatchString(password) {
		errors = append(errors, "password must contain at least one lowercase letter")
	}

	// Check for at least one number
	if !regexp.MustCompile(`[0-9]`).MatchString(password) {
		errors = append(errors, "password must contain at least one number")
	}

	// Check for at least one special character
	if !regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password) {
		errors = append(errors, "password must contain at least one special character")
	}

	return len(errors) == 0, errors
}

// ValidateUsername validates username format
func ValidateUsername(username string) (bool, []string) {
	var errors []string

	if len(username) < 3 {
		errors = append(errors, "username must be at least 3 characters long")
	}

	if len(username) > 50 {
		errors = append(errors, "username must be less than 50 characters")
	}

	// Check for valid characters (alphanumeric and underscore)
	if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(username) {
		errors = append(errors, "username can only contain letters, numbers, and underscores")
	}

	// Check if username starts with a letter
	if !regexp.MustCompile(`^[a-zA-Z]`).MatchString(username) {
		errors = append(errors, "username must start with a letter")
	}

	return len(errors) == 0, errors
}

// SanitizeString removes leading/trailing whitespace and converts to lowercase
func SanitizeString(input string) string {
	return strings.ToLower(strings.TrimSpace(input))
}
