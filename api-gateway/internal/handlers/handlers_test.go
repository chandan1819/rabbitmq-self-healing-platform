package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api-gateway/internal/auth"
	"api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestRouter() (*gin.Engine, *auth.AuthMiddleware) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	authMiddleware := auth.NewAuthMiddleware("test-secret-key")
	
	// Initialize handlers
	authHandler := NewAuthHandler(authMiddleware)
	metricsHandler := NewMetricsHandler()
	anomaliesHandler := NewAnomaliesHandler()
	actionsHandler := NewActionsHandler()

	// Setup routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", authMiddleware.Authenticate(), authHandler.GetProfile)
			auth.POST("/refresh", authMiddleware.Authenticate(), authHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(authMiddleware.Authenticate())
		{
			metrics := protected.Group("/metrics")
			{
				metrics.GET("", metricsHandler.GetMetrics)
			}

			cluster := protected.Group("/cluster")
			{
				cluster.GET("/health", metricsHandler.GetClusterHealth)
			}

			anomalies := protected.Group("/anomalies")
			{
				anomalies.GET("", anomaliesHandler.GetAnomalies)
				anomalies.GET("/:id", anomaliesHandler.GetAnomalyByID)
				anomalies.GET("/stats", anomaliesHandler.GetAnomalyStats)
			}

			actions := protected.Group("/actions")
			{
				actions.GET("", actionsHandler.GetActions)
				actions.GET("/:id", actionsHandler.GetActionByID)
				actions.GET("/stats", actionsHandler.GetActionStats)
				actions.POST("/trigger", 
					authMiddleware.RequireRole("operator"), 
					actionsHandler.TriggerAction)
			}
		}
	}

	return router, authMiddleware
}

func getTestToken(authMiddleware *auth.AuthMiddleware) string {
	token, _, _ := authMiddleware.GenerateToken("user_001", "admin", []string{"admin"})
	return token
}

func TestAuthLogin(t *testing.T) {
	router, _ := setupTestRouter()

	tests := []struct {
		name           string
		requestBody    types.LoginRequest
		expectedStatus int
		expectSuccess  bool
	}{
		{
			name: "Valid admin login",
			requestBody: types.LoginRequest{
				Username: "admin",
				Password: "admin123",
			},
			expectedStatus: http.StatusOK,
			expectSuccess:  true,
		},
		{
			name: "Valid operator login",
			requestBody: types.LoginRequest{
				Username: "operator",
				Password: "operator123",
			},
			expectedStatus: http.StatusOK,
			expectSuccess:  true,
		},
		{
			name: "Invalid credentials",
			requestBody: types.LoginRequest{
				Username: "admin",
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
			expectSuccess:  false,
		},
		{
			name: "Missing username",
			requestBody: types.LoginRequest{
				Password: "admin123",
			},
			expectedStatus: http.StatusBadRequest,
			expectSuccess:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response types.APIResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			assert.Equal(t, tt.expectSuccess, response.Success)

			if tt.expectSuccess {
				assert.NotNil(t, response.Data)
				// Verify token is present in response
				data, ok := response.Data.(map[string]interface{})
				require.True(t, ok)
				assert.NotEmpty(t, data["token"])
			}
		})
	}
}

func TestAuthProfile(t *testing.T) {
	router, authMiddleware := setupTestRouter()
	token := getTestToken(authMiddleware)

	tests := []struct {
		name           string
		token          string
		expectedStatus int
		expectSuccess  bool
	}{
		{
			name:           "Valid token",
			token:          "Bearer " + token,
			expectedStatus: http.StatusOK,
			expectSuccess:  true,
		},
		{
			name:           "Missing token",
			token:          "",
			expectedStatus: http.StatusUnauthorized,
			expectSuccess:  false,
		},
		{
			name:           "Invalid token",
			token:          "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
			expectSuccess:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/api/v1/auth/profile", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response types.APIResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			assert.Equal(t, tt.expectSuccess, response.Success)
		})
	}
}

