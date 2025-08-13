package executor

import "time"

// ActionType represents the type of action to execute
type ActionType string

const (
	ActionNodeRestart     ActionType = "node_restart"
	ActionQueueRebalance  ActionType = "queue_rebalance"
	ActionPartitionHeal   ActionType = "partition_heal"
	ActionResourceScale   ActionType = "resource_scale"
)

// ActionRequest represents a request to execute an action
type ActionRequest struct {
	ID          string                 `json:"id"`
	Type        ActionType             `json:"type"`
	TargetNodes []string               `json:"target_nodes"`
	Parameters  map[string]interface{} `json:"parameters"`
	Timeout     time.Duration          `json:"timeout"`
	DryRun      bool                   `json:"dry_run"`
}

// ActionResult represents the result of an executed action
type ActionResult struct {
	ID              string                 `json:"id"`
	ActionID        string                 `json:"action_id"`
	Status          ActionStatus           `json:"status"`
	StartTime       time.Time              `json:"start_time"`
	EndTime         time.Time              `json:"end_time"`
	Duration        time.Duration          `json:"duration"`
	Success         bool                   `json:"success"`
	Message         string                 `json:"message"`
	Details         map[string]interface{} `json:"details"`
	RollbackInfo    *RollbackInfo          `json:"rollback_info,omitempty"`
	ValidationSteps []ValidationStep       `json:"validation_steps"`
}

// ActionStatus represents the status of an action execution
type ActionStatus string

const (
	StatusPending    ActionStatus = "pending"
	StatusRunning    ActionStatus = "running"
	StatusCompleted  ActionStatus = "completed"
	StatusFailed     ActionStatus = "failed"
	StatusRolledBack ActionStatus = "rolled_back"
	StatusValidating ActionStatus = "validating"
)

// RollbackInfo contains information needed for rollback
type RollbackInfo struct {
	Required      bool                   `json:"required"`
	Instructions  []RollbackInstruction  `json:"instructions"`
	AutoRollback  bool                   `json:"auto_rollback"`
	RollbackData  map[string]interface{} `json:"rollback_data"`
}

// RollbackInstruction represents a single rollback step
type RollbackInstruction struct {
	Step        int                    `json:"step"`
	Action      string                 `json:"action"`
	Parameters  map[string]interface{} `json:"parameters"`
	Description string                 `json:"description"`
}

// ValidationStep represents a validation check
type ValidationStep struct {
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	Message     string    `json:"message"`
	Timestamp   time.Time `json:"timestamp"`
	Duration    time.Duration `json:"duration"`
	Expected    interface{} `json:"expected"`
	Actual      interface{} `json:"actual"`
}

// NodeInfo represents information about a RabbitMQ node
type NodeInfo struct {
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Running     bool              `json:"running"`
	MemoryUsed  int64             `json:"mem_used"`
	MemoryLimit int64             `json:"mem_limit"`
	DiskFree    int64             `json:"disk_free"`
	Partitions  []string          `json:"partitions"`
	Metadata    map[string]string `json:"metadata"`
}

// QueueInfo represents information about a RabbitMQ queue
type QueueInfo struct {
	Name         string            `json:"name"`
	VHost        string            `json:"vhost"`
	Node         string            `json:"node"`
	Messages     int64             `json:"messages"`
	Consumers    int               `json:"consumers"`
	State        string            `json:"state"`
	Durable      bool              `json:"durable"`
	AutoDelete   bool              `json:"auto_delete"`
	Arguments    map[string]interface{} `json:"arguments"`
}

// ClusterInfo represents information about the RabbitMQ cluster
type ClusterInfo struct {
	Name         string     `json:"name"`
	Nodes        []NodeInfo `json:"nodes"`
	RunningNodes []string   `json:"running_nodes"`
	Partitions   []string   `json:"partitions"`
	AlarmNodes   []string   `json:"alarms"`
}