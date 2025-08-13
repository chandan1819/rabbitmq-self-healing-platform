package models

import "time"

// ActionType represents the type of remediation action
type ActionType string

const (
	ActionNodeRestart    ActionType = "node_restart"
	ActionQueueRebalance ActionType = "queue_rebalance"
	ActionPartitionHeal  ActionType = "partition_heal"
	ActionResourceScale  ActionType = "resource_scale"
)

// ActionStatus represents the current status of an action
type ActionStatus string

const (
	StatusPending   ActionStatus = "pending"
	StatusRunning   ActionStatus = "running"
	StatusCompleted ActionStatus = "completed"
	StatusFailed    ActionStatus = "failed"
	StatusRolledBack ActionStatus = "rolled_back"
)

// Action represents a remediation action to be executed
type Action struct {
	ActionID         string                 `json:"action_id"`
	Timestamp        time.Time              `json:"timestamp"`
	ActionType       ActionType             `json:"action_type"`
	TriggerAnomalyID string                 `json:"trigger_anomaly_id"`
	TargetComponents []string               `json:"target_components"`
	Parameters       map[string]interface{} `json:"parameters"`
	Status           ActionStatus           `json:"status"`
	ExecutionTimeMs  int64                  `json:"execution_time_ms"`
	Outcome          ActionOutcome          `json:"outcome"`
}

// ActionOutcome represents the result of an executed action
type ActionOutcome struct {
	Success            bool                   `json:"success"`
	ErrorMessage       string                 `json:"error_message,omitempty"`
	MetricsImprovement map[string]float64     `json:"metrics_improvement,omitempty"`
	RollbackRequired   bool                   `json:"rollback_required"`
}