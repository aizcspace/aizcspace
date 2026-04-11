// Package integration provides integration tests for GAAS Platform
package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gaas-platform/backend/internal/auth/jwt"
)

// TestJWTValidation tests JWT token validation
func TestJWTValidation(t *testing.T) {
	jwtSecret := []byte("test-secret")
	validator := jwt.NewValidatorWithSecret(jwtSecret)

	t.Run("Generate and Validate Token", func(t *testing.T) {
		claims := &jwt.GAASClaims{
			UserID:   "user_123",
			Email:    "test@example.com",
			Username: "testuser",
			Roles:    []string{"user"},
		}

		// Generate token
		token, err := jwt.GenerateToken(claims, jwtSecret, time.Hour)
		require.NoError(t, err)
		assert.NotEmpty(t, token)

		// Validate token
		validatedClaims, err := validator.Validate(token)
		require.NoError(t, err)
		assert.Equal(t, claims.UserID, validatedClaims.UserID)
		assert.Equal(t, claims.Email, validatedClaims.Email)
	})

	t.Run("Validate Invalid Token", func(t *testing.T) {
		_, err := validator.Validate("invalid-token")
		assert.Error(t, err)
	})
}

// TestBifrostIntegration is a placeholder for Bifrost integration tests
func TestBifrostIntegration(t *testing.T) {
	t.Run("Health Check", func(t *testing.T) {
		// This test requires Bifrost to be running
		// Skip in CI environment
		t.Skip("Requires Bifrost service to be running")
	})
}
