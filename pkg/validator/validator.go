// Package validator provides reusable validation helpers for request data.
package validator

import (
	"regexp"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// UUID validates that the given string is a valid UUID v4 format.
// Returns a ValidationError if the value is not a valid UUID.
func UUID(field, value string) error {
	if !uuidRegex.MatchString(value) {
		return &domain.ValidationError{
			Field:   field,
			Message: "must be a valid UUID",
		}
	}
	return nil
}

// Required validates that the given string is not empty.
// Returns a ValidationError if the value is empty.
func Required(field, value string) error {
	if value == "" {
		return &domain.ValidationError{
			Field:   field,
			Message: "is required",
		}
	}
	return nil
}
