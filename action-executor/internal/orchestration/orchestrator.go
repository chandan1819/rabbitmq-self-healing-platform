package orchestration

import (
	"fmt"
	"sync"
	"time"

	"action-executor/internal/executor"
	"github.com/sirupsen/logrus"
)

// SelfHealingOrchestrator coordinates self-healing workflows
type SelfHealingOrchestrator struct {
	actionExecutor  *executor.ActionExecutor
	logger          *logrus.Logger
	activeWorkflows map[string]*WorkflowExecution
	mutex           sync.RWMutex
	eventChannel    chan WorkflowEvent
	healthChecks    []HealthCheck
}

// WorkflowExecution represents an active workflow execution
type WorkflowExecution struct {
	Request       *WorkflowRequest
	Result        *WorkflowResult
	CurrentAction int
	StartTime     time.Time
	Context       map[string]interface{}
	CancelFunc    func()
	RollbackPlan  *RollbackPlan
}

// NewSelfHealingOrchestrator creates a new orchestrator
func NewSelfHealingOrchestrator(actionExecutor *executor.ActionExecutor, logger *logrus.Logger) *SelfHealingOrchestrator {
	return &SelfHealingOrchestrator{
		actionExecutor:  actionExecutor,
		logger:          logger,
		activeWorkflows: make(map[string]*WorkflowExecution),
		eventChannel:    make(chan WorkflowEvent, 100),
		healthChecks:    []HealthCheck{},
	}
}

// ExecuteWorkflow executes a self-healing workflow
func (sho *SelfHealingOrchestrator) ExecuteWorkflow(request *WorkflowRequest) *WorkflowResult {
	sho.mutex.Lock()
	defer sho.mutex.Unlock()

	result := &WorkflowResult{
		ID:              fmt.Sprintf("result_%d", time.Now().Unix()),
		WorkflowID:      request.ID,
		Status:          WorkflowStatusRunning,
		StartTime:       time.Now(),
		ActionResults:   []executor.ActionResult{},
		RollbackResults: []executor.ActionResult{},
		ValidationSteps: []ValidationStep{},
		Metrics: WorkflowMetrics{
			TotalActions: len(request.Actions),
		},
	}

	execution := &WorkflowExecution{
		Request:   request,
		Result:    result,
		StartTime: time.Now(),
		Context:   make(map[string]interface{}),
	}

	sho.activeWorkflows[request.ID] = execution

	sho.logger.WithFields(logrus.Fields{
		"workflow_id":   request.ID,
		"workflow_name": request.Name,
		"action_count":  len(request.Actions),
		"strategy":      request.Strategy.Type,
		"dry_run":       request.DryRun,
	}).Info("Starting workflow execution")

	sho.emitEvent(request.ID, "workflow_started", "Workflow execution started", "info", nil)

	// Pre-execution validation
	if err := sho.validateWorkflowPreconditions(execution); err != nil {
		sho.completeWorkflowWithError(execution, fmt.Sprintf("Pre-condition validation failed: %v", err))
		return result
	}

	// Create rollback plan
	if request.Strategy.RollbackOnFailure {
		execution.RollbackPlan = sho.createRollbackPlan(request)
	}

	// Execute actions based on strategy
	var err error
	switch request.Strategy.Type {
	case "sequential":
		err = sho.executeSequential(execution)
	case "parallel":
		err = sho.executeParallel(execution)
	case "conditional":
		err = sho.executeConditional(execution)
	default:
		err = fmt.Errorf("unsupported execution strategy: %s", request.Strategy.Type)
	}

	if err != nil {
		sho.handleWorkflowFailure(execution, err)
		return result
	}

	// Post-execution validation
	if err := sho.validateWorkflowPostconditions(execution); err != nil {
		sho.handleWorkflowFailure(execution, fmt.Errorf("post-condition validation failed: %v", err))
		return result
	}

	// Complete successfully
	sho.completeWorkflowSuccessfully(execution)
	return result
}

