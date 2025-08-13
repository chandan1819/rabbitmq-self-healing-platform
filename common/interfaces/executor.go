package interfaces

import (
	"context"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// DecisionEngine defines the interface for making decisions about anomalies
type DecisionEngine interface {
	// EvaluateAnomaly analyzes an anomaly and determines the appropriate action
	EvaluateAnomaly(ctx context.Context, anomaly models.Anomaly) (*models.Action, error)
	
	// GetActionPriority returns the priority score for a given action
	GetActionPriority(action models.Action) (int, error)
	
	// ValidateAction checks if an action is safe to execute
	ValidateAction(ctx context.Context, action models.Action) (bool, error)
}

// ActionExecutor defines the interface for executing remediation actions
type ActionExecutor interface {
	// ExecuteAction performs the specified remediation action
	ExecuteAction(ctx context.Context, action models.Action) (*models.ActionOutcome, error)
	
	// RollbackAction attempts to rollback a previously executed action
	RollbackAction(ctx context.Context, actionID string) error
	
	// GetActionStatus returns the current status of an action
	GetActionStatus(actionID string) (models.ActionStatus, error)
	
	// GetHealth returns the health status of the executor
	GetHealth() (bool, error)
}