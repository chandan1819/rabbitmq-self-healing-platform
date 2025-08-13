package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/manager"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/recommendation"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// AlertHandler handles HTTP requests for alert management
type AlertHandler struct {
	alertManager *manager.AlertManager
}

// NewAlertHandler creates a new alert handler
func NewAlertHandler(alertManager *manager.AlertManager) *AlertHandler {
	return &AlertHandler{
		alertManager: alertManager,
	}
}

// CreateAlertFromAnomaly creates an alert from an anomaly
func (h *AlertHandler) CreateAlertFromAnomaly(w http.ResponseWriter, r *http.Request) {
	var anomaly models.Anomaly
	if err := json.NewDecoder(r.Body).Decode(&anomaly); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	alert, err := h.alertManager.CreateAlert(&anomaly)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create alert: %v", err), http.StatusInternalServerError)
		return
	}

	// Send the alert
	if err := h.alertManager.SendAlert(alert.ID); err != nil {
		// Log error but don't fail the request - alert was created successfully
		fmt.Printf("Warning: Failed to send alert %s: %v\n", alert.ID, err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(alert)
}

// GenerateRecommendations generates recommendations for an anomaly
func (h *AlertHandler) GenerateRecommendations(w http.ResponseWriter, r *http.Request) {
	var anomaly models.Anomaly
	if err := json.NewDecoder(r.Body).Decode(&anomaly); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	recommendations, err := h.alertManager.GenerateRecommendations(&anomaly)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate recommendations: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"anomaly_id":      anomaly.ID,
		"recommendations": recommendations,
		"generated_at":    time.Now(),
	})
}

// GetRecommendationRules returns the current recommendation rules
func (h *AlertHandler) GetRecommendationRules(w http.ResponseWriter, r *http.Request) {
	rules := h.alertManager.GetRecommendationRules()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rules": rules,
		"count": len(rules),
	})
}

// AddRecommendationRule adds a new recommendation rule
func (h *AlertHandler) AddRecommendationRule(w http.ResponseWriter, r *http.Request) {
	var rule recommendation.RecommendationRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	h.alertManager.AddRecommendationRule(rule)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "rule_added"})
}

// UpdateRecommendationContext updates the recommendation engine context
func (h *AlertHandler) UpdateRecommendationContext(w http.ResponseWriter, r *http.Request) {
	var context recommendation.RecommendationContext
	if err := json.NewDecoder(r.Body).Decode(&context); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	h.alertManager.UpdateRecommendationContext(context)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "context_updated"})
}

// GetAlert retrieves an alert by ID
func (h *AlertHandler) GetAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertID := vars["id"]

	alert, err := h.alertManager.GetAlert(alertID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Alert not found: %v", err), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alert)
}

// AcknowledgeAlert acknowledges an alert
func (h *AlertHandler) AcknowledgeAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertID := vars["id"]

	if err := h.alertManager.AcknowledgeAlert(alertID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to acknowledge alert: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "acknowledged"})
}

// ResolveAlert resolves an alert
func (h *AlertHandler) ResolveAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertID := vars["id"]

	if err := h.alertManager.ResolveAlert(alertID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to resolve alert: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "resolved"})
}

// SendAlert manually sends an alert
func (h *AlertHandler) SendAlert(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	alertID := vars["id"]

	if err := h.alertManager.SendAlert(alertID); err != nil {
		http.Error(w, fmt.Sprintf("Failed to send alert: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "sent"})
}

// HealthCheck provides a health check endpoint
func (h *AlertHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "alert-manager",
	})
}

// CreateManualAlert creates a manual alert (for testing or manual triggers)
func (h *AlertHandler) CreateManualAlert(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Title    string                 `json:"title"`
		Message  string                 `json:"message"`
		Priority types.AlertPriority    `json:"priority"`
		Metadata map[string]interface{} `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Create a synthetic anomaly for the manual alert
	anomaly := &models.Anomaly{
		ID:              fmt.Sprintf("manual_%d", time.Now().Unix()),
		AnomalyType:     "manual_alert",
		Severity:        string(request.Priority),
		ConfidenceScore: 1.0,
		Timestamp:       time.Now(),
		Context:         request.Metadata,
	}

	alert, err := h.alertManager.CreateAlert(anomaly)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create alert: %v", err), http.StatusInternalServerError)
		return
	}

	// Override title and message if provided
	if request.Title != "" {
		alert.Title = request.Title
	}
	if request.Message != "" {
		alert.Message = request.Message
	}

	// Send the alert
	if err := h.alertManager.SendAlert(alert.ID); err != nil {
		fmt.Printf("Warning: Failed to send manual alert %s: %v\n", alert.ID, err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(alert)
}