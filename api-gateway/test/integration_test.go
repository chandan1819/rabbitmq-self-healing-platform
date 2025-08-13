package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"api-gateway/internal/auth"
	"api-gateway/internal/handlers"
	"api-gateway/internal/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type IntegrationTestSuite struct {
	suite.Suite
	router *gin.Engine
	auth   *auth.AuthMiddleware
}

func (suite *IntegrationTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
	
	// Initialize router and middleware
	suite.router = gin.New()
	suite.auth = auth.NewAuthMiddleware("integration-test-secret")
	
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(suite.auth)
	metricsHandler := handlers.NewMetricsHandler()
	anomaliesHandler := handlers.NewAnomaliesHandler()
	actionsHandler := handlers.NewActionsHandler()

	// Setup routes
	v1 := suite.router.Group("/api/v1")
	{
		// Auth routes
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/profile", suite.auth.Authenticate(), authHandler.GetProfile)
			auth.POST("/refresh", suite.auth.Authenticate(), authHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("/")
		protected.Use(suite.auth.Authenticate())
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
					suite.auth.RequireRole("operator"), 
					actionsHandler.TriggerAction)
			}
		}
	}

	// Health check
	suite.router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "api-gateway",
			"version": "1.0.0",
		})
	})
}

func (suite *IntegrationTestSuite) getAuthToken(username, password string) string {
	loginRequest := types.LoginRequest{
		Username: username,
		Password: password,
	}
	
	body, _ := json.Marshal(loginRequest)
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	var response types.APIResponse
	json.Unmarshal(w.Body.Bytes(), &response)
	
	data, ok := response.Data.(map[string]interface{})
	if !ok {
		return ""
	}
	
	token, ok := data["token"].(string)
	if !ok {
		return ""
	}
	
	return token
}

func (suite *IntegrationTestSuite) TestHealthCheck() {
	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), "healthy", response["status"])
}

func (suite *IntegrationTestSuite) TestCompleteAuthFlow() {
	// Test login
	token := suite.getAuthToken("admin", "admin123")
	assert.NotEmpty(suite.T(), token)

	// Test profile access with token
	req, _ := http.NewRequest("GET", "/api/v1/auth/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response types.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)

	// Test token refresh
	req, _ = http.NewRequest("POST", "/api/v1/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)
}

func (suite *IntegrationTestSuite) TestMetricsWorkflow() {
	token := suite.getAuthToken("admin", "admin123")
	
	// Test metrics retrieval
	req, _ := http.NewRequest("GET", "/api/v1/metrics", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response types.PaginatedResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)
	assert.NotNil(suite.T(), response.Pagination)

	// Test metrics with filters
	req, _ = http.NewRequest("GET", "/api/v1/metrics?node_id=rabbit@node1&page_size=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)
	assert.Equal(suite.T(), 10, response.Pagination.PageSize)

	// Test cluster health
	req, _ = http.NewRequest("GET", "/api/v1/cluster/health", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var healthResponse types.APIResponse
	err = json.Unmarshal(w.Body.Bytes(), &healthResponse)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), healthResponse.Success)
}

func (suite *IntegrationTestSuite) TestAnomaliesWorkflow() {
	token := suite.getAuthToken("admin", "admin123")
	
	// Test anomalies list
	req, _ := http.NewRequest("GET", "/api/v1/anomalies", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response types.PaginatedResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)

	// Test anomaly by ID
	req, _ = http.NewRequest("GET", "/api/v1/anomalies/test-anomaly-id", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var anomalyResponse types.APIResponse
	err = json.Unmarshal(w.Body.Bytes(), &anomalyResponse)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), anomalyResponse.Success)

	// Test anomaly statistics
	req, _ = http.NewRequest("GET", "/api/v1/anomalies/stats?period=7d", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var statsResponse types.APIResponse
	err = json.Unmarshal(w.Body.Bytes(), &statsResponse)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), statsResponse.Success)
}

func (suite *IntegrationTestSuite) TestActionsWorkflow() {
	token := suite.getAuthToken("admin", "admin123")
	
	// Test actions list
	req, _ := http.NewRequest("GET", "/api/v1/actions", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response types.PaginatedResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)

	// Test action trigger (admin has operator permissions)
	triggerRequest := handlers.TriggerActionRequest{
		ActionType:       "queue_rebalance",
		TargetComponents: []string{"rabbit@node1"},
		Parameters: map[string]interface{}{
			"timeout": "5m",
		},
		Reason: "Integration test",
	}
	
	body, _ := json.Marshal(triggerRequest)
	req, _ = http.NewRequest("POST", "/api/v1/actions/trigger", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusAccepted, w.Code)
	
	var actionResponse types.APIResponse
	err = json.Unmarshal(w.Body.Bytes(), &actionResponse)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), actionResponse.Success)

	// Test action statistics
	req, _ = http.NewRequest("GET", "/api/v1/actions/stats", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var statsResponse types.APIResponse
	err = json.Unmarshal(w.Body.Bytes(), &statsResponse)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), statsResponse.Success)
}

func (suite *IntegrationTestSuite) TestRoleBasedAccess() {
	// Test viewer role (should not be able to trigger actions)
	viewerToken := suite.getAuthToken("viewer", "viewer123")
	
	triggerRequest := handlers.TriggerActionRequest{
		ActionType:       "queue_rebalance",
		TargetComponents: []string{"rabbit@node1"},
	}
	
	body, _ := json.Marshal(triggerRequest)
	req, _ := http.NewRequest("POST", "/api/v1/actions/trigger", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+viewerToken)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusForbidden, w.Code)

	// Test operator role (should be able to trigger actions)
	operatorToken := suite.getAuthToken("operator", "operator123")
	
	req, _ = http.NewRequest("POST", "/api/v1/actions/trigger", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+operatorToken)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusAccepted, w.Code)
}

func (suite *IntegrationTestSuite) TestErrorHandling() {
	token := suite.getAuthToken("admin", "admin123")
	
	// Test invalid time format
	req, _ := http.NewRequest("GET", "/api/v1/metrics?start_time=invalid-time", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	
	var response types.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.False(suite.T(), response.Success)
	assert.Contains(suite.T(), response.Error, "Invalid")

	// Test invalid action type
	triggerRequest := handlers.TriggerActionRequest{
		ActionType:       "invalid_action",
		TargetComponents: []string{"rabbit@node1"},
	}
	
	body, _ := json.Marshal(triggerRequest)
	req, _ = http.NewRequest("POST", "/api/v1/actions/trigger", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.False(suite.T(), response.Success)
}

func (suite *IntegrationTestSuite) TestPaginationAndFiltering() {
	token := suite.getAuthToken("admin", "admin123")
	
	// Test pagination
	req, _ := http.NewRequest("GET", "/api/v1/metrics?page=1&page_size=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	var response types.PaginatedResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)
	assert.Equal(suite.T(), 1, response.Pagination.Page)
	assert.Equal(suite.T(), 5, response.Pagination.PageSize)

	// Test filtering with time range
	startTime := time.Now().Add(-2 * time.Hour).Format(time.RFC3339)
	endTime := time.Now().Format(time.RFC3339)
	
	req, _ = http.NewRequest("GET", "/api/v1/anomalies?severity=high&start_time="+startTime+"&end_time="+endTime, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)
	
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), response.Success)
}

func TestIntegrationTestSuite(t *testing.T) {
	// Skip integration tests if running in CI without proper setup
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("Skipping integration tests")
	}
	
	suite.Run(t, new(IntegrationTestSuite))
}