package auth_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/silly/testProject/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

func TestValidateAndParseToken_ValidTokenInHeader(t *testing.T) {
	// Generate a valid token
	tokenString, err := auth.GenerateJWT(123, "test@example.com", "admin")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	claims, err := auth.ValidateAndParseToken(req)
	if err != nil {
		t.Fatalf("ValidateAndParseToken() error = %v; want nil", err)
	}

	if claims.Email != "test@example.com" {
		t.Errorf("Email = %q; want %q", claims.Email, "test@example.com")
	}
}

func TestValidateAndParseToken_ValidTokenInCookie(t *testing.T) {
	tokenString, err := auth.GenerateJWT(456, "cookie@example.com", "editor")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest("GET", "/admin/users", nil)
	req.AddCookie(&http.Cookie{Name: "jwt_token", Value: tokenString})

	claims, err := auth.ValidateAndParseToken(req)
	if err != nil {
		t.Fatalf("ValidateAndParseToken() error = %v; want nil", err)
	}

	if claims.Email != "cookie@example.com" {
		t.Errorf("Email = %q; want %q", claims.Email, "cookie@example.com")
	}
}

func TestValidateAndParseToken_NoToken(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/users", nil)

	_, err := auth.ValidateAndParseToken(req)
	if err == nil {
		t.Fatal("ValidateAndParseToken() error = nil; want error")
	}

	if err.Error() != "Authentication Token not detected" {
		t.Errorf("error = %q; want %q", err.Error(), "Authentication Token not detected")
	}
}

func TestValidateAndParseToken_InvalidToken(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/users", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")

	_, err := auth.ValidateAndParseToken(req)
	if err == nil {
		t.Fatal("ValidateAndParseToken() error = nil; want error")
	}

	// jwt error text varies by version; assert semantic meaning instead
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "malformed") && !strings.Contains(msg, "parse") {
		t.Errorf("error = %q; want parse/malformed token error", err.Error())
	}
}

func TestValidateAndParseToken_ExpiredToken(t *testing.T) {
	// Create an expired token
	claims := &auth.AuthToken{
		Email:  "expired@example.com",
		UserID: "789",
		Role:   "viewer",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(auth.JWTKey)
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/users", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	_, err = auth.ValidateAndParseToken(req)
	if err == nil {
		t.Fatal("ValidateAndParseToken() error = nil; want error")
	}

	if err.Error() != "token has invalid claims: token is expired" {
		t.Errorf("error = %q; want %q", err.Error(), "token has invalid claims: token is expired")
	}
}
