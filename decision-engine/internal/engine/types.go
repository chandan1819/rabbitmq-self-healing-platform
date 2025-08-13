package engine

import "time"

// Severity levels for anomalies
type Severity string

const (
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// ActionType represents the type of remediation action
type ActionType string

const (
	ActionNodeRestart     ActionType = "node_restart"
	ActionQueueRebalance  ActionType = "queue_rebalance"
	ActionPartitionHeal   ActionType = "partition_heal"
	ActionResourceScale   ActionType = "resource_scale"
	ActionAlert           ActionType = "alert_only"
	ActionNoAction        ActionType = "no_action"
)

// Anomaly represents an detected anomaly
type Anomaly struct {
	ID                 string            `json:"id"`
	Timestamp          time.Time         `json:"timestamp"`
	AnomalyType        string            `json:"anomaly_type"`
	ConfidenceScore    float64           `json:"confidence_score"`
	AffectedComponents []string          `json:"affected_components"`
	Metrics            map[string]interface{} `json:"metrics"`
	Context            map[string]interface{} `json:"context"`
}

// Decision represents the decision made by the engine
type Decision struct {
	ID              string            `json:"id"`
	AnomalyID       string            `json:"anomaly_id"`
	Timestamp       time.Time         `json:"timestamp"`
	Severity        Severity          `json:"severity"`
	SeverityScore   float64           `json:"severity_score"`
	RecommendedAction ActionType      `json:"recommended_action"`
	Priority        int               `json:"priority"`
	Reasoning       string            `json:"reasoning"`
	Parameters      map[string]interface{} `json:"parameters"`
	RiskAssessment  RiskAssessment    `json:"risk_assessment"`
}

// RiskAssessment represents the risk analysis for an action
type RiskAssessment struct {
	RiskLevel       string  `json:"risk_level"`
	BusinessImpact  string  `json:"business_impact"`
	SuccessProbability float64 `json:"success_probability"`
	RollbackRequired bool    `json:"rollback_required"`
	EstimatedDowntime string `json:"estimated_downtime"`
}

// Rule represents a decision rule
type Rule struct {
	ID          string                 `yaml:"id"`
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Conditions  []Condition            `yaml:"conditions"`
	Action      ActionType             `yaml:"action"`
	Severity    Severity               `yaml:"severity"`
	Priority    int                    `yaml:"priority"`
	Parameters  map[string]interface{} `yaml:"parameters"`
}

// Condition represents a rule condition
type Condition struct {
	Field    string      `yaml:"field"`
	Operator string      `yaml:"operator"`
	Value    interface{} `yaml:"value"`
}

// RuleSet represents a collection of rules
type RuleSet struct {
	Version string `yaml:"version"`
	Rules   []Rule `yaml:"rules"`
}