// executeSequential executes actions one by one
func (sho *SelfHealingOrchestrator) executeSequential(execution *WorkflowExecution) error {
	for i, actionRequest := range execution.Request.Actions {
		execution.CurrentAction = i

		sho.logger.WithFields(logrus.Fields{
			"workflow_id": execution.Request.ID,
			"action_id":   actionRequest.ID,
			"action_type": actionRequest.Type,
			"step":        fmt.Sprintf("%d/%d", i+1, len(execution.Request.Actions)),
		}).Info("Executing action")

		sho.emitEvent(execution.Request.ID, "action_started", 
			fmt.Sprintf("Starting action %s (%d/%d)", actionRequest.ID, i+1, len(execution.Request.Actions)), 
			"info", map[string]interface{}{
				"action_id":   actionRequest.ID,
				"action_type": actionRequest.Type,
			})

		result := sho.executeActionWithRetry(execution, &actionRequest)
		execution.Result.ActionResults = append(execution.Result.ActionResults, *result)

		if !result.Success {
			execution.Result.Metrics.FailedActions++
			
			if !execution.Request.Strategy.ContinueOnFailure {
				return fmt.Errorf("action %s failed: %s", actionRequest.ID, result.Message)
			}
			
			sho.emitEvent(execution.Request.ID, "action_failed", 
				fmt.Sprintf("Action %s failed but continuing due to strategy", actionRequest.ID), 
				"warning", map[string]interface{}{
					"action_id": actionRequest.ID,
					"error":     result.Message,
				})
		} else {
			execution.Result.Metrics.SuccessfulActions++
			sho.emitEvent(execution.Request.ID, "action_completed", 
				fmt.Sprintf("Action %s completed successfully", actionRequest.ID), 
				"info", map[string]interface{}{
					"action_id": actionRequest.ID,
					"duration":  result.Duration,
				})
		}

		// Validation interval check
		if execution.Request.Strategy.ValidationInterval > 0 {
			time.Sleep(execution.Request.Strategy.ValidationInterval)
		}
	}

	return nil
}

// executeParallel executes actions in parallel with concurrency control
func (sho *SelfHealingOrchestrator) executeParallel(execution *WorkflowExecution) error {
	maxConcurrency := execution.Request.Strategy.MaxConcurrency
	if maxConcurrency <= 0 {
		maxConcurrency = len(execution.Request.Actions)
	}

	semaphore := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup
	var mutex sync.Mutex
	var firstError error

	for i, actionRequest := range execution.Request.Actions {
		wg.Add(1)
		go func(index int, action executor.ActionRequest) {
			defer wg.Done()
			
			semaphore <- struct{}{} // Acquire
			defer func() { <-semaphore }() // Release

			sho.logger.WithFields(logrus.Fields{
				"workflow_id": execution.Request.ID,
				"action_id":   action.ID,
				"action_type": action.Type,
			}).Info("Executing action in parallel")

			result := sho.executeActionWithRetry(execution, &action)
			
			mutex.Lock()
			execution.Result.ActionResults = append(execution.Result.ActionResults, *result)
			
			if !result.Success {
				execution.Result.Metrics.FailedActions++
				if firstError == nil && !execution.Request.Strategy.ContinueOnFailure {
					firstError = fmt.Errorf("action %s failed: %s", action.ID, result.Message)
				}
			} else {
				execution.Result.Metrics.SuccessfulActions++
			}
			mutex.Unlock()

		}(i, actionRequest)
	}

	wg.Wait()
	return firstError
}

// executeConditional executes actions based on conditions
func (sho *SelfHealingOrchestrator) executeConditional(execution *WorkflowExecution) error {
	// For conditional execution, we evaluate each action's conditions
	// This is a simplified implementation - in production, you'd have a more sophisticated condition engine
	
	for i, actionRequest := range execution.Request.Actions {
		// Check if action should be executed based on previous results
		if sho.shouldExecuteAction(execution, &actionRequest) {
			execution.CurrentAction = i

			sho.logger.WithFields(logrus.Fields{
				"workflow_id": execution.Request.ID,
				"action_id":   actionRequest.ID,
				"condition":   "met",
			}).Info("Executing conditional action")

			result := sho.executeActionWithRetry(execution, &actionRequest)
			execution.Result.ActionResults = append(execution.Result.ActionResults, *result)

			if !result.Success {
				execution.Result.Metrics.FailedActions++
				if !execution.Request.Strategy.ContinueOnFailure {
					return fmt.Errorf("conditional action %s failed: %s", actionRequest.ID, result.Message)
				}
			} else {
				execution.Result.Metrics.SuccessfulActions++
			}
		} else {
			sho.logger.WithFields(logrus.Fields{
				"workflow_id": execution.Request.ID,
				"action_id":   actionRequest.ID,
				"condition":   "not_met",
			}).Info("Skipping conditional action")
		}
	}

	return nil
}

