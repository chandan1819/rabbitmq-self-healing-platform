package executor

import (
	"fmt"
	"time"

	"action-executor/internal/rabbitmq"
	"github.com/sirupsen/logrus"
)

// ActionExecutor executes remediation actions on RabbitMQ clusters
type ActionExecutor struct {
	adminClient *rabbitmq.AdminClient
	logger      *logrus.Logger
}

// NewActionExecutor creates a new action executor
func NewActionExecutor(adminClient *rabbitmq.AdminClient, logger *logrus.Logger) *ActionExecutor {
	return &ActionExecutor{
		adminClient: adminClient,
		logger:      logger,
	}
}

// ExecuteAction executes the specified action
func (ae *ActionExecutor) ExecuteAction(request *ActionRequest) *ActionResult {
	result := &ActionResult{
		ID:              fmt.Sprintf("result_%d", time.Now().Unix()),
		ActionID:        request.ID,
		Status:          StatusRunning,
		StartTime:       time.Now(),
		Details:         make(map[string]interface{}),
		ValidationSteps: []ValidationStep{},
	}

	ae.logger.WithFields(logrus.Fields{
		"action_id":   request.ID,
		"action_type": request.Type,
		"target_nodes": request.TargetNodes,
		"dry_run":     request.DryRun,
	}).Info("Starting action execution")

	// Pre-execution validation
	if err := ae.validatePreConditions(request, result); err != nil {
		ae.completeActionWithError(result, fmt.Sprintf("Pre-condition validation failed: %v", err))
		return result
	}

	// Execute the action based on type
	var err error
	switch request.Type {
	case ActionNodeRestart:
		err = ae.executeNodeRestart(request, result)
	case ActionQueueRebalance:
		err = ae.executeQueueRebalance(request, result)
	case ActionPartitionHeal:
		err = ae.executePartitionHeal(request, result)
	case ActionResourceScale:
		err = ae.executeResourceScale(request, result)
	default:
		err = fmt.Errorf("unsupported action type: %s", request.Type)
	}

	if err != nil {
		ae.completeActionWithError(result, err.Error())
		return result
	}

	// Post-execution validation
	result.Status = StatusValidating
	if err := ae.validatePostConditions(request, result); err != nil {
		ae.completeActionWithError(result, fmt.Sprintf("Post-condition validation failed: %v", err))
		return result
	}

	// Complete successfully
	result.Status = StatusCompleted
	result.Success = true
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Message = "Action completed successfully"

	ae.logger.WithFields(logrus.Fields{
		"action_id": request.ID,
		"duration":  result.Duration,
		"success":   result.Success,
	}).Info("Action execution completed")

	return result
}

// executeNodeRestart performs a graceful node restart
func (ae *ActionExecutor) executeNodeRestart(request *ActionRequest, result *ActionResult) error {
	if len(request.TargetNodes) == 0 {
		return fmt.Errorf("no target nodes specified for restart")
	}

	drainTimeout := ae.getDrainTimeout(request.Parameters)
	
	for _, nodeName := range request.TargetNodes {
		ae.logger.WithField("node", nodeName).Info("Restarting node")
		
		if request.DryRun {
			result.Details[fmt.Sprintf("node_%s_restart", nodeName)] = "dry_run_simulated"
			continue
		}

		// Store rollback information
		nodeInfo, err := ae.adminClient.GetNodeInfo(nodeName)
		if err != nil {
			return fmt.Errorf("failed to get node info for %s: %w", nodeName, err)
		}

		if result.RollbackInfo == nil {
			result.RollbackInfo = &RollbackInfo{
				Required:     true,
				AutoRollback: false,
				RollbackData: make(map[string]interface{}),
				Instructions: []RollbackInstruction{},
			}
		}

		result.RollbackInfo.RollbackData[nodeName] = nodeInfo
		result.RollbackInfo.Instructions = append(result.RollbackInfo.Instructions, RollbackInstruction{
			Step:        len(result.RollbackInfo.Instructions) + 1,
			Action:      "manual_node_recovery",
			Parameters:  map[string]interface{}{"node": nodeName},
			Description: fmt.Sprintf("Manually recover node %s if restart fails", nodeName),
		})

		// Execute the restart
		if err := ae.adminClient.RestartNode(nodeName, drainTimeout); err != nil {
			return fmt.Errorf("failed to restart node %s: %w", nodeName, err)
		}

		result.Details[fmt.Sprintf("node_%s_restart", nodeName)] = "completed"
		
		// Wait for node to come back online
		if err := ae.waitForNodeRecovery(nodeName, 2*time.Minute); err != nil {
			return fmt.Errorf("node %s failed to recover after restart: %w", nodeName, err)
		}
	}

	return nil
}

