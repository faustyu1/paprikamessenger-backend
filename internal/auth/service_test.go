package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ---- Init ----

func TestInitPanicsOnEmptySecret(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on empty secret, got none")
		}
	}()
	Init("")
}

func TestInitSetsSecret(t *testing.T) {
	Init("test-secret-key")
	if secretKey == nil {
		t.Error("secretKey should not be nil after Init")
	}
}

// ---- generateToken / ValidateToken ----

func TestGenerateAndValidateToken(t *testing.T) {
	Init("test-secret")

	tokenStr, err := generateToken(42, "testuser")
	if err != nil {
		t.Fatalf("generateToken: %v", err)
	}

	claims, err := ValidateToken(tokenStr)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}

	id, ok := claims["id"].(float64)
	if !ok || uint(id) != 42 {
		t.Errorf("expected id=42, got %v", claims["id"])
	}

	username, ok := claims["username"].(string)
	if !ok || username != "testuser" {
		t.Errorf("expected username=testuser, got %v", claims["username"])
	}
}

func TestValidateTokenExpired(t *testing.T) {
	Init("test-secret")

	claims := jwt.MapClaims{
		"id":       float64(1),
		"username": "user",
		"exp":      time.Now().Add(-time.Hour).Unix(), // expired
		"iat":      time.Now().Add(-2 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString(secretKey)

	_, err := ValidateToken(tokenStr)
	if err == nil {
		t.Error("expected error for expired token")
	}
}

func TestValidateTokenWrongSignature(t *testing.T) {
	Init("correct-secret")

	// Sign with a different secret
	claims := jwt.MapClaims{
		"id":       float64(1),
		"username": "user",
		"exp":      time.Now().Add(time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, _ := token.SignedString([]byte("wrong-secret"))

	_, err := ValidateToken(tokenStr)
	if err == nil {
		t.Error("expected error for wrong signature")
	}
}

func TestValidateTokenGarbage(t *testing.T) {
	Init("secret")
	_, err := ValidateToken("not.a.valid.jwt")
	if err == nil {
		t.Error("expected error for garbage token")
	}
}

func TestValidateTokenWrongAlgorithm(t *testing.T) {
	Init("test-secret")

	// Test with a "none" algorithm token (alg=none attack)
	_, err := ValidateToken("eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJpZCI6MX0.")
	if err == nil {
		t.Error("expected error for 'none' algorithm token")
	}
}

func TestTokenContainsExpiry(t *testing.T) {
	Init("secret")
	tokenStr, err := generateToken(1, "user")
	if err != nil {
		t.Fatal(err)
	}

	claims, err := ValidateToken(tokenStr)
	if err != nil {
		t.Fatal(err)
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatal("exp claim missing or wrong type")
	}

	expTime := time.Unix(int64(exp), 0)
	if expTime.Before(time.Now()) {
		t.Error("token should not be expired immediately after creation")
	}
	// Should expire ~24h from now
	if expTime.Before(time.Now().Add(23 * time.Hour)) {
		t.Error("token expiry is shorter than expected (should be ~24h)")
	}
}
