package orchestration

import (
	"time"

	"action-executor/internal/executor"
)

// WorkflowStatus represents the status of a self-healing workflow
type WorkflowStatus string

const (
	WorkflowStatusPending    WorkflowStatus = "pending"
	WorkflowStatusRunning    WorkflowStatus = "running"
	WorkflowStatusCompleted  WorkflowStatus = "completed"
	WorkflowStatusFailed     WorkflowStatus = "failed"
	WorkflowStatusRolledBack WorkflowStatus = "rolled_back"
	WorkflowStatusPaused     WorkflowStatus = "paused"
)

// WorkflowRequest represents a request to execute a self-healing workflow
type WorkflowRequest struct {
	ID          string                    `json:"id"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Actions     []executor.ActionRequest  `json:"actions"`
	Strategy    ExecutionStrategy         `json:"strategy"`
	Timeout     time.Duration             `json:"timeout"`
	DryRun      bool                      `json:"dry_run"`
	Metadata    map[string]interface{}    `json:"metadata"`
}

// ExecutionStrategy defines how actions should be executed
type ExecutionStrategy struct {
	Type                string        `json:"type"` // "sequential", "parallel", "conditional"
	MaxConcurrency      int           `json:"max_concurrency"`
	ContinueOnFailure   bool          `json:"continue_on_failure"`
	RollbackOnFailure   bool          `json:"rollback_on_failure"`
	ValidationInterval  time.Duration `json:"validation_interval"`
	RetryPolicy         RetryPolicy   `json:"retry_policy"`
}

// RetryPolicy defines retry behavior for failed actions
type RetryPolicy struct {
	MaxRetries      int           `json:"max_retries"`
	RetryDelay      time.Duration `json:"retry_delay"`
	BackoffStrategy string        `json:"backoff_strategy"` // "fixed", "exponential", "linear"
	MaxRetryDelay   time.Duration `json:"max_retry_delay"`
}

// WorkflowResult represents the result of a workflow execution
type WorkflowResult struct {
	ID               string                    `json:"id"`
	WorkflowID       string                    `json:"workflow_id"`
	Status           WorkflowStatus            `json:"status"`
	StartTime        time.Time                 `json:"start_time"`
	EndTime          time.Time                 `json:"end_time"`
	Duration         time.Duration             `json:"duration"`
	Success          bool                      `json:"success"`
	Message          string                    `json:"message"`
	ActionResults    []executor.ActionResult   `json:"action_results"`
	RollbackResults  []executor.ActionResult   `json:"rollback_results,omitempty"`
	ValidationSteps  []ValidationStep          `json:"validation_steps"`
	Metrics          WorkflowMetrics           `json:"metrics"`
}

// ValidationStep represents a workflow validation check
type ValidationStep struct {
	Name        string                 `json:"name"`
	Status      string                 `json:"status"`
	Message     string                 `json:"message"`
	Timestamp   time.Time              `json:"timestamp"`
	Duration    time.Duration          `json:"duration"`
	Expected    interface{}            `json:"expected"`
	Actual      interface{}            `json:"actual"`
	Details     map[string]interface{} `json:"details"`
}

// WorkflowMetrics contains metrics about workflow execution
type WorkflowMetrics struct {
	TotalActions        int           `json:"total_actions"`
	SuccessfulActions   int           `json:"successful_actions"`
	FailedActions       int           `json:"failed_actions"`
	RolledBackActions   int           `json:"rolled_back_actions"`
	AverageActionTime   time.Duration `json:"average_action_time"`
	TotalValidationTime time.Duration `json:"total_validation_time"`
	RetryCount          int           `json:"retry_count"`
}

// ActionSequence represents a sequence of actions to be executed
type ActionSequence struct {
	ID          string                   `json:"id"`
	Actions     []executor.ActionRequest `json:"actions"`
	Dependencies []string                `json:"dependencies"`
	Parallel    bool                     `json:"parallel"`
}

// RollbackPlan represents a plan for rolling back executed actions
type RollbackPlan struct {
	ID               string                   `json:"id"`
	WorkflowID       string                   `json:"workflow_id"`
	RollbackActions  []executor.ActionRequest `json:"rollback_actions"`
	ExecutionOrder   []string                 `json:"execution_order"`
	AutoExecute      bool                     `json:"auto_execute"`
	CreatedAt        time.Time                `json:"created_at"`
}

// WorkflowEvent represents an event during workflow execution
type WorkflowEvent struct {
	ID         string                 `json:"id"`
	WorkflowID string                 `json:"workflow_id"`
	Type       string                 `json:"type"`
	Message    string                 `json:"message"`
	Timestamp  time.Time              `json:"timestamp"`
	Data       map[string]interface{} `json:"data"`
	Level      string                 `json:"level"` // "info", "warning", "error"
}

// HealthCheck represents a health check configuration
type HealthCheck struct {
	Name        string                 `json:"name"`
	Type        string                 `json:"type"` // "cluster", "node", "queue", "custom"
	Target      string                 `json:"target"`
	Interval    time.Duration          `json:"interval"`
	Timeout     time.Duration          `json:"timeout"`
	Threshold   map[string]interface{} `json:"threshold"`
	Enabled     bool                   `json:"enabled"`
}

// RecoveryAction represents an action to be taken during recovery
type RecoveryAction struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Type        string                 `json:"type"`
	Condition   string                 `json:"condition"`
	Action      executor.ActionRequest `json:"action"`
	Priority    int                    `json:"priority"`
	Enabled     bool                   `json:"enabled"`
}