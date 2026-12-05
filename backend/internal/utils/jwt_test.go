package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndValidateToken(t *testing.T) {
	secret := "test-secret-key-for-unit-tests"
	token, err := GenerateToken(42, "admin@school.com", "admin", secret, 24)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := ValidateToken(token, secret)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}
	if claims.UserID != 42 || claims.Email != "admin@school.com" || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestValidateToken_Errors(t *testing.T) {
	secret := "test-secret-key-for-unit-tests"
	token, err := GenerateToken(1, "user@school.com", "teacher", secret, 1)
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	if _, err := ValidateToken(token, "wrong-secret"); err == nil {
		t.Fatal("expected error for wrong secret")
	}
	if _, err := ValidateToken("", secret); err == nil {
		t.Fatal("expected error for empty token")
	}
	if _, err := ValidateToken(token+"tampered", secret); err == nil {
		t.Fatal("expected error for tampered token")
	}

	expiredClaims := Claims{
		UserID: 1,
		Email:  "user@school.com",
		Role:   "student",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}
	if _, err := ValidateToken(expiredToken, secret); err == nil {
		t.Fatal("expected error for expired token")
	}
}
