package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Validator handles JWT token validation
type Validator struct {
	keyFunc    jwt.Keyfunc
	skipVerify bool
}

// NewValidator creates a new JWT validator with Keycloak public key
func NewValidator(keycloakCertsURL string) (*Validator, error) {
	// For development, we can skip signature verification
	// In production, fetch and cache Keycloak public keys
	skipVerify := keycloakCertsURL == ""

	return &Validator{
		keyFunc: func(token *jwt.Token) (interface{}, error) {
			// In production, verify algorithm and return public key
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// Return nil for now - actual key verification would be implemented
			return nil, nil
		},
		skipVerify: skipVerify,
	}, nil
}

// NewValidatorWithSecret creates a validator for testing with a shared secret
func NewValidatorWithSecret(secret []byte) *Validator {
	return &Validator{
		keyFunc: func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secret, nil
		},
		skipVerify: false,
	}
}

// Validate parses and validates a JWT token
func (v *Validator) Validate(tokenString string) (*GAASClaims, error) {
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256", "HS256"}),
		jwt.WithIssuedAt(),
	)

	if v.skipVerify {
		// For development - parse without verification
		token, _, err := new(jwt.Parser).ParseUnverified(tokenString, &GAASClaims{})
		if err != nil {
			return nil, fmt.Errorf("failed to parse token: %w", err)
		}

		if claims, ok := token.Claims.(*GAASClaims); ok {
			return claims, nil
		}
		return nil, fmt.Errorf("invalid claims structure")
	}

	token, err := parser.ParseWithClaims(tokenString, &GAASClaims{}, v.keyFunc)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}

	if claims, ok := token.Claims.(*GAASClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GenerateToken creates a new JWT token (for testing/development)
func GenerateToken(claims *GAASClaims, secret []byte, duration time.Duration) (string, error) {
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(duration))
	claims.IssuedAt = jwt.NewNumericDate(time.Now())

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
