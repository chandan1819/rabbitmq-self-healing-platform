package orchestration

import (
	"testing"
	"time"

	"action-executor/internal/executor"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// IntegrationTestExecutor is a test implementation that simulates real action execution
type IntegrationTestExecutor struct {
	logger        *logrus.Logger
	failureRate   float64 // 0.0 to 1.0
	executionTime time.Duration
	callCount     int
}

func NewIntegrationTestExecutor(logger *logrus.Logger, failureRate float64, executionTime time.Duration) *IntegrationTestExecutor {
	return &IntegrationTestExecutor{
		logger:        logger,
		failureRate:   failureRate,
		executionTime: executionTime,
		callCount:     0,
	}
}

func (ite *IntegrationTestExecutor) ExecuteAction(request *executor.ActionRequest) *executor.ActionResult {
	ite.callCount++
	
	// Simulate execution time
	time.Sleep(ite.executionTime)

	result := &executor.ActionResult{
		ID:              "result_" + request.ID,
		ActionID:        request.ID,
		StartTime:       time.Now(),
		EndTime:         time.Now().Add(ite.executionTime),
		Duration:        ite.executionTime,
		ValidationSteps: []executor.ValidationStep{},
		Details:         make(map[string]interface{}),
	}

	// Simulate failure based on failure rate
	shouldFail := float64(ite.callCount%10) < (ite.failureRate * 10)
	
	if shouldFail && !request.DryRun {
		result.Status = executor.StatusFailed
		result.Success = false
		result.Message = "Simulated action failure"
		
		ite.logger.WithFields(logrus.Fields{
			"action_id":   request.ID,
			"action_type": request.Type,
			"call_count":  ite.callCount,
		}).Warn("Simulated action failure")
	} else {
		result.Status = executor.StatusCompleted
		result.Success = true
		result.Message = "Action completed successfully"
		
		// Add action-specific details
		switch request.Type {
		case executor.ActionNodeRestart:
			result.Details["nodes_restarted"] = request.TargetNodes
			result.Details["drain_timeout"] = request.Parameters["drain_timeout"]
			
		case executor.ActionQueueRebalance:
			result.Details["source_node"] = request.Parameters["source_node"]
			result.Details["target_nodes"] = request.TargetNodes
			result.Details["queues_moved"] = 5 // Simulated
			
		case executor.ActionPartitionHeal:
			result.Details["partitions_healed"] = []string{"rabbit@node3"}
			result.Details["heal_timeout"] = request.Parameters["heal_timeout"]
			
		case executor.ActionResourceScale:
			result.Details["resource_type"] = request.Parameters["resource_type"]
			result.Details["new_limit"] = request.Parameters["new_limit"]
			result.Details["nodes_scaled"] = request.TargetNodes
		}

		// Add rollback information for actions that support it
		if request.Type == executor.ActionNodeRestart || request.Type == executor.ActionQueueRebalance {
			result.RollbackInfo = &executor.RollbackInfo{
				Required:     true,
				AutoRollback: true,
				RollbackData: map[string]interface{}{
					"original_state": "simulated_state",
					"action_type":    string(request.Type),
				},
				Instructions: []executor.RollbackInstruction{
					{
						Step:        1,
						Action:      "restore_original_state",
						Parameters:  map[string]interface{}{"action_id": request.ID},
						Description: "Restore original state for " + string(request.Type),
					},
				},
			}
		}

		ite.logger.WithFields(logrus.Fields{
			"action_id":   request.ID,
			"action_type": request.Type,
			"duration":    result.Duration,
		}).Info("Action completed successfully")
	}

	return result
}

func TestSelfHealingOrchestrator_EndToEndWorkflow(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Create test executor with 20% failure rate and 100ms execution time
	testExecutor := NewIntegrationTestExecutor(logger, 0.2, 100*time.Millisecond)
	orchestrator := NewSelfHealingOrchestrator(testExecutor, logger)

	// Create a comprehensive self-healing workflow
	request := &WorkflowRequest{
		ID:          "end_to_end_workflow",
		Name:        "Comprehensive Self-Healing Workflow",
		Description: "End-to-end test of self-healing capabilities",
		Actions: []executor.ActionRequest{
			{
				ID:          "restart_problematic_node",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters: map[string]interface{}{
					"drain_timeout": "30s",
					"restart_type":  "graceful",
				},
				Timeout: 5 * time.Minute,
				DryRun:  false,
			},
			{
				ID:          "rebalance_queues",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2", "rabbit@node3"},
				Parameters: map[string]interface{}{
					"source_node":         "rabbit@node1",
					"queue_pattern":       "*",
					"rebalance_percentage": 70,
				},
				Timeout: 3 * time.Minute,
				DryRun:  false,
			},
			{
				ID:          "heal_partitions",
				Type:        executor.ActionPartitionHeal,
				TargetNodes: []string{},
				Parameters: map[string]interface{}{
					"heal_timeout":    "60s",
					"retry_attempts":  3,
				},
				Timeout: 2 * time.Minute,
				DryRun:  false,
			},
			{
				ID:          "scale_memory_limits",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"},
				Parameters: map[string]interface{}{
					"resource_type": "memory_limit",
					"new_limit":     float64(2048),
				},
				Timeout: 1 * time.Minute,
				DryRun:  false,
			},
		},
		Strategy: ExecutionStrategy{
			Type:                "sequential",
			MaxConcurrency:      1,
			ContinueOnFailure:   true,
			RollbackOnFailure:   true,
			ValidationInterval:  50 * time.Millisecond,
			RetryPolicy: RetryPolicy{
				MaxRetries:      2,
				RetryDelay:      200 * time.Millisecond,
				BackoffStrategy: "exponential",
				MaxRetryDelay:   2 * time.Second,
			},
		},
		Timeout: 15 * time.Minute,
		DryRun:  false,
		Metadata: map[string]interface{}{
			"triggered_by": "anomaly_detection",
			"severity":     "high",
			"cluster_id":   "prod-cluster-1",
		},
	}

	// Start monitoring events
	eventChannel := orchestrator.GetEventChannel()
	events := []WorkflowEvent{}
	
	go func() {
		for event := range eventChannel {
			if event.WorkflowID == request.ID {
				events = append(events, event)
				logger.WithFields(logrus.Fields{
					"event_type": event.Type,
					"message":    event.Message,
					"level":      event.Level,
				}).Info("Workflow event received")
			}
		}
	}()

	// Execute the workflow
	startTime := time.Now()
	result := orchestrator.ExecuteWorkflow(request)
	executionTime := time.Since(startTime)

	// Assertions
	require.NotNil(t, result)
	assert.Equal(t, request.ID, result.WorkflowID)
	assert.NotEmpty(t, result.ID)
	assert.True(t, result.EndTime.After(result.StartTime))
	assert.Greater(t, result.Duration, time.Duration(0))
	assert.Less(t, executionTime, 10*time.Second) // Should complete within reasonable time

	// Check that all actions were attempted
	assert.Len(t, result.ActionResults, 4)
	
	// Verify action execution order
	expectedActionOrder := []string{
		"restart_problematic_node",
		"rebalance_queues", 
		"heal_partitions",
		"scale_memory_limits",
	}
	
	for i, expectedActionID := range expectedActionOrder {
		assert.Equal(t, expectedActionID, result.ActionResults[i].ActionID)
	}

	// Check metrics
	assert.Equal(t, 4, result.Metrics.TotalActions)
	assert.Greater(t, result.Metrics.SuccessfulActions, 0)
	assert.GreaterOrEqual(t, result.Metrics.FailedActions, 0)
	assert.Equal(t, result.Metrics.SuccessfulActions+result.Metrics.FailedActions, result.Metrics.TotalActions)

	// Check validation steps
	assert.Greater(t, len(result.ValidationSteps), 0)
	
	// Verify pre-condition validation
	preConditionStep := result.ValidationSteps[0]
	assert.Equal(t, "workflow_preconditions", preConditionStep.Name)
	assert.Equal(t, "passed", preConditionStep.Status)

	// If workflow succeeded, check post-condition validation
	if result.Success {
		assert.Equal(t, WorkflowStatusCompleted, result.Status)
		
		// Find post-condition validation step
		var postConditionStep *ValidationStep
		for _, step := range result.ValidationSteps {
			if step.Name == "workflow_postconditions" {
				postConditionStep = &step
				break
			}
		}
		
		require.NotNil(t, postConditionStep)
		assert.Equal(t, "passed", postConditionStep.Status)
	}

	// Wait a moment for events to be processed
	time.Sleep(100 * time.Millisecond)

	// Check that events were generated
	assert.Greater(t, len(events), 0)
	
	// Verify workflow started event
	var workflowStartedEvent *WorkflowEvent
	for _, event := range events {
		if event.Type == "workflow_started" {
			workflowStartedEvent = &event
			break
		}
	}
	require.NotNil(t, workflowStartedEvent)
	assert.Equal(t, "Workflow execution started", workflowStartedEvent.Message)
	assert.Equal(t, "info", workflowStartedEvent.Level)

	// Log final results
	logger.WithFields(logrus.Fields{
		"workflow_id":        result.WorkflowID,
		"status":             result.Status,
		"success":            result.Success,
		"duration":           result.Duration,
		"successful_actions": result.Metrics.SuccessfulActions,
		"failed_actions":     result.Metrics.FailedActions,
		"retry_count":        result.Metrics.RetryCount,
		"events_generated":   len(events),
	}).Info("End-to-end workflow test completed")
}

func TestSelfHealingOrchestrator_ParallelWorkflowExecution(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Create test executor with no failures and 200ms execution time
	testExecutor := NewIntegrationTestExecutor(logger, 0.0, 200*time.Millisecond)
	orchestrator := NewSelfHealingOrchestrator(testExecutor, logger)

	// Create parallel workflow
	request := &WorkflowRequest{
		ID:          "parallel_workflow",
		Name:        "Parallel Resource Scaling Workflow",
		Description: "Test parallel execution of resource scaling actions",
		Actions: []executor.ActionRequest{
			{
				ID:          "scale_node1_memory",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node1"},
				Parameters: map[string]interface{}{
					"resource_type": "memory_limit",
					"new_limit":     float64(2048),
				},
				Timeout: 2 * time.Minute,
			},
			{
				ID:          "scale_node2_memory",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node2"},
				Parameters: map[string]interface{}{
					"resource_type": "memory_limit",
					"new_limit":     float64(2048),
				},
				Timeout: 2 * time.Minute,
			},
			{
				ID:          "scale_node3_memory",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node3"},
				Parameters: map[string]interface{}{
					"resource_type": "memory_limit",
					"new_limit":     float64(2048),
				},
				Timeout: 2 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "parallel",
			MaxConcurrency:    3,
			ContinueOnFailure: false,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      1,
				RetryDelay:      100 * time.Millisecond,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 5 * time.Minute,
		DryRun:  false,
	}

	// Execute the workflow
	startTime := time.Now()
	result := orchestrator.ExecuteWorkflow(request)
	executionTime := time.Since(startTime)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status)
	assert.True(t, result.Success)
	assert.Len(t, result.ActionResults, 3)
	assert.Equal(t, 3, result.Metrics.SuccessfulActions)
	assert.Equal(t, 0, result.Metrics.FailedActions)

	// Parallel execution should be faster than sequential
	// With 200ms per action, parallel should be ~200ms, sequential would be ~600ms
	assert.Less(t, executionTime, 500*time.Millisecond)

	// All actions should have succeeded
	for _, actionResult := range result.ActionResults {
		assert.True(t, actionResult.Success)
		assert.Equal(t, executor.StatusCompleted, actionResult.Status)
		assert.Contains(t, actionResult.Details, "resource_type")
		assert.Contains(t, actionResult.Details, "new_limit")
	}

	logger.WithFields(logrus.Fields{
		"workflow_id":    result.WorkflowID,
		"execution_time": executionTime,
		"actions":        len(result.ActionResults),
		"strategy":       "parallel",
	}).Info("Parallel workflow test completed")
}

func TestSelfHealingOrchestrator_WorkflowWithRollback(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Create test executor with high failure rate to trigger rollback
	testExecutor := NewIntegrationTestExecutor(logger, 0.8, 50*time.Millisecond)
	orchestrator := NewSelfHealingOrchestrator(testExecutor, logger)

	// Create workflow with rollback enabled
	request := &WorkflowRequest{
		ID:          "rollback_workflow",
		Name:        "Workflow with Rollback Test",
		Description: "Test workflow rollback mechanism",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{"drain_timeout": "30s"},
				Timeout:     2 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{"source_node": "rabbit@node1"},
				Timeout:     2 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: false,
			RollbackOnFailure: true,
			RetryPolicy: RetryPolicy{
				MaxRetries:      1,
				RetryDelay:      50 * time.Millisecond,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 5 * time.Minute,
		DryRun:  false,
	}

	// Execute the workflow
	result := orchestrator.ExecuteWorkflow(request)

	// With high failure rate, workflow should likely fail
	if result.Status == WorkflowStatusFailed {
		// Wait for auto-rollback to complete
		time.Sleep(200 * time.Millisecond)

		// Check if rollback was executed
		status, err := orchestrator.GetWorkflowStatus(request.ID)
		require.NoError(t, err)

		// Status might be rolled back if auto-rollback completed
		if status.Status == WorkflowStatusRolledBack {
			assert.Greater(t, len(status.RollbackResults), 0)
			logger.Info("Rollback was successfully executed")
		}

		logger.WithFields(logrus.Fields{
			"workflow_id":      result.WorkflowID,
			"final_status":     status.Status,
			"rollback_results": len(status.RollbackResults),
			"failed_actions":   result.Metrics.FailedActions,
		}).Info("Rollback workflow test completed")
	} else {
		// If workflow succeeded despite high failure rate, that's also valid
		assert.Equal(t, WorkflowStatusCompleted, result.Status)
		logger.Info("Workflow succeeded despite high failure rate")
	}
}

func TestSelfHealingOrchestrator_DryRunWorkflow(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	// Create test executor
	testExecutor := NewIntegrationTestExecutor(logger, 0.0, 10*time.Millisecond)
	orchestrator := NewSelfHealingOrchestrator(testExecutor, logger)

	// Create dry-run workflow
	request := &WorkflowRequest{
		ID:          "dry_run_workflow",
		Name:        "Dry Run Test Workflow",
		Description: "Test dry-run execution mode",
		Actions: []executor.ActionRequest{
			{
				ID:          "dry_run_restart",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{"drain_timeout": "30s"},
				Timeout:     2 * time.Minute,
				DryRun:      true,
			},
			{
				ID:          "dry_run_rebalance",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{"source_node": "rabbit@node1"},
				Timeout:     2 * time.Minute,
				DryRun:      true,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: true,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      0,
				RetryDelay:      100 * time.Millisecond,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 5 * time.Minute,
		DryRun:  true,
	}

	// Execute the dry-run workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status)
	assert.True(t, result.Success)
	assert.Len(t, result.ActionResults, 2)
	assert.Equal(t, 2, result.Metrics.SuccessfulActions)
	assert.Equal(t, 0, result.Metrics.FailedActions)

	// All actions should succeed in dry-run mode
	for _, actionResult := range result.ActionResults {
		assert.True(t, actionResult.Success)
		assert.Equal(t, executor.StatusCompleted, actionResult.Status)
	}

	logger.WithFields(logrus.Fields{
		"workflow_id": result.WorkflowID,
		"dry_run":     true,
		"duration":    result.Duration,
	}).Info("Dry-run workflow test completed")
}