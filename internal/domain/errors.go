// Package domain defines the core domain types, entities, and error types
// for the Sprachfreund application.
package domain

import "fmt"

// NotFoundError indicates that a requested resource does not exist.
type NotFoundError struct {
	Resource string
	ID       string
}

// Error returns a human-readable description of the not-found error.
func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with id %s not found", e.Resource, e.ID)
}

// ValidationError indicates that a request field failed validation.
type ValidationError struct {
	Field   string
	Message string
}

// Error returns a human-readable description of the validation error.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for %s: %s", e.Field, e.Message)
}

// ConflictError indicates that the operation conflicts with existing state.
type ConflictError struct {
	Resource string
	Message  string
}

// Error returns a human-readable description of the conflict error.
func (e *ConflictError) Error() string {
	return fmt.Sprintf("conflict on %s: %s", e.Resource, e.Message)
}

// AuthorizationError indicates that the user is not allowed to access a resource.
type AuthorizationError struct {
	UserID   string
	Resource string
	ID       string
	Message  string
}

// Error returns a human-readable description of the authorization error.
func (e *AuthorizationError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("user %s is not authorized to access %s with id %s", e.UserID, e.Resource, e.ID)
}

// TokenExpiredError indicates that a refresh token has expired or been revoked.
type TokenExpiredError struct{}

// Error returns a human-readable description of the token error.
func (e *TokenExpiredError) Error() string {
	return "token has expired or been revoked"
}

// TutorUnavailableError indicates that the AI tutor service is not configured or reachable.
type TutorUnavailableError struct {
	Reason string
}

// Error returns a human-readable description of the tutor unavailability.
func (e *TutorUnavailableError) Error() string {
	return fmt.Sprintf("tutor unavailable: %s", e.Reason)
}