// executeActionWithRetry executes an action with retry logic
func (sho *SelfHealingOrchestrator) executeActionWithRetry(execution *WorkflowExecution, actionRequest *executor.ActionRequest) *executor.ActionResult {
	retryPolicy := execution.Request.Strategy.RetryPolicy
	var lastResult *executor.ActionResult

	for attempt := 0; attempt <= retryPolicy.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := sho.calculateRetryDelay(retryPolicy, attempt)
			sho.logger.WithFields(logrus.Fields{
				"workflow_id": execution.Request.ID,
				"action_id":   actionRequest.ID,
				"attempt":     attempt + 1,
				"delay":       delay,
			}).Info("Retrying action after delay")
			
			time.Sleep(delay)
			execution.Result.Metrics.RetryCount++
		}

		lastResult = sho.actionExecutor.ExecuteAction(actionRequest)
		
		if lastResult.Success {
			break
		}

		sho.emitEvent(execution.Request.ID, "action_retry", 
			fmt.Sprintf("Action %s failed, attempt %d/%d", actionRequest.ID, attempt+1, retryPolicy.MaxRetries+1), 
			"warning", map[string]interface{}{
				"action_id": actionRequest.ID,
				"attempt":   attempt + 1,
				"error":     lastResult.Message,
			})
	}

	return lastResult
}

// RollbackWorkflow rolls back a failed workflow
func (sho *SelfHealingOrchestrator) RollbackWorkflow(workflowID string) error {
	sho.mutex.Lock()
	defer sho.mutex.Unlock()

	execution, exists := sho.activeWorkflows[workflowID]
	if !exists {
		return fmt.Errorf("workflow %s not found", workflowID)
	}

	if execution.RollbackPlan == nil {
		return fmt.Errorf("no rollback plan available for workflow %s", workflowID)
	}

	sho.logger.WithField("workflow_id", workflowID).Info("Starting workflow rollback")
	sho.emitEvent(workflowID, "rollback_started", "Workflow rollback started", "info", nil)

	// Execute rollback actions in reverse order
	for i := len(execution.RollbackPlan.RollbackActions) - 1; i >= 0; i-- {
		rollbackAction := execution.RollbackPlan.RollbackActions[i]
		
		sho.logger.WithFields(logrus.Fields{
			"workflow_id":      workflowID,
			"rollback_action":  rollbackAction.ID,
			"rollback_type":    rollbackAction.Type,
		}).Info("Executing rollback action")

		result := sho.actionExecutor.ExecuteAction(&rollbackAction)
		execution.Result.RollbackResults = append(execution.Result.RollbackResults, *result)

		if !result.Success {
			sho.logger.WithFields(logrus.Fields{
				"workflow_id":     workflowID,
				"rollback_action": rollbackAction.ID,
				"error":           result.Message,
			}).Error("Rollback action failed")
			
			execution.Result.Metrics.RolledBackActions++
			// Continue with other rollback actions even if one fails
		}
	}

	execution.Result.Status = WorkflowStatusRolledBack
	execution.Result.EndTime = time.Now()
	execution.Result.Duration = execution.Result.EndTime.Sub(execution.Result.StartTime)

	sho.emitEvent(workflowID, "rollback_completed", "Workflow rollback completed", "info", nil)
	return nil
}

// Helper methods

func (sho *SelfHealingOrchestrator) validateWorkflowPreconditions(execution *WorkflowExecution) error {
	step := ValidationStep{
		Name:      "workflow_preconditions",
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}

	startTime := time.Now()
	
	// Validate that we have actions to execute
	if len(execution.Request.Actions) == 0 {
		step.Status = "failed"
		step.Message = "No actions specified in workflow"
		step.Duration = time.Since(startTime)
		execution.Result.ValidationSteps = append(execution.Result.ValidationSteps, step)
		return fmt.Errorf("no actions specified")
	}

	// Validate action dependencies (simplified)
	for _, action := range execution.Request.Actions {
		if action.ID == "" {
			step.Status = "failed"
			step.Message = "Action missing ID"
			step.Duration = time.Since(startTime)
			execution.Result.ValidationSteps = append(execution.Result.ValidationSteps, step)
			return fmt.Errorf("action missing ID")
		}
	}

	step.Status = "passed"
	step.Message = "Workflow preconditions validated successfully"
	step.Duration = time.Since(startTime)
	step.Expected = len(execution.Request.Actions)
	step.Actual = len(execution.Request.Actions)
	execution.Result.ValidationSteps = append(execution.Result.ValidationSteps, step)

	return nil
}

