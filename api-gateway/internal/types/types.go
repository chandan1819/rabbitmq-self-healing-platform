package types

import "time"

// MetricData represents a time-series metric
type MetricData struct {
	Timestamp  time.Time         `json:"timestamp"`
	NodeID     string            `json:"node_id"`
	MetricType string            `json:"metric_type"`
	QueueName  string            `json:"queue_name,omitempty"`
	Value      float64           `json:"value"`
	Tags       map[string]string `json:"tags"`
}

// AnomalyData represents detected anomalies
type AnomalyData struct {
	ID                 string            `json:"id"`
	Timestamp          time.Time         `json:"timestamp"`
	AnomalyType        string            `json:"anomaly_type"`
	Severity           string            `json:"severity"`
	ConfidenceScore    float64           `json:"confidence_score"`
	AffectedComponents []string          `json:"affected_components"`
	Metrics            AnomalyMetrics    `json:"metrics"`
	Context            AnomalyContext    `json:"context"`
}

// AnomalyMetrics contains metric details for anomalies
type AnomalyMetrics struct {
	CurrentValue    float64   `json:"current_value"`
	ExpectedRange   []float64 `json:"expected_range"`
	DeviationScore  float64   `json:"deviation_score"`
}

// AnomalyContext provides additional context for anomalies
type AnomalyContext struct {
	RelatedEvents []string `json:"related_events"`
	TimeWindow    string   `json:"time_window"`
}

// ActionData represents executed actions
type ActionData struct {
	ActionID         string                 `json:"action_id"`
	Timestamp        time.Time              `json:"timestamp"`
	ActionType       string                 `json:"action_type"`
	TriggerAnomalyID string                 `json:"trigger_anomaly_id"`
	TargetComponents []string               `json:"target_components"`
	Parameters       map[string]interface{} `json:"parameters"`
	Status           string                 `json:"status"`
	ExecutionTimeMs  int64                  `json:"execution_time_ms"`
	Outcome          ActionOutcome          `json:"outcome"`
}

// ActionOutcome represents the result of an action
type ActionOutcome struct {
	Success             bool                   `json:"success"`
	MetricsImprovement  map[string]float64     `json:"metrics_improvement"`
	ErrorMessage        string                 `json:"error_message,omitempty"`
}

// ClusterHealth represents overall cluster health status
type ClusterHealth struct {
	Timestamp       time.Time            `json:"timestamp"`
	OverallStatus   string               `json:"overall_status"`
	NodeStatuses    map[string]string    `json:"node_statuses"`
	ActiveAnomalies int                  `json:"active_anomalies"`
	RecentActions   int                  `json:"recent_actions"`
	Metrics         ClusterHealthMetrics `json:"metrics"`
}

// ClusterHealthMetrics contains key cluster metrics
type ClusterHealthMetrics struct {
	TotalQueues       int     `json:"total_queues"`
	TotalConnections  int     `json:"total_connections"`
	TotalMessages     int64   `json:"total_messages"`
	MemoryUsage       float64 `json:"memory_usage"`
	DiskUsage         float64 `json:"disk_usage"`
}

// APIResponse represents standard API response format
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// PaginatedResponse represents paginated API response
type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
	Error      string      `json:"error,omitempty"`
}

// Pagination contains pagination metadata
type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// User represents authenticated user
type User struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Roles    []string `json:"roles"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}