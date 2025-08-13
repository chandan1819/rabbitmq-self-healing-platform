package handlers

import (
	"net/http"
	"strconv"
	"time"

	"api-gateway/internal/types"
	"github.com/gin-gonic/gin"
)

// ActionsHandler handles action-related API endpoints
type ActionsHandler struct {
	// In a real implementation, this would connect to the action executor service
}

// NewActionsHandler creates a new actions handler
func NewActionsHandler() *ActionsHandler {
	return &ActionsHandler{}
}

// GetActions retrieves action history
// @Summary Get actions
// @Description Retrieve executed actions with optional filtering
// @Tags actions
// @Accept json
// @Produce json
// @Param action_type query string false "Filter by action type"
// @Param status query string false "Filter by status (pending, running, completed, failed)"
// @Param node_id query string false "Filter by target node ID"
// @Param start_time query string false "Start time (RFC3339 format)"
// @Param end_time query string false "End time (RFC3339 format)"
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(50)
// @Success 200 {object} types.PaginatedResponse
// @Failure 400 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/actions [get]
func (h *ActionsHandler) GetActions(c *gin.Context) {
	// Parse query parameters
	actionType := c.Query("action_type")
	status := c.Query("status")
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

	// Generate mock actions
	actions := h.generateMockActions(actionType, status, nodeID, startTime, endTime)
	
	// Apply pagination
	total := len(actions)
	start := (page - 1) * pageSize
	end := start + pageSize
	
	if start >= total {
		actions = []types.ActionData{}
	} else {
		if end > total {
			end = total
		}
		actions = actions[start:end]
	}

	totalPages := (total + pageSize - 1) / pageSize

	response := types.PaginatedResponse{
		Success: true,
		Data:    actions,
		Pagination: types.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetActionByID retrieves a specific action by ID
// @Summary Get action by ID
// @Description Retrieve detailed information about a specific action
// @Tags actions
// @Accept json
// @Produce json
// @Param id path string true "Action ID"
// @Success 200 {object} types.APIResponse
// @Failure 404 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/actions/{id} [get]
func (h *ActionsHandler) GetActionByID(c *gin.Context) {
	actionID := c.Param("id")
	
	// Mock action lookup
	action := h.generateMockActionByID(actionID)
	if action == nil {
		c.JSON(http.StatusNotFound, types.APIResponse{
			Success: false,
			Error:   "Action not found",
		})
		return
	}

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    action,
	})
}

// TriggerAction manually triggers an action
// @Summary Trigger action
// @Description Manually trigger a remediation action
// @Tags actions
// @Accept json
// @Produce json
// @Param action body TriggerActionRequest true "Action details"
// @Success 202 {object} types.APIResponse
// @Failure 400 {object} types.APIResponse
// @Failure 403 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/actions/trigger [post]
func (h *ActionsHandler) TriggerAction(c *gin.Context) {
	var request TriggerActionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, types.APIResponse{
			Success: false,
			Error:   "Invalid request format: " + err.Error(),
		})
		return
	}

	// Validate action type
	validActionTypes := []string{"node_restart", "queue_rebalance", "partition_heal", "scale_resources"}
	isValid := false
	for _, validType := range validActionTypes {
		if request.ActionType == validType {
			isValid = true
			break
		}
	}
	
	if !isValid {
		c.JSON(http.StatusBadRequest, types.APIResponse{
			Success: false,
			Error:   "Invalid action type",
		})
		return
	}

	// Check user permissions (in real implementation, this would check against user roles)
	roles, exists := c.Get("roles")
	if !exists {
		c.JSON(http.StatusForbidden, types.APIResponse{
			Success: false,
			Error:   "No roles found",
		})
		return
	}

	userRoles, ok := roles.([]string)
	if !ok {
		c.JSON(http.StatusForbidden, types.APIResponse{
			Success: false,
			Error:   "Invalid roles format",
		})
		return
	}

	hasPermission := false
	for _, role := range userRoles {
		if role == "admin" || role == "operator" {
			hasPermission = true
			break
		}
	}

	if !hasPermission {
		c.JSON(http.StatusForbidden, types.APIResponse{
			Success: false,
			Error:   "Insufficient permissions to trigger actions",
		})
		return
	}

	// Create mock action (in real implementation, this would queue the action)
	actionID := generateActionID(time.Now())
	action := types.ActionData{
		ActionID:         actionID,
		Timestamp:        time.Now(),
		ActionType:       request.ActionType,
		TriggerAnomalyID: request.TriggerAnomalyID,
		TargetComponents: request.TargetComponents,
		Parameters:       request.Parameters,
		Status:           "pending",
		ExecutionTimeMs:  0,
		Outcome: types.ActionOutcome{
			Success:            false,
			MetricsImprovement: make(map[string]float64),
		},
	}

	c.JSON(http.StatusAccepted, types.APIResponse{
		Success: true,
		Data:    action,
		Message: "Action queued for execution",
	})
}

