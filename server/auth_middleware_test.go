package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(conditionalAuthMiddleware())
	
	// Test endpoints
	router.GET("/api/version", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"version": "test"})
	})
	router.POST("/api/generate", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "generate endpoint"})
	})
	router.GET("/api/tags", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "tags endpoint"})
	})
	
	return router
}

func TestAPIKeyAuthMiddleware_Disabled(t *testing.T) {
	// Ensure auth is disabled
	os.Setenv("OLLAMA_AUTH", "false")
	os.Unsetenv("OLLAMA_API_KEYS")
	defer os.Unsetenv("OLLAMA_AUTH")
	
	router := setupTestRouter()
	
	tests := []struct {
		name     string
		endpoint string
		method   string
	}{
		{"version endpoint", "/api/version", "GET"},
		{"generate endpoint", "/api/generate", "POST"},
		{"tags endpoint", "/api/tags", "GET"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.endpoint, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusOK, w.Code, "should allow access when auth is disabled")
		})
	}
}

func TestAPIKeyAuthMiddleware_VersionEndpointAlwaysAccessible(t *testing.T) {
	// Enable auth but version should still be accessible
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	// Test version endpoint without trailing slash
	req := httptest.NewRequest("GET", "/api/version", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code, "version endpoint should always be accessible")
}

func TestAPIKeyAuthMiddleware_NoKeysConfigured(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Unsetenv("OLLAMA_API_KEYS") // No keys configured
	defer os.Unsetenv("OLLAMA_AUTH")
	
	router := setupTestRouter()
	
	req := httptest.NewRequest("POST", "/api/generate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "authentication required but no API keys configured")
}

func TestAPIKeyAuthMiddleware_EmptyKeysConfigured(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "   ,  ,   ") // Only whitespace and commas
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	req := httptest.NewRequest("POST", "/api/generate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "authentication required but no valid API keys configured")
}

func TestAPIKeyAuthMiddleware_MissingAuthHeader(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	req := httptest.NewRequest("POST", "/api/generate", nil)
	// No Authorization header
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "authorization header required")
}

func TestAPIKeyAuthMiddleware_InvalidAuthHeaderFormats(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	tests := []struct {
		name       string
		authHeader string
		expectMsg  string
	}{
		{"empty string", "", "authorization header required"},
		{"only Bearer", "Bearer", "invalid API key"},
		{"Bearer with spaces only", "Bearer   ", "invalid authorization header format"},
		{"spaces only", "   ", "invalid authorization header format"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/generate", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectMsg)
		})
	}
}

func TestAPIKeyAuthMiddleware_InvalidAPIKey(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123,another-key-456")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	tests := []struct {
		name       string
		authHeader string
		errorMsg   string
	}{
		{"wrong key with Bearer", "Bearer wrong-key", "invalid API key"},
		{"wrong key without Bearer", "wrong-key", "invalid API key"},
		{"partial key", "test-key", "invalid API key"},
		{"empty key with Bearer", "Bearer ", "invalid authorization header format"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/generate", nil)
			req.Header.Set("Authorization", tt.authHeader)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusUnauthorized, w.Code)
			assert.Contains(t, w.Body.String(), tt.errorMsg)
		})
	}
}

func TestAPIKeyAuthMiddleware_ValidAPIKeys(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123, another-key-456 ,third-key-789")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	tests := []struct {
		name       string
		authHeader string
		endpoint   string
		method     string
	}{
		{"first key with Bearer", "Bearer test-key-123", "/api/generate", "POST"},
		{"second key with Bearer", "Bearer another-key-456", "/api/tags", "GET"},
		{"third key with Bearer", "Bearer third-key-789", "/api/generate", "POST"},
		{"first key without Bearer", "test-key-123", "/api/generate", "POST"},
		{"second key without Bearer", "another-key-456", "/api/tags", "GET"},
		{"key with extra spaces", "Bearer  test-key-123  ", "/api/generate", "POST"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.endpoint, nil)
			req.Header.Set("Authorization", tt.authHeader)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusOK, w.Code, "should allow access with valid API key")
		})
	}
}

func TestAPIKeyAuthMiddleware_MultipleEndpoints(t *testing.T) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "valid-key-123")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	endpoints := []struct {
		path   string
		method string
	}{
		{"/api/generate", "POST"},
		{"/api/tags", "GET"},
		{"/api/version", "GET"}, // Should work without auth
	}
	
	for _, endpoint := range endpoints {
		t.Run(endpoint.method+" "+endpoint.path, func(t *testing.T) {
			// Test without auth (should fail except for version)
			req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			if endpoint.path == "/api/version" {
				assert.Equal(t, http.StatusOK, w.Code, "version endpoint should work without auth")
			} else {
				assert.Equal(t, http.StatusUnauthorized, w.Code, "non-version endpoints should require auth")
			}
			
			// Test with valid auth (should always work)
			req = httptest.NewRequest(endpoint.method, endpoint.path, nil)
			req.Header.Set("Authorization", "Bearer valid-key-123")
			w = httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, http.StatusOK, w.Code, "should work with valid auth")
		})
	}
}

func TestIsVersionEndpoint(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"/api/version", true},
		{"/api/version/", true},
		{"/api/versions", false},
		{"/api/generate", false},
		{"/api/tags", false},
		{"/version", false},
		{"", false},
		{"/api/version/extra", false},
	}
	
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := isVersionEndpoint(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestAPIKeyAuthMiddleware_IntegrationWithOtherMiddleware(t *testing.T) {
	// Test that auth middleware works well with other middleware
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	// Add a custom middleware that sets a header
	router.Use(func(c *gin.Context) {
		c.Header("X-Custom-Header", "custom-value")
		c.Next()
	})
	
	// Add auth middleware
	router.Use(conditionalAuthMiddleware())
	
	router.GET("/api/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})
	
	// Test with valid auth
	req := httptest.NewRequest("GET", "/api/test", nil)
	req.Header.Set("Authorization", "Bearer test-key")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "custom-value", w.Header().Get("X-Custom-Header"))
	
	// Test with invalid auth - custom header will still be set because it runs before auth
	req = httptest.NewRequest("GET", "/api/test", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	// The custom header will be set because middleware runs before auth middleware
	assert.Equal(t, "custom-value", w.Header().Get("X-Custom-Header"))
}

// Benchmark tests
func BenchmarkAPIKeyAuthMiddleware_Disabled(b *testing.B) {
	os.Setenv("OLLAMA_AUTH", "false")
	defer os.Unsetenv("OLLAMA_AUTH")
	
	router := setupTestRouter()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/generate", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkAPIKeyAuthMiddleware_ValidKey(b *testing.B) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123,another-key,third-key")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/generate", nil)
		req.Header.Set("Authorization", "Bearer test-key-123")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}

func BenchmarkAPIKeyAuthMiddleware_InvalidKey(b *testing.B) {
	os.Setenv("OLLAMA_AUTH", "true")
	os.Setenv("OLLAMA_API_KEYS", "test-key-123,another-key,third-key")
	defer func() {
		os.Unsetenv("OLLAMA_AUTH")
		os.Unsetenv("OLLAMA_API_KEYS")
	}()
	
	router := setupTestRouter()
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/generate", nil)
		req.Header.Set("Authorization", "Bearer invalid-key")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
	}
}