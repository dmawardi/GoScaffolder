package auth_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/silly/testProject/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateJWT(t *testing.T) {
	tests := []struct {
		name    string
		userID  int
		email   string
		role    string
		wantErr bool
	}{
		{
			name:    "ValidToken",
			userID:  1,
			email:   "user@example.com",
			role:    "admin",
			wantErr: false,
		},
		{
			name:    "DifferentUserID",
			userID:  42,
			email:   "test@example.com",
			role:    "editor",
			wantErr: false,
		},
		{
			name:    "EmptyEmail",
			userID:  1,
			email:   "",
			role:    "viewer",
			wantErr: false,
		},
		{
			name:    "EmptyRole",
			userID:  1,
			email:   "user@example.com",
			role:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenString, err := auth.GenerateJWT(tt.userID, tt.email, tt.role)

			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateJWT() error = %v; wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil {
				return
			}

			// Verify token is not empty
			if tokenString == "" {
				t.Error("GenerateJWT() returned empty token string")
			}

			// Parse and validate the token
			claims := &auth.AuthToken{}
			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				return auth.JWTKey, nil
			})

			if err != nil {
				t.Errorf("Failed to parse generated token: %v", err)
				return
			}

			if !token.Valid {
				t.Error("Generated token is invalid")
			}

			// Verify claims
			if claims.UserID != fmt.Sprint(tt.userID) {
				t.Errorf("UserID mismatch: got %v, want %v", claims.UserID, tt.userID)
			}
			if claims.Email != tt.email {
				t.Errorf("Email mismatch: got %v, want %v", claims.Email, tt.email)
			}
			if claims.Role != tt.role {
				t.Errorf("Role mismatch: got %v, want %v", claims.Role, tt.role)
			}

			// Verify expiration time is approximately 12 hours from now
			if claims.ExpiresAt == nil {
				t.Error("ExpiresAt claim is nil")
				return
			}

			expirationDiff := time.Until(claims.ExpiresAt.Time)
			expectedDuration := 12 * time.Hour

			// Allow 1 second tolerance
			if expirationDiff < expectedDuration-time.Second || expirationDiff > expectedDuration+time.Second {
				t.Errorf("Expiration time mismatch: got %v, want approximately %v", expirationDiff, expectedDuration)
			}
		})
	}
}

func TestGenerateJWT_TokenCanBeParsed(t *testing.T) {
	tokenString, err := auth.GenerateJWT(123, "test@example.com", "admin")
	if err != nil {
		t.Fatalf("GenerateJWT() returned unexpected error: %v", err)
	}

	claims := &auth.AuthToken{}
	_, err = jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return auth.JWTKey, nil
	})

	if err != nil {
		t.Errorf("Failed to parse token: %v", err)
	}
}

func TestGenerateJWT_DifferentTokensPerCall(t *testing.T) {
	token1, err1 := auth.GenerateJWT(1, "user@example.com", "admin")
	time.Sleep(1 * time.Second)
	token2, err2 := auth.GenerateJWT(1, "user@example.com", "admin")

	if err1 != nil || err2 != nil {
		t.Fatalf("GenerateJWT() returned unexpected error")
	}

	if token1 == token2 {
		t.Error("GenerateJWT() should generate different tokens on each call due to timestamp differences")
	}
}