// executeQueueRebalance performs queue rebalancing
func (ae *ActionExecutor) executeQueueRebalance(request *ActionRequest, result *ActionResult) error {
	sourceNode := ae.getStringParameter(request.Parameters, "source_node", "")
	if sourceNode == "" {
		return fmt.Errorf("source_node parameter is required for queue rebalance")
	}

	targetNodes := ae.getStringSliceParameter(request.Parameters, "target_nodes", request.TargetNodes)
	if len(targetNodes) == 0 {
		return fmt.Errorf("no target nodes specified for rebalance")
	}

	queuePattern := ae.getStringParameter(request.Parameters, "queue_pattern", "*")
	
	ae.logger.WithFields(logrus.Fields{
		"source_node":   sourceNode,
		"target_nodes":  targetNodes,
		"queue_pattern": queuePattern,
	}).Info("Rebalancing queues")

	if request.DryRun {
		result.Details["queue_rebalance"] = "dry_run_simulated"
		return nil
	}

	// Store original queue distribution for rollback
	originalQueues, err := ae.adminClient.GetQueues()
	if err != nil {
		return fmt.Errorf("failed to get current queue distribution: %w", err)
	}

	if result.RollbackInfo == nil {
		result.RollbackInfo = &RollbackInfo{
			Required:     true,
			AutoRollback: true,
			RollbackData: make(map[string]interface{}),
			Instructions: []RollbackInstruction{},
		}
	}

	result.RollbackInfo.RollbackData["original_queues"] = originalQueues
	result.RollbackInfo.Instructions = append(result.RollbackInfo.Instructions, RollbackInstruction{
		Step:        1,
		Action:      "restore_queue_distribution",
		Parameters:  map[string]interface{}{"queues": originalQueues},
		Description: "Restore original queue distribution if rebalance fails",
	})

	// Execute the rebalance
	if err := ae.adminClient.RebalanceQueues(sourceNode, targetNodes, queuePattern); err != nil {
		return fmt.Errorf("failed to rebalance queues: %w", err)
	}

	result.Details["queue_rebalance"] = "completed"
	result.Details["source_node"] = sourceNode
	result.Details["target_nodes"] = targetNodes

	return nil
}

// executePartitionHeal attempts to heal network partitions
func (ae *ActionExecutor) executePartitionHeal(request *ActionRequest, result *ActionResult) error {
	timeout := ae.getTimeoutParameter(request.Parameters, "heal_timeout", 60*time.Second)
	
	ae.logger.WithField("timeout", timeout).Info("Healing network partitions")

	if request.DryRun {
		result.Details["partition_heal"] = "dry_run_simulated"
		return nil
	}

	// Get current cluster status
	clusterInfo, err := ae.adminClient.GetClusterInfo()
	if err != nil {
		return fmt.Errorf("failed to get cluster info: %w", err)
	}

	if len(clusterInfo.Partitions) == 0 {
		result.Details["partition_heal"] = "no_partitions_found"
		return nil
	}

	// Store partition info for rollback
	if result.RollbackInfo == nil {
		result.RollbackInfo = &RollbackInfo{
			Required:     false,
			AutoRollback: false,
			RollbackData: make(map[string]interface{}),
			Instructions: []RollbackInstruction{},
		}
	}

	result.RollbackInfo.RollbackData["partitions_before"] = clusterInfo.Partitions
	result.RollbackInfo.Instructions = append(result.RollbackInfo.Instructions, RollbackInstruction{
		Step:        1,
		Action:      "manual_partition_investigation",
		Parameters:  map[string]interface{}{"partitions": clusterInfo.Partitions},
		Description: "Manually investigate partition cause if healing fails",
	})

	// Execute partition healing
	if err := ae.adminClient.HealPartition(timeout); err != nil {
		return fmt.Errorf("failed to heal partitions: %w", err)
	}

	result.Details["partition_heal"] = "completed"
	result.Details["partitions_healed"] = clusterInfo.Partitions

	return nil
}

