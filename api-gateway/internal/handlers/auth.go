package handlers

import (
	"net/http"

	"api-gateway/internal/auth"
	"api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication-related endpoints
type AuthHandler struct {
	authMiddleware *auth.AuthMiddleware
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authMiddleware *auth.AuthMiddleware) *AuthHandler {
	return &AuthHandler{
		authMiddleware: authMiddleware,
	}
}

// Login authenticates user and returns JWT token
// @Summary User login
// @Description Authenticate user credentials and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body types.LoginRequest true "Login credentials"
// @Success 200 {object} types.APIResponse
// @Failure 400 {object} types.APIResponse
// @Failure 401 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var request types.LoginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, types.APIResponse{
			Success: false,
			Error:   "Invalid request format: " + err.Error(),
		})
		return
	}

	// Mock user authentication (in real implementation, this would check against a database)
	user, authenticated := h.authenticateUser(request.Username, request.Password)
	if !authenticated {
		c.JSON(http.StatusUnauthorized, types.APIResponse{
			Success: false,
			Error:   "Invalid credentials",
		})
		return
	}

	// Generate JWT token
	token, expiresAt, err := h.authMiddleware.GenerateToken(user.ID, user.Username, user.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.APIResponse{
			Success: false,
			Error:   "Failed to generate token",
		})
		return
	}

	response := types.LoginResponse{
		Token:     token,
		ExpiresAt: expiresAt,
		User:      *user,
	}

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    response,
		Message: "Login successful",
	})
}

// GetProfile returns current user profile
// @Summary Get user profile
// @Description Get current authenticated user's profile information
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} types.APIResponse
// @Failure 401 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/auth/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, types.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	username, _ := c.Get("username")
	roles, _ := c.Get("roles")

	user := types.User{
		ID:       userID.(string),
		Username: username.(string),
		Email:    userID.(string) + "@example.com", // Mock email
		Roles:    roles.([]string),
	}

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    user,
	})
}

// RefreshToken refreshes the JWT token
// @Summary Refresh token
// @Description Refresh the current JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} types.APIResponse
// @Failure 401 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, types.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	username, _ := c.Get("username")
	roles, _ := c.Get("roles")

	// Generate new token
	token, expiresAt, err := h.authMiddleware.GenerateToken(
		userID.(string),
		username.(string),
		roles.([]string),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, types.APIResponse{
			Success: false,
			Error:   "Failed to generate token",
		})
		return
	}

	response := map[string]interface{}{
		"token":      token,
		"expires_at": expiresAt,
	}

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    response,
		Message: "Token refreshed successfully",
	})
}

// authenticateUser validates user credentials (mock implementation)
func (h *AuthHandler) authenticateUser(username, password string) (*types.User, bool) {
	// Mock users database
	users := map[string]struct {
		password string
		user     types.User
	}{
		"admin": {
			password: "admin123",
			user: types.User{
				ID:       "user_001",
				Username: "admin",
				Email:    "admin@example.com",
				Roles:    []string{"admin"},
			},
		},
		"operator": {
			password: "operator123",
			user: types.User{
				ID:       "user_002",
				Username: "operator",
				Email:    "operator@example.com",
				Roles:    []string{"operator"},
			},
		},
		"viewer": {
			password: "viewer123",
			user: types.User{
				ID:       "user_003",
				Username: "viewer",
				Email:    "viewer@example.com",
				Roles:    []string{"viewer"},
			},
		},
	}

	userData, exists := users[username]
	if !exists || userData.password != password {
		return nil, false
	}

	return &userData.user, true
}