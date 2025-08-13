package orchestration

import (
	"testing"
	"time"

	"action-executor/internal/executor"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockActionExecutor is a mock implementation of the ActionExecutor
type MockActionExecutor struct {
	mock.Mock
}

func (m *MockActionExecutor) ExecuteAction(request *executor.ActionRequest) *executor.ActionResult {
	args := m.Called(request)
	return args.Get(0).(*executor.ActionResult)
}

func TestSelfHealingOrchestrator_ExecuteWorkflow_Sequential(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses
	action1Result := &executor.ActionResult{
		ID:       "result_1",
		ActionID: "action_1",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 2 * time.Second,
		Message:  "Action 1 completed",
	}

	action2Result := &executor.ActionResult{
		ID:       "result_2",
		ActionID: "action_2",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 3 * time.Second,
		Message:  "Action 2 completed",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(action1Result)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_2"
	})).Return(action2Result)

	// Create workflow request
	request := &WorkflowRequest{
		ID:          "test_workflow_1",
		Name:        "Test Sequential Workflow",
		Description: "Test workflow for sequential execution",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{"drain_timeout": "30s"},
				Timeout:     5 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2", "rabbit@node3"},
				Parameters:  map[string]interface{}{"source_node": "rabbit@node1"},
				Timeout:     3 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: false,
			RollbackOnFailure: true,
			RetryPolicy: RetryPolicy{
				MaxRetries:      2,
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "exponential",
				MaxRetryDelay:   10 * time.Second,
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status)
	assert.True(t, result.Success)
	assert.Len(t, result.ActionResults, 2)
	assert.Equal(t, 2, result.Metrics.SuccessfulActions)
	assert.Equal(t, 0, result.Metrics.FailedActions)
	assert.Greater(t, len(result.ValidationSteps), 0)

	// Verify actions were executed in order
	assert.Equal(t, "action_1", result.ActionResults[0].ActionID)
	assert.Equal(t, "action_2", result.ActionResults[1].ActionID)

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_ExecuteWorkflow_Parallel(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses
	action1Result := &executor.ActionResult{
		ID:       "result_1",
		ActionID: "action_1",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 2 * time.Second,
		Message:  "Action 1 completed",
	}

	action2Result := &executor.ActionResult{
		ID:       "result_2",
		ActionID: "action_2",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 1 * time.Second,
		Message:  "Action 2 completed",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(action1Result)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_2"
	})).Return(action2Result)

	// Create workflow request
	request := &WorkflowRequest{
		ID:          "test_workflow_parallel",
		Name:        "Test Parallel Workflow",
		Description: "Test workflow for parallel execution",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{"resource_type": "memory", "new_limit": 2048},
				Timeout:     5 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionResourceScale,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{"resource_type": "memory", "new_limit": 2048},
				Timeout:     5 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "parallel",
			MaxConcurrency:    2,
			ContinueOnFailure: false,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      1,
				RetryDelay:      500 * time.Millisecond,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status)
	assert.True(t, result.Success)
	assert.Len(t, result.ActionResults, 2)
	assert.Equal(t, 2, result.Metrics.SuccessfulActions)
	assert.Equal(t, 0, result.Metrics.FailedActions)

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_ExecuteWorkflow_WithFailure(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses - first action fails, second succeeds
	action1Result := &executor.ActionResult{
		ID:       "result_1",
		ActionID: "action_1",
		Status:   executor.StatusFailed,
		Success:  false,
		Duration: 1 * time.Second,
		Message:  "Action 1 failed",
	}

	action2Result := &executor.ActionResult{
		ID:       "result_2",
		ActionID: "action_2",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 2 * time.Second,
		Message:  "Action 2 completed",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(action1Result)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_2"
	})).Return(action2Result)

	// Create workflow request with continue on failure
	request := &WorkflowRequest{
		ID:          "test_workflow_failure",
		Name:        "Test Workflow with Failure",
		Description: "Test workflow handling failure",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{},
				Timeout:     3 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: true,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      0, // No retries for this test
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status) // Should complete despite failure
	assert.True(t, result.Success)                          // Should succeed overall due to continue on failure
	assert.Len(t, result.ActionResults, 2)
	assert.Equal(t, 1, result.Metrics.SuccessfulActions)
	assert.Equal(t, 1, result.Metrics.FailedActions)

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_ExecuteWorkflow_StopOnFailure(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses - first action fails
	action1Result := &executor.ActionResult{
		ID:       "result_1",
		ActionID: "action_1",
		Status:   executor.StatusFailed,
		Success:  false,
		Duration: 1 * time.Second,
		Message:  "Action 1 failed",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(action1Result)

	// Create workflow request without continue on failure
	request := &WorkflowRequest{
		ID:          "test_workflow_stop_on_failure",
		Name:        "Test Workflow Stop on Failure",
		Description: "Test workflow stopping on failure",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{},
				Timeout:     3 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: false,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      0,
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusFailed, result.Status)
	assert.False(t, result.Success)
	assert.Len(t, result.ActionResults, 1) // Should stop after first failure
	assert.Equal(t, 0, result.Metrics.SuccessfulActions)
	assert.Equal(t, 1, result.Metrics.FailedActions)

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_ExecuteWorkflow_WithRetry(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses - fail first two attempts, succeed on third
	failResult := &executor.ActionResult{
		ID:       "result_fail",
		ActionID: "action_1",
		Status:   executor.StatusFailed,
		Success:  false,
		Duration: 500 * time.Millisecond,
		Message:  "Action failed",
	}

	successResult := &executor.ActionResult{
		ID:       "result_success",
		ActionID: "action_1",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 1 * time.Second,
		Message:  "Action succeeded",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(failResult).Times(2)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(successResult).Once()

	// Create workflow request with retry policy
	request := &WorkflowRequest{
		ID:          "test_workflow_retry",
		Name:        "Test Workflow with Retry",
		Description: "Test workflow retry mechanism",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionPartitionHeal,
				TargetNodes: []string{},
				Parameters:  map[string]interface{}{"heal_timeout": "60s"},
				Timeout:     5 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: false,
			RollbackOnFailure: false,
			RetryPolicy: RetryPolicy{
				MaxRetries:      2,
				RetryDelay:      100 * time.Millisecond, // Short delay for test
				BackoffStrategy: "fixed",
				MaxRetryDelay:   1 * time.Second,
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow
	result := orchestrator.ExecuteWorkflow(request)

	// Assertions
	assert.Equal(t, WorkflowStatusCompleted, result.Status)
	assert.True(t, result.Success)
	assert.Len(t, result.ActionResults, 1)
	assert.Equal(t, 1, result.Metrics.SuccessfulActions)
	assert.Equal(t, 0, result.Metrics.FailedActions)
	assert.Equal(t, 2, result.Metrics.RetryCount) // Should have retried twice

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_RollbackWorkflow(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Setup mock responses for original actions
	action1Result := &executor.ActionResult{
		ID:       "result_1",
		ActionID: "action_1",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 2 * time.Second,
		Message:  "Action 1 completed",
	}

	action2Result := &executor.ActionResult{
		ID:       "result_2",
		ActionID: "action_2",
		Status:   executor.StatusFailed,
		Success:  false,
		Duration: 1 * time.Second,
		Message:  "Action 2 failed",
	}

	// Setup mock responses for rollback actions
	rollbackResult := &executor.ActionResult{
		ID:       "rollback_result",
		ActionID: "rollback_action_1",
		Status:   executor.StatusCompleted,
		Success:  true,
		Duration: 1 * time.Second,
		Message:  "Rollback completed",
	}

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_1"
	})).Return(action1Result)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "action_2"
	})).Return(action2Result)

	mockExecutor.On("ExecuteAction", mock.MatchedBy(func(req *executor.ActionRequest) bool {
		return req.ID == "rollback_action_1"
	})).Return(rollbackResult)

	// Create workflow request with rollback enabled
	request := &WorkflowRequest{
		ID:          "test_workflow_rollback",
		Name:        "Test Workflow with Rollback",
		Description: "Test workflow rollback mechanism",
		Actions: []executor.ActionRequest{
			{
				ID:          "action_1",
				Type:        executor.ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
			},
			{
				ID:          "action_2",
				Type:        executor.ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{},
				Timeout:     3 * time.Minute,
			},
		},
		Strategy: ExecutionStrategy{
			Type:              "sequential",
			ContinueOnFailure: false,
			RollbackOnFailure: true,
			RetryPolicy: RetryPolicy{
				MaxRetries:      0,
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "fixed",
			},
		},
		Timeout: 10 * time.Minute,
		DryRun:  false,
	}

	// Execute workflow (should fail and trigger rollback)
	result := orchestrator.ExecuteWorkflow(request)

	// Wait a moment for auto-rollback to complete
	time.Sleep(100 * time.Millisecond)

	// Assertions
	assert.Equal(t, WorkflowStatusFailed, result.Status)
	assert.False(t, result.Success)

	// Check workflow status after rollback
	status, err := orchestrator.GetWorkflowStatus(request.ID)
	require.NoError(t, err)
	
	// The status might be rolled back if auto-rollback completed
	assert.Contains(t, []WorkflowStatus{WorkflowStatusFailed, WorkflowStatusRolledBack}, status.Status)

	mockExecutor.AssertExpectations(t)
}

