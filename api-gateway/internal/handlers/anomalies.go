package handlers

import (
	"net/http"
	"strconv"
	"time"

	"api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

// AnomaliesHandler handles anomaly-related API endpoints
type AnomaliesHandler struct {
	// In a real implementation, this would connect to the ML services
}

// NewAnomaliesHandler creates a new anomalies handler
func NewAnomaliesHandler() *AnomaliesHandler {
	return &AnomaliesHandler{}
}

// GetAnomalies retrieves anomaly data
// @Summary Get anomalies
// @Description Retrieve detected anomalies with optional filtering
// @Tags anomalies
// @Accept json
// @Produce json
// @Param severity query string false "Filter by severity (low, medium, high, critical)"
// @Param anomaly_type query string false "Filter by anomaly type"
// @Param node_id query string false "Filter by affected node ID"
// @Param start_time query string false "Start time (RFC3339 format)"
// @Param end_time query string false "End time (RFC3339 format)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(50)
// @Success 200 {object} types.PaginatedResponse
// @Failure 400 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/anomalies [get]
func (h *AnomaliesHandler) GetAnomalies(c *gin.Context) {
	// Parse query parameters
	severity := c.Query("severity")
	anomalyType := c.Query("anomaly_type")
	nodeID := c.Query("node_id")
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 500 {
		pageSize = 50
	}

	// Parse time parameters
	var startTime, endTime time.Time
	var err error
	
	if startTimeStr != "" {
		startTime, err = time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, types.APIResponse{
				Success: false,
				Error:   "Invalid start_time format. Use RFC3339 format.",
			})
			return
		}
	} else {
		startTime = time.Now().Add(-24 * time.Hour) // Default to last 24 hours
	}

	if endTimeStr != "" {
		endTime, err = time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, types.APIResponse{
				Success: false,
				Error:   "Invalid end_time format. Use RFC3339 format.",
			})
			return
		}
	} else {
		endTime = time.Now()
	}

	// Generate mock anomalies
	anomalies := h.generateMockAnomalies(severity, anomalyType, nodeID, startTime, endTime)
	
	// Apply pagination
	total := len(anomalies)
	start := (page - 1) * pageSize
	end := start + pageSize
	
	if start >= total {
		anomalies = []types.AnomalyData{}
	} else {
		if end > total {
			end = total
		}
		anomalies = anomalies[start:end]
	}

	totalPages := (total + pageSize - 1) / pageSize

	response := types.PaginatedResponse{
		Success: true,
		Data:    anomalies,
		Pagination: types.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetAnomalyByID retrieves a specific anomaly by ID
// @Summary Get anomaly by ID
// @Description Retrieve detailed information about a specific anomaly
// @Tags anomalies
// @Accept json
// @Produce json
// @Param id path string true "Anomaly ID"
// @Success 200 {object} types.APIResponse
// @Failure 404 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/anomalies/{id} [get]
func (h *AnomaliesHandler) GetAnomalyByID(c *gin.Context) {
	anomalyID := c.Param("id")
	
	// Mock anomaly lookup
	anomaly := h.generateMockAnomalyByID(anomalyID)
	if anomaly == nil {
		c.JSON(http.StatusNotFound, types.APIResponse{
			Success: false,
			Error:   "Anomaly not found",
		})
		return
	}

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    anomaly,
	})
}