// executeResourceScale adjusts resource limits
func (ae *ActionExecutor) executeResourceScale(request *ActionRequest, result *ActionResult) error {
	if len(request.TargetNodes) == 0 {
		return fmt.Errorf("no target nodes specified for resource scaling")
	}

	resourceType := ae.getStringParameter(request.Parameters, "resource_type", "")
	if resourceType == "" {
		return fmt.Errorf("resource_type parameter is required")
	}

	newLimit := ae.getInt64Parameter(request.Parameters, "new_limit", 0)
	if newLimit <= 0 {
		return fmt.Errorf("new_limit parameter must be positive")
	}

	ae.logger.WithFields(logrus.Fields{
		"resource_type": resourceType,
		"new_limit":     newLimit,
		"target_nodes":  request.TargetNodes,
	}).Info("Scaling resources")

	if request.DryRun {
		result.Details["resource_scale"] = "dry_run_simulated"
		return nil
	}

	// Store original limits for rollback
	originalLimits := make(map[string]interface{})
	for _, nodeName := range request.TargetNodes {
		nodeInfo, err := ae.adminClient.GetNodeInfo(nodeName)
		if err != nil {
			return fmt.Errorf("failed to get node info for %s: %w", nodeName, err)
		}
		originalLimits[nodeName] = nodeInfo
	}

	if result.RollbackInfo == nil {
		result.RollbackInfo = &RollbackInfo{
			Required:     true,
			AutoRollback: true,
			RollbackData: make(map[string]interface{}),
			Instructions: []RollbackInstruction{},
		}
	}

	result.RollbackInfo.RollbackData["original_limits"] = originalLimits
	result.RollbackInfo.Instructions = append(result.RollbackInfo.Instructions, RollbackInstruction{
		Step:        1,
		Action:      "restore_resource_limits",
		Parameters:  map[string]interface{}{"limits": originalLimits},
		Description: "Restore original resource limits if scaling fails",
	})

	// Execute resource scaling
	for _, nodeName := range request.TargetNodes {
		if err := ae.adminClient.ScaleResources(nodeName, resourceType, newLimit); err != nil {
			return fmt.Errorf("failed to scale resources on node %s: %w", nodeName, err)
		}
		result.Details[fmt.Sprintf("node_%s_scale", nodeName)] = "completed"
	}

	return nil
}

// Validation methods

func (ae *ActionExecutor) validatePreConditions(request *ActionRequest, result *ActionResult) error {
	// Check cluster connectivity
	step := ValidationStep{
		Name:      "cluster_connectivity",
		Timestamp: time.Now(),
	}
	
	startTime := time.Now()
	clusterInfo, err := ae.adminClient.GetClusterInfo()
	step.Duration = time.Since(startTime)
	
	if err != nil {
		step.Status = "failed"
		step.Message = fmt.Sprintf("Failed to connect to cluster: %v", err)
		result.ValidationSteps = append(result.ValidationSteps, step)
		return err
	}
	
	step.Status = "passed"
	step.Message = "Cluster connectivity verified"
	step.Actual = len(clusterInfo.RunningNodes)
	result.ValidationSteps = append(result.ValidationSteps, step)

	// Validate target nodes exist and are running
	for _, nodeName := range request.TargetNodes {
		nodeStep := ValidationStep{
			Name:      fmt.Sprintf("node_%s_status", nodeName),
			Timestamp: time.Now(),
		}
		
		startTime := time.Now()
		nodeInfo, err := ae.adminClient.GetNodeInfo(nodeName)
		nodeStep.Duration = time.Since(startTime)
		
		if err != nil {
			nodeStep.Status = "failed"
			nodeStep.Message = fmt.Sprintf("Node %s not accessible: %v", nodeName, err)
			result.ValidationSteps = append(result.ValidationSteps, nodeStep)
			return err
		}
		
		if !nodeInfo.Running {
			nodeStep.Status = "failed"
			nodeStep.Message = fmt.Sprintf("Node %s is not running", nodeName)
			result.ValidationSteps = append(result.ValidationSteps, nodeStep)
			return fmt.Errorf("node %s is not running", nodeName)
		}
		
		nodeStep.Status = "passed"
		nodeStep.Message = fmt.Sprintf("Node %s is running and accessible", nodeName)
		nodeStep.Expected = true
		nodeStep.Actual = nodeInfo.Running
		result.ValidationSteps = append(result.ValidationSteps, nodeStep)
	}

	return nil
}