func (sho *SelfHealingOrchestrator) validateWorkflowPostconditions(execution *WorkflowExecution) error {
	step := ValidationStep{
		Name:      "workflow_postconditions",
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}

	startTime := time.Now()

	// Check if minimum success rate is met
	successRate := float64(execution.Result.Metrics.SuccessfulActions) / float64(execution.Result.Metrics.TotalActions)
	minSuccessRate := 0.8 // 80% minimum success rate

	if successRate < minSuccessRate {
		step.Status = "failed"
		step.Message = fmt.Sprintf("Success rate %.2f%% below minimum %.2f%%", successRate*100, minSuccessRate*100)
		step.Duration = time.Since(startTime)
		step.Expected = minSuccessRate
		step.Actual = successRate
		execution.Result.ValidationSteps = append(execution.Result.ValidationSteps, step)
		return fmt.Errorf("insufficient success rate: %.2f%%", successRate*100)
	}

	step.Status = "passed"
	step.Message = fmt.Sprintf("Workflow postconditions validated successfully (%.2f%% success rate)", successRate*100)
	step.Duration = time.Since(startTime)
	step.Expected = minSuccessRate
	step.Actual = successRate
	execution.Result.ValidationSteps = append(execution.Result.ValidationSteps, step)

	return nil
}

func (sho *SelfHealingOrchestrator) createRollbackPlan(request *WorkflowRequest) *RollbackPlan {
	plan := &RollbackPlan{
		ID:              fmt.Sprintf("rollback_%s_%d", request.ID, time.Now().Unix()),
		WorkflowID:      request.ID,
		RollbackActions: []executor.ActionRequest{},
		ExecutionOrder:  []string{},
		AutoExecute:     request.Strategy.RollbackOnFailure,
		CreatedAt:       time.Now(),
	}

	// Create rollback actions for each original action
	for _, action := range request.Actions {
		rollbackAction := sho.createRollbackAction(action)
		if rollbackAction != nil {
			plan.RollbackActions = append(plan.RollbackActions, *rollbackAction)
			plan.ExecutionOrder = append(plan.ExecutionOrder, rollbackAction.ID)
		}
	}

	return plan
}

func (sho *SelfHealingOrchestrator) createRollbackAction(originalAction executor.ActionRequest) *executor.ActionRequest {
	// Create appropriate rollback action based on original action type
	switch originalAction.Type {
	case executor.ActionNodeRestart:
		// For node restart, rollback would be ensuring the node is running
		return &executor.ActionRequest{
			ID:          fmt.Sprintf("rollback_%s", originalAction.ID),
			Type:        executor.ActionResourceScale, // Use resource scaling to verify node health
			TargetNodes: originalAction.TargetNodes,
			Parameters: map[string]interface{}{
				"resource_type": "health_check",
				"operation":     "verify_running",
			},
			Timeout: originalAction.Timeout,
			DryRun:  originalAction.DryRun,
		}
		
	case executor.ActionQueueRebalance:
		// For queue rebalance, rollback would restore original distribution
		return &executor.ActionRequest{
			ID:          fmt.Sprintf("rollback_%s", originalAction.ID),
			Type:        executor.ActionQueueRebalance,
			TargetNodes: originalAction.TargetNodes,
			Parameters: map[string]interface{}{
				"operation": "restore_original",
				"source_action_id": originalAction.ID,
			},
			Timeout: originalAction.Timeout,
			DryRun:  originalAction.DryRun,
		}
		
	default:
		// For other actions, create a generic verification action
		return &executor.ActionRequest{
			ID:          fmt.Sprintf("rollback_%s", originalAction.ID),
			Type:        executor.ActionResourceScale,
			TargetNodes: originalAction.TargetNodes,
			Parameters: map[string]interface{}{
				"operation": "verify_state",
				"original_action_type": string(originalAction.Type),
			},
			Timeout: originalAction.Timeout,
			DryRun:  originalAction.DryRun,
		}
	}
}

func (sho *SelfHealingOrchestrator) shouldExecuteAction(execution *WorkflowExecution, action *executor.ActionRequest) bool {
	// Simplified condition evaluation - in production, this would be more sophisticated
	// For now, execute all actions unless previous critical actions failed
	
	for _, result := range execution.Result.ActionResults {
		if !result.Success && result.ActionID != action.ID {
			// Check if the failed action was critical for this action
			if sho.isActionDependency(result.ActionID, action.ID) {
				return false
			}
		}
	}
	
	return true
}

func (sho *SelfHealingOrchestrator) isActionDependency(failedActionID, currentActionID string) bool {
	// Simplified dependency check - in production, this would use a dependency graph
	// For now, assume node restart actions are dependencies for other actions on the same node
	return false // Simplified implementation
}