// GetActionStats retrieves action statistics
// @Summary Get action statistics
// @Description Retrieve statistics about executed actions
// @Tags actions
// @Accept json
// @Produce json
// @Param period query string false "Time period (1h, 24h, 7d, 30d)" default("24h")
// @Success 200 {object} types.APIResponse
// @Failure 400 {object} types.APIResponse
// @Failure 500 {object} types.APIResponse
// @Router /api/v1/actions/stats [get]
func (h *ActionsHandler) GetActionStats(c *gin.Context) {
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
	stats := h.generateMockActionStats(duration)

	c.JSON(http.StatusOK, types.APIResponse{
		Success: true,
		Data:    stats,
	})
}

// TriggerActionRequest represents the request body for triggering actions
type TriggerActionRequest struct {
	ActionType       string                 `json:"action_type" binding:"required"`
	TriggerAnomalyID string                 `json:"trigger_anomaly_id,omitempty"`
	TargetComponents []string               `json:"target_components" binding:"required"`
	Parameters       map[string]interface{} `json:"parameters,omitempty"`
	Reason           string                 `json:"reason,omitempty"`
}

// generateMockActions creates mock action data
func (h *ActionsHandler) generateMockActions(actionType, status, nodeID string, startTime, endTime time.Time) []types.ActionData {
	var actions []types.ActionData
	
	actionTypes := []string{"node_restart", "queue_rebalance", "partition_heal", "scale_resources"}
	statuses := []string{"completed", "completed", "failed", "completed"}
	nodes := []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"}
	
	// Filter by parameters
	if actionType != "" {
		actionTypes = []string{actionType}
		statuses = []string{"completed"}
	}
	if nodeID != "" {
		nodes = []string{nodeID}
	}

	// Generate actions every 3 hours on average
	interval := 3 * time.Hour
	for t := startTime; t.Before(endTime); t = t.Add(interval) {
		for i, aType := range actionTypes {
			if i >= len(statuses) {
				break
			}
			
			actionStatus := statuses[i%len(statuses)]
			if status != "" && actionStatus != status {
				continue
			}
			
			node := nodes[i%len(nodes)]
			
			action := types.ActionData{
				ActionID:         generateActionID(t),
				Timestamp:        t,
				ActionType:       aType,
				TriggerAnomalyID: generateAnomalyID(t.Add(-5 * time.Minute)),
				TargetComponents: []string{node},
				Parameters: map[string]interface{}{
					"timeout": "5m",
					"force":   false,
				},
				Status:          actionStatus,
				ExecutionTimeMs: int64(2000 + i*500),
				Outcome: types.ActionOutcome{
					Success: actionStatus == "completed",
					MetricsImprovement: map[string]float64{
						"queue_depth_reduction":      float64(50 + i*10),
						"response_time_improvement":  float64(10 + i*5),
					},
				},
			}
			
			if actionStatus == "failed" {
				action.Outcome.ErrorMessage = "Connection timeout during execution"
			}
			
			actions = append(actions, action)
		}
	}

	return actions
}

// generateMockActionByID creates a mock action for a specific ID
func (h *ActionsHandler) generateMockActionByID(id string) *types.ActionData {
	if id == "" {
		return nil
	}

	return &types.ActionData{
		ActionID:         id,
		Timestamp:        time.Now().Add(-2 * time.Hour),
		ActionType:       "queue_rebalance",
		TriggerAnomalyID: "anom_20240115_103045_001",
		TargetComponents: []string{"orders.processing"},
		Parameters: map[string]interface{}{
			"source_node":           "rabbit@node1",
			"target_nodes":          []string{"rabbit@node2", "rabbit@node3"},
			"rebalance_percentage":  60,
		},
		Status:          "completed",
		ExecutionTimeMs: 2340,
		Outcome: types.ActionOutcome{
			Success: true,
			MetricsImprovement: map[string]float64{
				"queue_depth_reduction":     70,
				"response_time_improvement": 15,
			},
		},
	}
}

// generateMockActionStats creates mock action statistics
func (h *ActionsHandler) generateMockActionStats(duration time.Duration) map[string]interface{} {
	return map[string]interface{}{
		"total_actions": 28,
		"by_type": map[string]int{
			"node_restart":    8,
			"queue_rebalance": 12,
			"partition_heal":  5,
			"scale_resources": 3,
		},
		"by_status": map[string]int{
			"completed": 24,
			"failed":    3,
			"pending":   1,
		},
		"success_rate":         0.86,
		"avg_execution_time":   "2.8s",
		"avg_improvement_rate": 0.73,
		"period":              duration.String(),
	}
}

// generateActionID creates a unique action ID
func generateActionID(timestamp time.Time) string {
	return "act_" + timestamp.Format("20060102_150405") + "_001"
}