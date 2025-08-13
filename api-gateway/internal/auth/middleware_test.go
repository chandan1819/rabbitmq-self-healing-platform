package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthMiddleware_GenerateToken(t *testing.T) {
	middleware := NewAuthMiddleware("test-secret")
	
	userID := "user123"
	username := "testuser"
	roles := []string{"admin", "operator"}

	token, expiresAt, err := middleware.GenerateToken(userID, username, roles)
	
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.True(t, expiresAt.After(time.Now()))

	// Verify token can be parsed
	claims := &JWTClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte("test-secret"), nil
	})

	require.NoError(t, err)
	assert.True(t, parsedToken.Valid)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, username, claims.Username)
	assert.Equal(t, roles, claims.Roles)
}

func TestAuthMiddleware_Authenticate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	middleware := NewAuthMiddleware("test-secret")

	// Generate a valid token
	token, _, err := middleware.GenerateToken("user123", "testuser", []string{"admin"})
	require.NoError(t, err)

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectNext     bool
	}{
		{
			name:           "Valid token",
			authHeader:     "Bearer " + token,
			expectedStatus: http.StatusOK,
			expectNext:     true,
		},
		{
			name:           "Missing authorization header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "Invalid token format",
			authHeader:     "InvalidFormat " + token,
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "Invalid token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "Missing Bearer prefix",
			authHeader:     token,
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			nextCalled := false

			router.Use(middleware.Authenticate())
			router.GET("/test", func(c *gin.Context) {
				nextCalled = true
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, tt.expectNext, nextCalled)
		})
	}
}

func TestAuthMiddleware_RequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	middleware := NewAuthMiddleware("test-secret")

	tests := []struct {
		name           string
		userRoles      []string
		requiredRole   string
		expectedStatus int
		expectNext     bool
	}{
		{
			name:           "User has required role",
			userRoles:      []string{"operator", "viewer"},
			requiredRole:   "operator",
			expectedStatus: http.StatusOK,
			expectNext:     true,
		},
		{
			name:           "User has admin role (should pass any requirement)",
			userRoles:      []string{"admin"},
			requiredRole:   "operator",
			expectedStatus: http.StatusOK,
			expectNext:     true,
		},
		{
			name:           "User doesn't have required role",
			userRoles:      []string{"viewer"},
			requiredRole:   "operator",
			expectedStatus: http.StatusForbidden,
			expectNext:     false,
		},
		{
			name:           "User has no roles",
			userRoles:      []string{},
			requiredRole:   "operator",
			expectedStatus: http.StatusForbidden,
			expectNext:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			nextCalled := false

			router.Use(func(c *gin.Context) {
				// Simulate authenticated user context
				c.Set("user_id", "user123")
				c.Set("username", "testuser")
				c.Set("roles", tt.userRoles)
				c.Next()
			})

			router.Use(middleware.RequireRole(tt.requiredRole))
			router.GET("/test", func(c *gin.Context) {
				nextCalled = true
				c.JSON(http.StatusOK, gin.H{"message": "success"})
			})

			req, _ := http.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, tt.expectNext, nextCalled)
		})
	}
}

func TestAuthMiddleware_RequireRole_NoRolesInContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	middleware := NewAuthMiddleware("test-secret")

	router := gin.New()
	router.Use(middleware.RequireRole("operator"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestAuthMiddleware_RequireRole_InvalidRolesFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	middleware := NewAuthMiddleware("test-secret")

	router := gin.New()
	router.Use(func(c *gin.Context) {
		// Set invalid roles format
		c.Set("roles", "invalid-format")
		c.Next()
	})
	router.Use(middleware.RequireRole("operator"))
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestAuthMiddleware_ExpiredToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	middleware := NewAuthMiddleware("test-secret")

	// Create an expired token
	claims := &JWTClaims{
		UserID:   "user123",
		Username: "testuser",
		Roles:    []string{"admin"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)), // Expired 1 hour ago
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			Issuer:    "rabbitmq-anomaly-detection",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("test-secret"))
	require.NoError(t, err)

	router := gin.New()
	router.Use(middleware.Authenticate())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	req, _ := http.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}