func (ae *ActionExecutor) validatePostConditions(request *ActionRequest, result *ActionResult) error {
	// Wait a moment for changes to propagate
	time.Sleep(5 * time.Second)

	// Validate cluster is still healthy
	step := ValidationStep{
		Name:      "post_execution_cluster_health",
		Timestamp: time.Now(),
	}
	
	startTime := time.Now()
	clusterInfo, err := ae.adminClient.GetClusterInfo()
	step.Duration = time.Since(startTime)
	
	if err != nil {
		step.Status = "failed"
		step.Message = fmt.Sprintf("Cluster health check failed: %v", err)
		result.ValidationSteps = append(result.ValidationSteps, step)
		return err
	}
	
	// Check if we have any new alarms
	if len(clusterInfo.AlarmNodes) > 0 {
		step.Status = "warning"
		step.Message = fmt.Sprintf("Cluster has active alarms on nodes: %v", clusterInfo.AlarmNodes)
		step.Actual = clusterInfo.AlarmNodes
	} else {
		step.Status = "passed"
		step.Message = "Cluster is healthy with no active alarms"
		step.Actual = []string{}
	}
	
	step.Expected = []string{}
	result.ValidationSteps = append(result.ValidationSteps, step)

	return nil
}

// Helper methods

func (ae *ActionExecutor) completeActionWithError(result *ActionResult, message string) {
	result.Status = StatusFailed
	result.Success = false
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	result.Message = message

	ae.logger.WithFields(logrus.Fields{
		"action_id": result.ActionID,
		"duration":  result.Duration,
		"error":     message,
	}).Error("Action execution failed")
}

func (ae *ActionExecutor) waitForNodeRecovery(nodeName string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	
	for time.Now().Before(deadline) {
		nodeInfo, err := ae.adminClient.GetNodeInfo(nodeName)
		if err == nil && nodeInfo.Running {
			return nil
		}
		
		time.Sleep(5 * time.Second)
	}
	
	return fmt.Errorf("node %s did not recover within %v", nodeName, timeout)
}

func (ae *ActionExecutor) getDrainTimeout(params map[string]interface{}) time.Duration {
	if timeout, ok := params["drain_timeout"]; ok {
		if timeoutStr, ok := timeout.(string); ok {
			if duration, err := time.ParseDuration(timeoutStr); err == nil {
				return duration
			}
		}
	}
	return 30 * time.Second // default
}

func (ae *ActionExecutor) getStringParameter(params map[string]interface{}, key, defaultValue string) string {
	if value, ok := params[key]; ok {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return defaultValue
}

func (ae *ActionExecutor) getStringSliceParameter(params map[string]interface{}, key string, defaultValue []string) []string {
	if value, ok := params[key]; ok {
		if slice, ok := value.([]interface{}); ok {
			result := make([]string, len(slice))
			for i, item := range slice {
				if str, ok := item.(string); ok {
					result[i] = str
				}
			}
			return result
		}
	}
	return defaultValue
}

func (ae *ActionExecutor) getInt64Parameter(params map[string]interface{}, key string, defaultValue int64) int64 {
	if value, ok := params[key]; ok {
		if num, ok := value.(float64); ok {
			return int64(num)
		}
		if num, ok := value.(int64); ok {
			return num
		}
	}
	return defaultValue
}

func (ae *ActionExecutor) getTimeoutParameter(params map[string]interface{}, key string, defaultValue time.Duration) time.Duration {
	if value, ok := params[key]; ok {
		if timeoutStr, ok := value.(string); ok {
			if duration, err := time.ParseDuration(timeoutStr); err == nil {
				return duration
			}
		}
	}
	return defaultValue
}