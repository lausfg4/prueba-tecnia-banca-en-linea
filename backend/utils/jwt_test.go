package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidateToken(t *testing.T) {
	secret := "test-secret-key"
	userID := "user123"
	email := "test@example.com"

	// Test Token Generation
	tokenString, err := GenerateToken(userID, email, secret)
	if err != nil {
		t.Fatalf("Expected no error generating token, got: %v", err)
	}
	if tokenString == "" {
		t.Fatal("Expected a token string, got empty string")
	}

	// Test Token Validation
	claims, err := ValidateToken(tokenString, secret)
	if err != nil {
		t.Fatalf("Expected no error validating token, got: %v", err)
	}
	if claims == nil {
		t.Fatal("Expected claims to be returned, got nil")
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
	}
	if claims.Email != email {
		t.Errorf("Expected Email %s, got %s", email, claims.Email)
	}

	// Test Validation with wrong secret
	_, err = ValidateToken(tokenString, "wrong-secret")
	if err == nil {
		t.Error("Expected error when validating with wrong secret, got nil")
	}
}

func TestExpiredToken(t *testing.T) {
	secret := "test-secret-key"

	// Create a token that expires immediately
	claims := &JWTClaims{
		UserID: "user123",
		Email:  "test@test.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(secret))

	_, err := ValidateToken(tokenString, secret)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
}