func TestSelfHealingOrchestrator_ValidateWorkflowPreconditions(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	tests := []struct {
		name        string
		request     *WorkflowRequest
		expectError bool
	}{
		{
			name: "valid workflow",
			request: &WorkflowRequest{
				ID:   "valid_workflow",
				Name: "Valid Workflow",
				Actions: []executor.ActionRequest{
					{
						ID:          "action_1",
						Type:        executor.ActionNodeRestart,
						TargetNodes: []string{"rabbit@node1"},
					},
				},
			},
			expectError: false,
		},
		{
			name: "no actions",
			request: &WorkflowRequest{
				ID:      "no_actions_workflow",
				Name:    "No Actions Workflow",
				Actions: []executor.ActionRequest{},
			},
			expectError: true,
		},
		{
			name: "action missing ID",
			request: &WorkflowRequest{
				ID:   "missing_id_workflow",
				Name: "Missing ID Workflow",
				Actions: []executor.ActionRequest{
					{
						ID:          "", // Missing ID
						Type:        executor.ActionNodeRestart,
						TargetNodes: []string{"rabbit@node1"},
					},
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			execution := &WorkflowExecution{
				Request: tt.request,
				Result: &WorkflowResult{
					ValidationSteps: []ValidationStep{},
				},
			}

			err := orchestrator.validateWorkflowPreconditions(execution)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.Greater(t, len(execution.Result.ValidationSteps), 0)
		})
	}
}

func TestSelfHealingOrchestrator_CalculateRetryDelay(t *testing.T) {
	logger := logrus.New()
	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	tests := []struct {
		name     string
		policy   RetryPolicy
		attempt  int
		expected time.Duration
	}{
		{
			name: "fixed backoff",
			policy: RetryPolicy{
				RetryDelay:      2 * time.Second,
				BackoffStrategy: "fixed",
				MaxRetryDelay:   10 * time.Second,
			},
			attempt:  3,
			expected: 2 * time.Second,
		},
		{
			name: "exponential backoff",
			policy: RetryPolicy{
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "exponential",
				MaxRetryDelay:   10 * time.Second,
			},
			attempt:  3,
			expected: 4 * time.Second, // 1 * 2^(3-1) = 4
		},
		{
			name: "exponential backoff with max limit",
			policy: RetryPolicy{
				RetryDelay:      2 * time.Second,
				BackoffStrategy: "exponential",
				MaxRetryDelay:   5 * time.Second,
			},
			attempt:  4,
			expected: 5 * time.Second, // Would be 16s, but capped at 5s
		},
		{
			name: "linear backoff",
			policy: RetryPolicy{
				RetryDelay:      1 * time.Second,
				BackoffStrategy: "linear",
				MaxRetryDelay:   10 * time.Second,
			},
			attempt:  3,
			expected: 3 * time.Second, // 1 * 3 = 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := orchestrator.calculateRetryDelay(tt.policy, tt.attempt)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSelfHealingOrchestrator_GetWorkflowStatus(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Test getting status of non-existent workflow
	_, err := orchestrator.GetWorkflowStatus("non_existent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	// Add a workflow to test status retrieval
	request := &WorkflowRequest{
		ID:      "test_status_workflow",
		Name:    "Test Status Workflow",
		Actions: []executor.ActionRequest{},
		Strategy: ExecutionStrategy{
			Type: "sequential",
		},
	}

	result := &WorkflowResult{
		ID:         "result_1",
		WorkflowID: request.ID,
		Status:     WorkflowStatusRunning,
		StartTime:  time.Now(),
	}

	execution := &WorkflowExecution{
		Request: request,
		Result:  result,
	}

	orchestrator.activeWorkflows[request.ID] = execution

	// Test getting status of existing workflow
	status, err := orchestrator.GetWorkflowStatus(request.ID)
	assert.NoError(t, err)
	assert.Equal(t, WorkflowStatusRunning, status.Status)
	assert.Equal(t, request.ID, status.WorkflowID)
}

func TestSelfHealingOrchestrator_EventChannel(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	mockExecutor := new(MockActionExecutor)
	orchestrator := NewSelfHealingOrchestrator(mockExecutor, logger)

	// Get event channel
	eventChannel := orchestrator.GetEventChannel()
	assert.NotNil(t, eventChannel)

	// Emit an event
	orchestrator.emitEvent("test_workflow", "test_event", "Test message", "info", map[string]interface{}{
		"test_key": "test_value",
	})

	// Check if event was received
	select {
	case event := <-eventChannel:
		assert.Equal(t, "test_workflow", event.WorkflowID)
		assert.Equal(t, "test_event", event.Type)
		assert.Equal(t, "Test message", event.Message)
		assert.Equal(t, "info", event.Level)
		assert.Equal(t, "test_value", event.Data["test_key"])
	case <-time.After(1 * time.Second):
		t.Fatal("Expected event was not received")
	}
}