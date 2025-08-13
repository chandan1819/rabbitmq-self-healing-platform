package main

import (
	"net/http"
	"os"
	"time"

	"action-executor/internal/executor"
	"action-executor/internal/orchestration"
	"action-executor/internal/rabbitmq"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ActionService struct {
	executor     *executor.ActionExecutor
	orchestrator *orchestration.SelfHealingOrchestrator
	logger       *logrus.Logger
}

func main() {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.Info("Starting Action Executor service...")

	// Get RabbitMQ connection details from environment
	rabbitmqURL := getEnv("RABBITMQ_MANAGEMENT_URL", "http://localhost:15672")
	rabbitmqUser := getEnv("RABBITMQ_USER", "admin")
	rabbitmqPass := getEnv("RABBITMQ_PASSWORD", "admin")

	// Create RabbitMQ admin client
	adminClient := rabbitmq.NewAdminClient(rabbitmqURL, rabbitmqUser, rabbitmqPass)

	// Create action executor
	actionExecutor := executor.NewActionExecutor(adminClient, logger)

	// Create self-healing orchestrator
	selfHealingOrchestrator := orchestration.NewSelfHealingOrchestrator(actionExecutor, logger)

	service := &ActionService{
		executor:     actionExecutor,
		orchestrator: selfHealingOrchestrator,
		logger:       logger,
	}

	// Setup HTTP server
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Health check endpoint
	router.GET("/health", service.healthCheck)

	// Action execution endpoints
	router.POST("/actions/execute", service.executeAction)
	router.GET("/actions/:id/status", service.getActionStatus)

	// Workflow orchestration endpoints
	router.POST("/workflows/execute", service.executeWorkflow)
	router.GET("/workflows/:id/status", service.getWorkflowStatus)
	router.POST("/workflows/:id/rollback", service.rollbackWorkflow)

	logger.Info("Action Executor service started on port 8083")
	if err := router.Run(":8083"); err != nil {
		logger.WithError(err).Fatal("Failed to start HTTP server")
	}
}

func (as *ActionService) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "action-executor",
		"version":   "1.0.0",
	})
}

func (as *ActionService) executeAction(c *gin.Context) {
	var request executor.ActionRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		as.logger.WithError(err).Error("Failed to parse action request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid action request",
			"details": err.Error(),
		})
		return
	}

	as.logger.WithFields(logrus.Fields{
		"action_id":    request.ID,
		"action_type":  request.Type,
		"target_nodes": request.TargetNodes,
		"dry_run":      request.DryRun,
	}).Info("Processing action execution request")

	// Execute the action
	result := as.executor.ExecuteAction(&request)

	as.logger.WithFields(logrus.Fields{
		"action_id":  request.ID,
		"result_id":  result.ID,
		"status":     result.Status,
		"success":    result.Success,
		"duration":   result.Duration,
	}).Info("Action execution completed")

	c.JSON(http.StatusOK, result)
}

func (as *ActionService) getActionStatus(c *gin.Context) {
	actionID := c.Param("id")
	
	// In a production system, you would store and retrieve action results
	// from a database or cache. For this implementation, we return a placeholder.
	c.JSON(http.StatusOK, gin.H{
		"action_id": actionID,
		"message":   "Action status tracking not implemented - results are returned synchronously",
		"note":      "In production, implement persistent storage for action results",
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
fun
c (as *ActionService) executeWorkflow(c *gin.Context) {
	var request orchestration.WorkflowRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		as.logger.WithError(err).Error("Failed to parse workflow request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid workflow request",
			"details": err.Error(),
		})
		return
	}

	as.logger.WithFields(logrus.Fields{
		"workflow_id":   request.ID,
		"workflow_name": request.Name,
		"action_count":  len(request.Actions),
		"strategy":      request.Strategy.Type,
		"dry_run":       request.DryRun,
	}).Info("Processing workflow execution request")

	// Execute the workflow
	result := as.orchestrator.ExecuteWorkflow(&request)

	as.logger.WithFields(logrus.Fields{
		"workflow_id":        request.ID,
		"result_id":          result.ID,
		"status":             result.Status,
		"success":            result.Success,
		"duration":           result.Duration,
		"successful_actions": result.Metrics.SuccessfulActions,
		"failed_actions":     result.Metrics.FailedActions,
	}).Info("Workflow execution completed")

	c.JSON(http.StatusOK, result)
}

func (as *ActionService) getWorkflowStatus(c *gin.Context) {
	workflowID := c.Param("id")

	status, err := as.orchestrator.GetWorkflowStatus(workflowID)
	if err != nil {
		as.logger.WithError(err).Error("Failed to get workflow status")
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Workflow not found",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, status)
}

func (as *ActionService) rollbackWorkflow(c *gin.Context) {
	workflowID := c.Param("id")

	as.logger.WithField("workflow_id", workflowID).Info("Processing workflow rollback request")

	err := as.orchestrator.RollbackWorkflow(workflowID)
	if err != nil {
		as.logger.WithError(err).Error("Failed to rollback workflow")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to rollback workflow",
			"details": err.Error(),
		})
		return
	}

	as.logger.WithField("workflow_id", workflowID).Info("Workflow rollback completed")

	c.JSON(http.StatusOK, gin.H{
		"message":     "Workflow rollback initiated",
		"workflow_id": workflowID,
		"timestamp":   time.Now().UTC(),
	})
}