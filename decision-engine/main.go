package main

import (
	"encoding/json"
	"net/http"
	"time"

	"decision-engine/internal/config"
	"decision-engine/internal/engine"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type DecisionService struct {
	engine *engine.DecisionEngine
	logger *logrus.Logger
}

func main() {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.Info("Starting Decision Engine service...")

	// Load rules configuration
	rules, err := config.LoadDefaultRules()
	if err != nil {
		logger.WithError(err).Fatal("Failed to load rules configuration")
	}

	logger.WithField("rule_count", len(rules)).Info("Loaded decision rules")

	// Create decision engine
	decisionEngine := engine.NewDecisionEngine(rules, logger)
	
	service := &DecisionService{
		engine: decisionEngine,
		logger: logger,
	}

	// Setup HTTP server
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Health check endpoint
	router.GET("/health", service.healthCheck)
	
	// Decision endpoints
	router.POST("/decisions/evaluate", service.evaluateAnomaly)
	router.GET("/decisions/rules", service.getRules)
	router.GET("/decisions/rules/count", service.getRuleCount)

	logger.Info("Decision Engine service started on port 8082")
	if err := router.Run(":8082"); err != nil {
		logger.WithError(err).Fatal("Failed to start HTTP server")
	}
}

func (ds *DecisionService) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC(),
		"service":   "decision-engine",
		"version":   "1.0.0",
	})
}

func (ds *DecisionService) evaluateAnomaly(c *gin.Context) {
	var anomaly engine.Anomaly
	if err := c.ShouldBindJSON(&anomaly); err != nil {
		ds.logger.WithError(err).Error("Failed to parse anomaly request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid anomaly data",
			"details": err.Error(),
		})
		return
	}

	ds.logger.WithFields(logrus.Fields{
		"anomaly_id":   anomaly.ID,
		"anomaly_type": anomaly.AnomalyType,
		"confidence":   anomaly.ConfidenceScore,
	}).Info("Processing anomaly evaluation request")

	decision, err := ds.engine.ProcessAnomaly(&anomaly)
	if err != nil {
		ds.logger.WithError(err).Error("Failed to process anomaly")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process anomaly",
			"details": err.Error(),
		})
		return
	}

	ds.logger.WithFields(logrus.Fields{
		"decision_id": decision.ID,
		"anomaly_id":  decision.AnomalyID,
		"action":      decision.RecommendedAction,
		"severity":    decision.Severity,
		"priority":    decision.Priority,
	}).Info("Decision created for anomaly")

	c.JSON(http.StatusOK, decision)
}

func (ds *DecisionService) getRules(c *gin.Context) {
	// Note: In a production system, you might want to limit access to this endpoint
	// or return a sanitized version of the rules
	c.JSON(http.StatusOK, gin.H{
		"message": "Rules endpoint - implementation depends on security requirements",
		"rule_count": ds.engine.GetRuleCount(),
	})
}

func (ds *DecisionService) getRuleCount(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"rule_count": ds.engine.GetRuleCount(),
		"timestamp": time.Now().UTC(),
	})
}