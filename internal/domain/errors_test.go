package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/evtim/sprachfreund-api/internal/domain"
)

func TestNotFoundError(t *testing.T) {
	err := &domain.NotFoundError{Resource: "user", ID: "abc123"}
	assert.Equal(t, "user with id abc123 not found", err.Error())
	assert.Implements(t, (*error)(nil), err)
}

func TestValidationError(t *testing.T) {
	err := &domain.ValidationError{Field: "email", Message: "is required"}
	assert.Equal(t, "validation failed for email: is required", err.Error())
	assert.Implements(t, (*error)(nil), err)
}

func TestConflictError(t *testing.T) {
	err := &domain.ConflictError{Resource: "user", Message: "email already exists"}
	assert.Equal(t, "conflict on user: email already exists", err.Error())
	assert.Implements(t, (*error)(nil), err)
}