func TestMetricsEndpoints(t *testing.T) {
	router, authMiddleware := setupTestRouter()
	token := getTestToken(authMiddleware)

	tests := []struct {
		name           string
		endpoint       string
		queryParams    string
		expectedStatus int
	}{
		{
			name:           "Get metrics without filters",
			endpoint:       "/api/v1/metrics",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get metrics with node filter",
			endpoint:       "/api/v1/metrics",
			queryParams:    "?node_id=rabbit@node1",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get metrics with pagination",
			endpoint:       "/api/v1/metrics",
			queryParams:    "?page=1&page_size=10",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get metrics with time range",
			endpoint:       "/api/v1/metrics",
			queryParams:    "?start_time=" + time.Now().Add(-1*time.Hour).Format(time.RFC3339),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get cluster health",
			endpoint:       "/api/v1/cluster/health",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := tt.endpoint + tt.queryParams
			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
		})
	}
}

func TestAnomaliesEndpoints(t *testing.T) {
	router, authMiddleware := setupTestRouter()
	token := getTestToken(authMiddleware)

	tests := []struct {
		name           string
		endpoint       string
		queryParams    string
		expectedStatus int
	}{
		{
			name:           "Get anomalies",
			endpoint:       "/api/v1/anomalies",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get anomalies with severity filter",
			endpoint:       "/api/v1/anomalies",
			queryParams:    "?severity=high",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get anomaly by ID",
			endpoint:       "/api/v1/anomalies/test-id",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get anomaly stats",
			endpoint:       "/api/v1/anomalies/stats",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get anomaly stats with period",
			endpoint:       "/api/v1/anomalies/stats",
			queryParams:    "?period=7d",
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := tt.endpoint + tt.queryParams
			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response types.APIResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			assert.True(t, response.Success)
		})
	}
}

func TestActionsEndpoints(t *testing.T) {
	router, authMiddleware := setupTestRouter()
	token := getTestToken(authMiddleware)

	tests := []struct {
		name           string
		endpoint       string
		method         string
		queryParams    string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name:           "Get actions",
			endpoint:       "/api/v1/actions",
			method:         "GET",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get actions with filters",
			endpoint:       "/api/v1/actions",
			method:         "GET",
			queryParams:    "?action_type=node_restart&status=completed",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get action by ID",
			endpoint:       "/api/v1/actions/test-id",
			method:         "GET",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Get action stats",
			endpoint:       "/api/v1/actions/stats",
			method:         "GET",
			expectedStatus: http.StatusOK,
		},
		{
			name:     "Trigger action",
			endpoint: "/api/v1/actions/trigger",
			method:   "POST",
			requestBody: TriggerActionRequest{
				ActionType:       "queue_rebalance",
				TargetComponents: []string{"rabbit@node1"},
				Parameters: map[string]interface{}{
					"timeout": "5m",
				},
			},
			expectedStatus: http.StatusAccepted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := tt.endpoint + tt.queryParams
			
			var req *http.Request
			if tt.requestBody != nil {
				body, _ := json.Marshal(tt.requestBody)
				req, _ = http.NewRequest(tt.method, url, bytes.NewBuffer(body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req, _ = http.NewRequest(tt.method, url, nil)
			}
			
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response types.APIResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			assert.True(t, response.Success)
		})
	}
}

func TestUnauthorizedAccess(t *testing.T) {
	router, _ := setupTestRouter()

	protectedEndpoints := []string{
		"/api/v1/metrics",
		"/api/v1/cluster/health",
		"/api/v1/anomalies",
		"/api/v1/actions",
	}

	for _, endpoint := range protectedEndpoints {
		t.Run("Unauthorized access to "+endpoint, func(t *testing.T) {
			req, _ := http.NewRequest("GET", endpoint, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusUnauthorized, w.Code)
		})
	}
}

func TestInvalidTimeFormats(t *testing.T) {
	router, authMiddleware := setupTestRouter()
	token := getTestToken(authMiddleware)

	tests := []struct {
		name     string
		endpoint string
		params   string
	}{
		{
			name:     "Invalid start_time format in metrics",
			endpoint: "/api/v1/metrics",
			params:   "?start_time=invalid-time",
		},
		{
			name:     "Invalid end_time format in anomalies",
			endpoint: "/api/v1/anomalies",
			params:   "?end_time=not-a-time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.endpoint+tt.params, nil)
			req.Header.Set("Authorization", "Bearer "+token)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var response types.APIResponse
			err := json.Unmarshal(w.Body.Bytes(), &response)
			require.NoError(t, err)
			assert.False(t, response.Success)
			assert.Contains(t, response.Error, "Invalid")
		})
	}
}