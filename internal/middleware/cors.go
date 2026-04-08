package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Middleware that adds CORS headers to every response
func CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set headers to allow cross-origin requests.
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*") // Replace "*" with allowed origins.
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests (OPTIONS method).
		if c.Request.Method == http.MethodOptions {
			c.Writer.WriteHeader(http.StatusNoContent)
			return
		}

		// Call the next handler.
		c.Next()
	}
}
