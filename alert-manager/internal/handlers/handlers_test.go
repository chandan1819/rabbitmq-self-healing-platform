package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/manager"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

func setupTestHandler() *AlertHandler {
	config := types.NotificationConfig{}
	escalationRules := []types.EscalationRule{}
	alertManager := manager.NewAlertManager(config, escalationRules)
	return NewAlertHandler(alertManager)
}

func TestAlertHandler_HealthCheck(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("GET", "/health", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	handler.HealthCheck(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "healthy", response["status"])
	assert.Equal(t, "alert-manager", response["service"])
}

func TestAlertHandler_CreateAlertFromAnomaly(t *testing.T) {
	handler := setupTestHandler()
	
	anomaly := models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1"},
		Timestamp:          time.Now(),
	}
	
	body, err := json.Marshal(anomaly)
	require.NoError(t, err)
	
	req, err := http.NewRequest("POST", "/alerts", bytes.NewBuffer(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.CreateAlertFromAnomaly(rr, req)
	
	assert.Equal(t, http.StatusCreated, rr.Code)
	
	var alert types.Alert
	err = json.Unmarshal(rr.Body.Bytes(), &alert)
	require.NoError(t, err)
	
	assert.NotEmpty(t, alert.ID)
	assert.Equal(t, types.PriorityHigh, alert.Priority)
	assert.Equal(t, anomaly.ID, alert.Anomaly.ID)
}

func TestAlertHandler_CreateAlertFromAnomaly_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("POST", "/alerts", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.CreateAlertFromAnomaly(rr, req)
	
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Invalid request body")
}

func TestAlertHandler_GetAlert(t *testing.T) {
	handler := setupTestHandler()
	
	// First create an alert
	anomaly := &models.Anomaly{
		ID:          "anom_001",
		AnomalyType: "test_anomaly",
		Severity:    "medium",
		Timestamp:   time.Now(),
	}
	
	alert, err := handler.alertManager.CreateAlert(anomaly)
	require.NoError(t, err)
	
	// Now retrieve it
	req, err := http.NewRequest("GET", "/alerts/"+alert.ID, nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	router := mux.NewRouter()
	router.HandleFunc("/alerts/{id}", handler.GetAlert).Methods("GET")
	router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var retrievedAlert types.Alert
	err = json.Unmarshal(rr.Body.Bytes(), &retrievedAlert)
	require.NoError(t, err)
	
	assert.Equal(t, alert.ID, retrievedAlert.ID)
	assert.Equal(t, alert.Title, retrievedAlert.Title)
}

func TestAlertHandler_GetAlert_NotFound(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("GET", "/alerts/nonexistent", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	router := mux.NewRouter()
	router.HandleFunc("/alerts/{id}", handler.GetAlert).Methods("GET")
	router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "Alert not found")
}

func TestAlertHandler_AcknowledgeAlert(t *testing.T) {
	handler := setupTestHandler()
	
	// Create an alert
	anomaly := &models.Anomaly{
		ID:          "anom_001",
		AnomalyType: "test_anomaly",
		Severity:    "medium",
		Timestamp:   time.Now(),
	}
	
	alert, err := handler.alertManager.CreateAlert(anomaly)
	require.NoError(t, err)
	
	// Acknowledge it
	req, err := http.NewRequest("POST", "/alerts/"+alert.ID+"/acknowledge", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	router := mux.NewRouter()
	router.HandleFunc("/alerts/{id}/acknowledge", handler.AcknowledgeAlert).Methods("POST")
	router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "acknowledged", response["status"])
	
	// Verify the alert status changed
	updatedAlert, err := handler.alertManager.GetAlert(alert.ID)
	require.NoError(t, err)
	assert.Equal(t, types.StatusAcknowledged, updatedAlert.Status)
}

func TestAlertHandler_ResolveAlert(t *testing.T) {
	handler := setupTestHandler()
	
	// Create an alert
	anomaly := &models.Anomaly{
		ID:          "anom_001",
		AnomalyType: "test_anomaly",
		Severity:    "medium",
		Timestamp:   time.Now(),
	}
	
	alert, err := handler.alertManager.CreateAlert(anomaly)
	require.NoError(t, err)
	
	// Resolve it
	req, err := http.NewRequest("POST", "/alerts/"+alert.ID+"/resolve", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	router := mux.NewRouter()
	router.HandleFunc("/alerts/{id}/resolve", handler.ResolveAlert).Methods("POST")
	router.ServeHTTP(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "resolved", response["status"])
	
	// Verify the alert status changed
	updatedAlert, err := handler.alertManager.GetAlert(alert.ID)
	require.NoError(t, err)
	assert.Equal(t, types.StatusResolved, updatedAlert.Status)
}

func TestAlertHandler_CreateManualAlert(t *testing.T) {
	handler := setupTestHandler()
	
	request := map[string]interface{}{
		"title":    "Test Manual Alert",
		"message":  "This is a test alert",
		"priority": "high",
		"metadata": map[string]interface{}{
			"source": "manual_test",
		},
	}
	
	body, err := json.Marshal(request)
	require.NoError(t, err)
	
	req, err := http.NewRequest("POST", "/alerts/manual", bytes.NewBuffer(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.CreateManualAlert(rr, req)
	
	assert.Equal(t, http.StatusCreated, rr.Code)
	
	var alert types.Alert
	err = json.Unmarshal(rr.Body.Bytes(), &alert)
	require.NoError(t, err)
	
	assert.Equal(t, "Test Manual Alert", alert.Title)
	assert.Equal(t, "This is a test alert", alert.Message)
	assert.Equal(t, types.PriorityHigh, alert.Priority)
	assert.Equal(t, "manual_test", alert.Metadata["source"])
}

func TestAlertHandler_CreateManualAlert_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("POST", "/alerts/manual", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.CreateManualAlert(rr, req)
	
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Invalid request body")
}
func Te
stAlertHandler_GenerateRecommendations(t *testing.T) {
	handler := setupTestHandler()
	
	anomaly := models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1"},
		Timestamp:          time.Now(),
	}
	
	body, err := json.Marshal(anomaly)
	require.NoError(t, err)
	
	req, err := http.NewRequest("POST", "/recommendations", bytes.NewBuffer(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.GenerateRecommendations(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, anomaly.ID, response["anomaly_id"])
	assert.NotNil(t, response["recommendations"])
	assert.NotNil(t, response["generated_at"])
}

func TestAlertHandler_GenerateRecommendations_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("POST", "/recommendations", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.GenerateRecommendations(rr, req)
	
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Invalid request body")
}

func TestAlertHandler_GetRecommendationRules(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("GET", "/recommendations/rules", nil)
	require.NoError(t, err)
	
	rr := httptest.NewRecorder()
	handler.GetRecommendationRules(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]interface{}
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.NotNil(t, response["rules"])
	assert.NotNil(t, response["count"])
}

func TestAlertHandler_AddRecommendationRule(t *testing.T) {
	handler := setupTestHandler()
	
	rule := map[string]interface{}{
		"anomaly_type": "test_anomaly",
		"severity":     "medium",
		"action_type":  "investigation",
		"priority":     "medium",
		"risk_level":   "low",
		"expected_impact": "low",
		"template": map[string]interface{}{
			"title":       "Test Rule",
			"description": "Test rule description",
		},
	}
	
	body, err := json.Marshal(rule)
	require.NoError(t, err)
	
	req, err := http.NewRequest("POST", "/recommendations/rules", bytes.NewBuffer(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.AddRecommendationRule(rr, req)
	
	assert.Equal(t, http.StatusCreated, rr.Code)
	
	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "rule_added", response["status"])
}

func TestAlertHandler_AddRecommendationRule_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("POST", "/recommendations/rules", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.AddRecommendationRule(rr, req)
	
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Invalid request body")
}

func TestAlertHandler_UpdateRecommendationContext(t *testing.T) {
	handler := setupTestHandler()
	
	context := map[string]interface{}{
		"cluster_info": map[string]interface{}{
			"node_count":    5,
			"total_memory":  16384,
			"version":       "3.9.0",
		},
		"current_load": map[string]interface{}{
			"cpu_usage":    75.0,
			"memory_usage": 80.0,
		},
	}
	
	body, err := json.Marshal(context)
	require.NoError(t, err)
	
	req, err := http.NewRequest("PUT", "/recommendations/context", bytes.NewBuffer(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.UpdateRecommendationContext(rr, req)
	
	assert.Equal(t, http.StatusOK, rr.Code)
	
	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	require.NoError(t, err)
	
	assert.Equal(t, "context_updated", response["status"])
}

func TestAlertHandler_UpdateRecommendationContext_InvalidJSON(t *testing.T) {
	handler := setupTestHandler()
	
	req, err := http.NewRequest("PUT", "/recommendations/context", bytes.NewBufferString("invalid json"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	
	rr := httptest.NewRecorder()
	handler.UpdateRecommendationContext(rr, req)
	
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "Invalid request body")
}