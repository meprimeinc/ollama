package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ollama/ollama/envconfig"
)

// apiKeyAuthMiddleware validates API keys from the Authorization header
func apiKeyAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip auth if not enabled
		if !envconfig.UseAuth() {
			c.Next()
			return
		}

		// Get configured API keys
		apiKeysStr := envconfig.APIKeys()
		if apiKeysStr == "" {
			// If auth is enabled but no keys configured, deny all requests
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required but no API keys configured",
			})
			return
		}

		// Parse comma-separated API keys
		validKeys := make(map[string]bool)
		for _, key := range strings.Split(apiKeysStr, ",") {
			key = strings.TrimSpace(key)
			if key != "" {
				validKeys[key] = true
			}
		}

		if len(validKeys) == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required but no valid API keys configured",
			})
			return
		}

		// Extract API key from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header required",
			})
			return
		}

		// Support both "Bearer <key>" and "<key>" formats
		var providedKey string
		if strings.HasPrefix(authHeader, "Bearer ") {
			providedKey = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			providedKey = authHeader
		}

		providedKey = strings.TrimSpace(providedKey)
		if providedKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
			})
			return
		}

		// Validate the provided key
		if !validKeys[providedKey] {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
			})
			return
		}

		c.Next()
	}
}

// isVersionEndpoint checks if the request path is for the version endpoint
func isVersionEndpoint(path string) bool {
	return path == "/api/version" || path == "/api/version/"
}

// conditionalAuthMiddleware applies auth middleware conditionally
func conditionalAuthMiddleware() gin.HandlerFunc {
	authMiddleware := apiKeyAuthMiddleware()

	return func(c *gin.Context) {
		// Skip auth for version endpoint
		if isVersionEndpoint(c.Request.URL.Path) {
			c.Next()
			return
		}

		// Apply auth middleware for all other endpoints
		authMiddleware(c)
	}
}