// GetAnomalyStats retrieves anomaly statistics
// @Summary Get anomaly statistics
// @Description Retrieve statistics about anomalies over time
// @Tags anomalies
// @Accept json
// @Produce json
// @Param period query string false "Time period (1h, 24h, 7d, 30d)" default("24h")
// @Success 200 {object} types.APIResponse
// @Failure 400 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/anomalies/stats [get]
func (h *AnomaliesHandler) GetAnomalyStats(c *gin.Context) {
	period := c.DefaultQuery("period", "24h")
	
	// Validate period
	validPeriods := map[string]time.Duration{
		"1h":  time.Hour,
		"24h": 24 * time.Hour,
		"7d":  7 * 24 * time.Hour,
		"30d": 30 * 24 * time.Hour,
	}
	
	duration, valid := validPeriods[period]
	if !valid {
		c.JSON(http.StatusBadRequest, types.APIResponse{
			Success: false,
			Error:   "Invalid period. Valid values: 1h, 24h, 7d, 30d",
		})
		return
	}

	// Generate mock statistics
	stats := h.generateMockAnomalyStats(duration)

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// generateMockAnomalies creates mock anomaly data
func (h *AnomaliesHandler) generateMockAnomalies(severity, anomalyType, nodeID string, startTime, endTime time.Time) []types.AnomalyData {
	var anomalies []types.AnomalyData
	
	severities := []string{"low", "medium", "high", "critical"}
	anomalyTypes := []string{"queue_depth_spike", "memory_pressure", "connection_surge", "message_rate_drop"}
	nodes := []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"}
	
	// Filter by parameters
	if severity != "" {
		severities = []string{severity}
	}
	if anomalyType != "" {
		anomalyTypes = []string{anomalyType}
	}
	if nodeID != "" {
		nodes = []string{nodeID}
	}

	// Generate anomalies every 2 hours on average
	interval := 2 * time.Hour
	for t := startTime; t.Before(endTime); t = t.Add(interval) {
		for i, sev := range severities {
			if i >= len(anomalyTypes) {
				break
			}
			
			aType := anomalyTypes[i%len(anomalyTypes)]
			node := nodes[i%len(nodes)]
			
			anomaly := types.AnomalyData{
				ID:                 generateAnomalyID(t),
				Timestamp:          t,
				AnomalyType:        aType,
				Severity:           sev,
				ConfidenceScore:    0.85 + float64(i)*0.03,
				AffectedComponents: []string{node, "orders.processing"},
				Metrics: types.AnomalyMetrics{
					CurrentValue:   5000.0 + float64(i)*500,
					ExpectedRange:  []float64{800.0, 1500.0},
					DeviationScore: 3.2 + float64(i)*0.3,
				},
				Context: types.AnomalyContext{
					RelatedEvents: []string{"connection_spike", "memory_pressure"},
					TimeWindow:    "5m",
				},
			}
			
			anomalies = append(anomalies, anomaly)
		}
	}

	return anomalies
}

// generateMockAnomalyByID creates a mock anomaly for a specific ID
func (h *AnomaliesHandler) generateMockAnomalyByID(id string) *types.AnomalyData {
	// Simple mock - in real implementation, this would query the database
	if id == "" {
		return nil
	}

	return &types.AnomalyData{
		ID:                 id,
		Timestamp:          time.Now().Add(-1 * time.Hour),
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.92,
		AffectedComponents: []string{"rabbit@node1", "orders.processing"},
		Metrics: types.AnomalyMetrics{
			CurrentValue:   5000.0,
			ExpectedRange:  []float64{800.0, 1500.0},
			DeviationScore: 3.2,
		},
		Context: types.AnomalyContext{
			RelatedEvents: []string{"connection_spike", "memory_pressure"},
			TimeWindow:    "5m",
		},
	}
}

// generateMockAnomalyStats creates mock anomaly statistics
func (h *AnomaliesHandler) generateMockAnomalyStats(duration time.Duration) map[string]interface{} {
	return map[string]interface{}{
		"total_anomalies": 45,
		"by_severity": map[string]int{
			"low":      15,
			"medium":   18,
			"high":     10,
			"critical": 2,
		},
		"by_type": map[string]int{
			"queue_depth_spike":  12,
			"memory_pressure":    8,
			"connection_surge":   15,
			"message_rate_drop":  10,
		},
		"resolution_rate": 0.87,
		"avg_detection_time": "2.3m",
		"period": duration.String(),
	}
}

// generateAnomalyID creates a unique anomaly ID
func generateAnomalyID(timestamp time.Time) string {
	return "anom_" + timestamp.Format("20060102_150405") + "_001"
}