func (sho *SelfHealingOrchestrator) calculateRetryDelay(policy RetryPolicy, attempt int) time.Duration {
	switch policy.BackoffStrategy {
	case "exponential":
		delay := time.Duration(int64(policy.RetryDelay) * int64(1<<uint(attempt-1)))
		if delay > policy.MaxRetryDelay {
			delay = policy.MaxRetryDelay
		}
		return delay
	case "linear":
		delay := time.Duration(int64(policy.RetryDelay) * int64(attempt))
		if delay > policy.MaxRetryDelay {
			delay = policy.MaxRetryDelay
		}
		return delay
	default: // "fixed"
		return policy.RetryDelay
	}
}

func (sho *SelfHealingOrchestrator) handleWorkflowFailure(execution *WorkflowExecution, err error) {
	sho.logger.WithFields(logrus.Fields{
		"workflow_id": execution.Request.ID,
		"error":       err.Error(),
	}).Error("Workflow execution failed")

	execution.Result.Status = WorkflowStatusFailed
	execution.Result.Success = false
	execution.Result.Message = err.Error()
	execution.Result.EndTime = time.Now()
	execution.Result.Duration = execution.Result.EndTime.Sub(execution.Result.StartTime)

	sho.emitEvent(execution.Request.ID, "workflow_failed", err.Error(), "error", nil)

	// Auto-rollback if configured
	if execution.Request.Strategy.RollbackOnFailure && execution.RollbackPlan != nil {
		go func() {
			if rollbackErr := sho.RollbackWorkflow(execution.Request.ID); rollbackErr != nil {
				sho.logger.WithFields(logrus.Fields{
					"workflow_id":    execution.Request.ID,
					"rollback_error": rollbackErr.Error(),
				}).Error("Auto-rollback failed")
			}
		}()
	}
}

func (sho *SelfHealingOrchestrator) completeWorkflowSuccessfully(execution *WorkflowExecution) {
	execution.Result.Status = WorkflowStatusCompleted
	execution.Result.Success = true
	execution.Result.Message = "Workflow completed successfully"
	execution.Result.EndTime = time.Now()
	execution.Result.Duration = execution.Result.EndTime.Sub(execution.Result.StartTime)

	// Calculate metrics
	if len(execution.Result.ActionResults) > 0 {
		var totalDuration time.Duration
		for _, result := range execution.Result.ActionResults {
			totalDuration += result.Duration
		}
		execution.Result.Metrics.AverageActionTime = totalDuration / time.Duration(len(execution.Result.ActionResults))
	}

	sho.logger.WithFields(logrus.Fields{
		"workflow_id":        execution.Request.ID,
		"duration":           execution.Result.Duration,
		"successful_actions": execution.Result.Metrics.SuccessfulActions,
		"failed_actions":     execution.Result.Metrics.FailedActions,
	}).Info("Workflow completed successfully")

	sho.emitEvent(execution.Request.ID, "workflow_completed", "Workflow completed successfully", "info", map[string]interface{}{
		"duration":           execution.Result.Duration,
		"successful_actions": execution.Result.Metrics.SuccessfulActions,
		"failed_actions":     execution.Result.Metrics.FailedActions,
	})
}

func (sho *SelfHealingOrchestrator) emitEvent(workflowID, eventType, message, level string, data map[string]interface{}) {
	event := WorkflowEvent{
		ID:         fmt.Sprintf("event_%d", time.Now().UnixNano()),
		WorkflowID: workflowID,
		Type:       eventType,
		Message:    message,
		Timestamp:  time.Now(),
		Data:       data,
		Level:      level,
	}

	select {
	case sho.eventChannel <- event:
		// Event sent successfully
	default:
		// Channel full, log warning
		sho.logger.WithField("workflow_id", workflowID).Warn("Event channel full, dropping event")
	}
}

// GetWorkflowStatus returns the status of a workflow
func (sho *SelfHealingOrchestrator) GetWorkflowStatus(workflowID string) (*WorkflowResult, error) {
	sho.mutex.RLock()
	defer sho.mutex.RUnlock()

	execution, exists := sho.activeWorkflows[workflowID]
	if !exists {
		return nil, fmt.Errorf("workflow %s not found", workflowID)
	}

	return execution.Result, nil
}

// GetEventChannel returns the event channel for monitoring workflow events
func (sho *SelfHealingOrchestrator) GetEventChannel() <-chan WorkflowEvent {
	return sho.eventChannel
}