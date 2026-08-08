package auth

import (
	"testing"
	"time"
)

func TestCreateAccessToken(t *testing.T) {
	JWTSecret = "test-secret-key"

	token, err := CreateAccessToken("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("Failed to create access token: %v", err)
	}

	if token == "" {
		t.Error("Expected non-empty token")
	}
}

func TestDecodeTokenHS256(t *testing.T) {
	JWTSecret = "test-secret-key"

	token, err := CreateAccessToken("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("Failed to create access token: %v", err)
	}

	claims, err := DecodeTokenHS256(token)
	if err != nil {
		t.Fatalf("Failed to decode token: %v", err)
	}

	if claims.Sub != "user-123" {
		t.Errorf("Expected sub 'user-123', got '%s'", claims.Sub)
	}

	if claims.Email != "test@example.com" {
		t.Errorf("Expected email 'test@example.com', got '%s'", claims.Email)
	}

	if claims.Aud != "authenticated" {
		t.Errorf("Expected aud 'authenticated', got '%s'", claims.Aud)
	}

	if claims.Role != "authenticated" {
		t.Errorf("Expected role 'authenticated', got '%s'", claims.Role)
	}

	if claims.Exp <= time.Now().Unix() {
		t.Error("Expected token to not be expired")
	}
}

func TestDecodeTokenHS256_InvalidToken(t *testing.T) {
	JWTSecret = "test-secret-key"

	_, err := DecodeTokenHS256("invalid-token")
	if err == nil {
		t.Error("Expected error for invalid token")
	}
}

func TestDecodeTokenHS256_WrongSecret(t *testing.T) {
	JWTSecret = "test-secret-key"
	token, _ := CreateAccessToken("user-123", "test@example.com")

	JWTSecret = "wrong-secret"
	_, err := DecodeTokenHS256(token)
	if err == nil {
		t.Error("Expected error when decoding with wrong secret")
	}
}
