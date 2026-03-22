package provider

import "github.com/google/uuid"

// TokenClaims represents the claims extracted from a valid token
type TokenClaims struct {
	UserID uuid.UUID
	Email  string
	Name   string
}

// TokenProvider defines the interface for token operations
type TokenProvider interface {
	GenerateToken(userID uuid.UUID, email, name string) (string, error)
	ValidateToken(tokenString string) (*TokenClaims, error)
}
