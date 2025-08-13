package recommendation

import (
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
)

// RecommendationPriority represents the priority level of a recommendation
type RecommendationPriority string

const (
	RecommendationPriorityLow      RecommendationPriority = "low"
	RecommendationPriorityMedium   RecommendationPriority = "medium"
	RecommendationPriorityHigh     RecommendationPriority = "high"
	RecommendationPriorityCritical RecommendationPriority = "critical"
)

// RiskLevel represents the risk level of executing a recommendation
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// ImpactLevel represents the expected impact of a recommendation
type ImpactLevel string

const (
	ImpactLevelLow    ImpactLevel = "low"
	ImpactLevelMedium ImpactLevel = "medium"
	ImpactLevelHigh   ImpactLevel = "high"
)

// ActionType represents the type of action recommended
type ActionType string

const (
	ActionTypeRestart         ActionType = "restart_node"
	ActionTypeRebalance       ActionType = "rebalance_queues"
	ActionTypeScaleUp         ActionType = "scale_up"
	ActionTypeScaleDown       ActionType = "scale_down"
	ActionTypeCleanup         ActionType = "cleanup_resources"
	ActionTypeConfiguration   ActionType = "update_configuration"
	ActionTypeMonitoring      ActionType = "increase_monitoring"
	ActionTypeInvestigation   ActionType = "manual_investigation"
	ActionTypePreventive      ActionType = "preventive_maintenance"
)

// Recommendation represents an actionable recommendation
type Recommendation struct {
	ID                string                 `json:"id"`
	Title             string                 `json:"title"`
	Description       string                 `json:"description"`
	Priority          RecommendationPriority `json:"priority"`
	ActionType        ActionType             `json:"action_type"`
	AnomalyID         string                 `json:"anomaly_id"`
	AffectedComponents []string              `json:"affected_components"`
	
	// Risk Assessment
	RiskLevel       RiskLevel `json:"risk_level"`
	RiskDescription string    `json:"risk_description"`
	
	// Impact Analysis
	ExpectedImpact     ImpactLevel `json:"expected_impact"`
	ImpactDescription  string      `json:"impact_description"`
	EstimatedDuration  time.Duration `json:"estimated_duration"`
	
	// Action Details
	Steps             []ActionStep           `json:"steps"`
	Prerequisites     []string               `json:"prerequisites"`
	RollbackProcedure []ActionStep           `json:"rollback_procedure"`
	
	// Metadata
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	Confidence        float64                `json:"confidence"`
	BusinessImpact    BusinessImpact         `json:"business_impact"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
}

// ActionStep represents a single step in a recommendation
type ActionStep struct {
	StepNumber  int    `json:"step_number"`
	Description string `json:"description"`
	Command     string `json:"command,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Warning     string `json:"warning,omitempty"`
}

// BusinessImpact represents the business impact of an anomaly and recommendation
type BusinessImpact struct {
	Severity          string  `json:"severity"`
	AffectedServices  []string `json:"affected_services"`
	EstimatedDowntime time.Duration `json:"estimated_downtime"`
	UserImpact        string  `json:"user_impact"`
	RevenueImpact     string  `json:"revenue_impact"`
	SLAImpact         bool    `json:"sla_impact"`
}

// RecommendationRule defines rules for generating recommendations
type RecommendationRule struct {
	AnomalyType    string                 `json:"anomaly_type"`
	Severity       string                 `json:"severity"`
	Conditions     map[string]interface{} `json:"conditions"`
	ActionType     ActionType             `json:"action_type"`
	Priority       RecommendationPriority `json:"priority"`
	RiskLevel      RiskLevel              `json:"risk_level"`
	ExpectedImpact ImpactLevel            `json:"expected_impact"`
	Template       RecommendationTemplate `json:"template"`
}

// RecommendationTemplate defines the template for generating recommendations
type RecommendationTemplate struct {
	Title             string       `json:"title"`
	Description       string       `json:"description"`
	RiskDescription   string       `json:"risk_description"`
	ImpactDescription string       `json:"impact_description"`
	Steps             []ActionStep `json:"steps"`
	Prerequisites     []string     `json:"prerequisites"`
	RollbackProcedure []ActionStep `json:"rollback_procedure"`
	EstimatedDuration time.Duration `json:"estimated_duration"`
}

// RecommendationContext provides context for recommendation generation
type RecommendationContext struct {
	ClusterInfo    ClusterInfo            `json:"cluster_info"`
	HistoricalData []models.Anomaly       `json:"historical_data"`
	CurrentLoad    map[string]interface{} `json:"current_load"`
	MaintenanceWindow *MaintenanceWindow   `json:"maintenance_window,omitempty"`
}

// ClusterInfo provides information about the RabbitMQ cluster
type ClusterInfo struct {
	NodeCount       int                    `json:"node_count"`
	TotalMemory     int64                  `json:"total_memory"`
	TotalDisk       int64                  `json:"total_disk"`
	QueueCount      int                    `json:"queue_count"`
	ConnectionCount int                    `json:"connection_count"`
	Version         string                 `json:"version"`
	Configuration   map[string]interface{} `json:"configuration"`
}

// MaintenanceWindow defines when maintenance can be performed
type MaintenanceWindow struct {
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Timezone string    `json:"timezone"`
	Recurring bool     `json:"recurring"`
}