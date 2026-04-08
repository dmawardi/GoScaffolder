package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/silly/testProject/internal/common"
)

// Middleware to check whether user is authenticated
func AuthenticateJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Grab Http Method
		httpMethod := c.Request.Method
		// Determine associated action based on HTTP method
		action := ActionFromMethod(httpMethod)
		// Extract current URL being accessed
		object := common.ExtractBasePath(c.Request)

		// Validate the token
		tokenData, err := ValidateAndParseToken(c.Request)
		// If error detected
		if err != nil {
			// Abort request and return error message
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication Token not detected"})
			return
		}

		// Enforce RBAC policy and determine if user is authorized to perform action
		allowed := Authorize(tokenData.UserID, object, action)

		// If not allowed
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Not authorized to perform that action"})
			return
		}

		// Else, allow through
		c.Next()
	}
}

// Middleware to check whether user is authorized
func Authorize(userId, object, action string) bool {
	permissionCheck := false
	// Load Authorization policy from Database
	err := app.Auth.Enforcer.LoadPolicy()
	if err != nil {
		fmt.Println("Error loading RBAC policy in Authorization middleware: ", err)
		return false
	}

	// Enforce policy for user's role using their ID and explicit policy (permissions assigned by user's role)
	permissionCheck, err = app.Auth.Enforcer.Enforce(userId, object, action)
	if err != nil {
		fmt.Println("Error enforcing policy in Authorization middleware: ", err)
		return false
	}
	// Get roles for user
	roles, err := app.Auth.Enforcer.GetRolesForUser(userId)
	if err != nil {
		fmt.Println("Error getting roles for user in Authorization middleware: ", err)
	}
	fmt.Printf("User with ID %s (Role: %s) is accessing %s to %s. Allowed? %v\n", userId, roles, object, action, permissionCheck)

	// Return result of enforcement
	return permissionCheck
}

// Validates and parses signed token and checks if expired
func ValidateAndParseToken(r *http.Request) (tokenData *AuthToken, err error) {
	// Grab request header
	header := r.Header
	// Extract token string from Authorization header by removing prefix "Bearer "
	_, tokenString, _ := strings.Cut(header.Get("Authorization"), " ")

	// If token string is empty
	if tokenString == "" {
		// Check if found in cookie (Admin Panel SSR)
		cookie, err := r.Cookie("jwt_token")
		// If error found
		if err != nil {
			// And error is no cookie found
			if err == http.ErrNoCookie {
				// No token in the Authorization header and no cookie
				return nil, errors.New("Authentication Token not detected")
			}
			// Else, return other error
			return nil, err
		}
		// Else, set token string from found cookie
		tokenString = cookie.Value
	}

	// Parse token string and claims. Filter through auth token
	token, err := jwt.ParseWithClaims(
		tokenString,
		&AuthToken{},
		func(token *jwt.Token) (interface{}, error) {
			return []byte(JWTKey), nil
		},
	)
	if err != nil {
		return &AuthToken{}, err
	}

	// Extract claims from parsed tocken
	claims, ok := token.Claims.(*AuthToken)
	// If failed
	if !ok {
		err = errors.New("couldn't parse claims")
		return &AuthToken{}, err
	}

	// Token expiry check
	// Generate the current time in numeric date format
	currentTime := jwt.NewNumericDate(time.Now())
	// Check if expired
	if claims.RegisteredClaims.ExpiresAt != nil && claims.RegisteredClaims.ExpiresAt.Before(currentTime.Time) {
		err = errors.New("token expired")
		return &AuthToken{}, err
	}
	// else return claims
	return claims, nil
}
