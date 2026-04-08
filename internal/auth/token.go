package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Struct to represent the data stored in the JWT token
// Includes user ID, email, role, and standard JWT claims (like expiration time)
// Used in token generation and validation to encapsulate user information and token metadata
// Token is generated and passed to user upon successful login, and is validated on subsequent requests to ensure authenticity and authorization
type AuthToken struct {
	UserID string `json:"userID"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Generates a JSON web token based on user's details
func GenerateJWT(userID int, email, roleName string) (string, error) {
	// Build expiration time
	expirationTime := time.Now().Add(12 * time.Hour)

	// Build claims to be stored in token
	claims := &AuthToken{
		Email: email,
		// Convert ID to string
		UserID: fmt.Sprint(userID),
		Role:   roleName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	// Create new token using built claims and signing method
	authToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Decrypt token using key to generate string
	tokenString, err := authToken.SignedString(JWTKey)
	// If error
	if err != nil {
		return "", err
	}
	// else, return token string
	return tokenString, nil
}
