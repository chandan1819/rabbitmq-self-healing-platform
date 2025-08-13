package engine

import (
	"fmt"
	"sort"
	"time"

	"github.com/sirupsen/logrus"
)

// DecisionEngine is the main decision-making component
type DecisionEngine struct {
	ruleEvaluator *RuleEvaluator
	logger        *logrus.Logger
}

// NewDecisionEngine creates a new decision engine
func NewDecisionEngine(rules []Rule, logger *logrus.Logger) *DecisionEngine {
	return &DecisionEngine{
		ruleEvaluator: NewRuleEvaluator(rules),
		logger:        logger,
	}
}

// ProcessAnomaly processes an anomaly and returns a decision
func (de *DecisionEngine) ProcessAnomaly(anomaly *Anomaly) (*Decision, error) {
	de.logger.WithFields(logrus.Fields{
		"anomaly_id":   anomaly.ID,
		"anomaly_type": anomaly.AnomalyType,
		"confidence":   anomaly.ConfidenceScore,
	}).Info("Processing anomaly")

	// Evaluate rules against the anomaly
	matchingRules := de.ruleEvaluator.EvaluateAnomaly(anomaly)
	
	if len(matchingRules) == 0 {
		de.logger.WithField("anomaly_id", anomaly.ID).Warn("No matching rules found for anomaly")
		return de.createDefaultDecision(anomaly), nil
	}

	// Sort rules by priority (higher priority first)
	sort.Slice(matchingRules, func(i, j int) bool {
		return matchingRules[i].Priority > matchingRules[j].Priority
	})

	// Use the highest priority rule
	selectedRule := matchingRules[0]
	
	de.logger.WithFields(logrus.Fields{
		"anomaly_id": anomaly.ID,
		"rule_id":    selectedRule.ID,
		"rule_name":  selectedRule.Name,
		"action":     selectedRule.Action,
		"severity":   selectedRule.Severity,
	}).Info("Rule matched for anomaly")

	// Create decision based on the selected rule
	decision := de.createDecision(anomaly, selectedRule)
	
	// Calculate severity score
	decision.SeverityScore = de.calculateSeverityScore(anomaly, selectedRule)
	
	// Perform risk assessment
	decision.RiskAssessment = de.assessRisk(anomaly, selectedRule)
	
	return decision, nil
}

// createDecision creates a decision based on an anomaly and rule
func (de *DecisionEngine) createDecision(anomaly *Anomaly, rule Rule) *Decision {
	decisionID := fmt.Sprintf("dec_%d_%s", time.Now().Unix(), anomaly.ID)
	
	return &Decision{
		ID:                decisionID,
		AnomalyID:         anomaly.ID,
		Timestamp:         time.Now(),
		Severity:          rule.Severity,
		RecommendedAction: rule.Action,
		Priority:          rule.Priority,
		Reasoning:         fmt.Sprintf("Rule '%s' matched: %s", rule.Name, rule.Description),
		Parameters:        rule.Parameters,
	}
}

// createDefaultDecision creates a default decision when no rules match
func (de *DecisionEngine) createDefaultDecision(anomaly *Anomaly) *Decision {
	decisionID := fmt.Sprintf("dec_%d_%s", time.Now().Unix(), anomaly.ID)
	
	// Determine default severity based on confidence score
	var severity Severity
	var action ActionType
	
	switch {
	case anomaly.ConfidenceScore >= 0.9:
		severity = SeverityHigh
		action = ActionAlert
	case anomaly.ConfidenceScore >= 0.7:
		severity = SeverityMedium
		action = ActionAlert
	default:
		severity = SeverityLow
		action = ActionNoAction
	}
	
	return &Decision{
		ID:                decisionID,
		AnomalyID:         anomaly.ID,
		Timestamp:         time.Now(),
		Severity:          severity,
		SeverityScore:     anomaly.ConfidenceScore,
		RecommendedAction: action,
		Priority:          1,
		Reasoning:         "Default decision - no matching rules found",
		Parameters:        make(map[string]interface{}),
		RiskAssessment: RiskAssessment{
			RiskLevel:          "low",
			BusinessImpact:     "minimal",
			SuccessProbability: 0.95,
			RollbackRequired:   false,
			EstimatedDowntime:  "0s",
		},
	}
}

// calculateSeverityScore calculates a numeric severity score
func (de *DecisionEngine) calculateSeverityScore(anomaly *Anomaly, rule Rule) float64 {
	baseScore := anomaly.ConfidenceScore
	
	// Adjust score based on severity level
	severityMultiplier := map[Severity]float64{
		SeverityLow:      0.25,
		SeverityMedium:   0.5,
		SeverityHigh:     0.75,
		SeverityCritical: 1.0,
	}
	
	multiplier, exists := severityMultiplier[rule.Severity]
	if !exists {
		multiplier = 0.5
	}
	
	// Factor in affected components count
	componentFactor := float64(len(anomaly.AffectedComponents)) * 0.1
	if componentFactor > 0.5 {
		componentFactor = 0.5
	}
	
	finalScore := baseScore * multiplier + componentFactor
	if finalScore > 1.0 {
		finalScore = 1.0
	}
	
	return finalScore
}

// assessRisk performs risk assessment for the recommended action
func (de *DecisionEngine) assessRisk(anomaly *Anomaly, rule Rule) RiskAssessment {
	assessment := RiskAssessment{
		RiskLevel:          "medium",
		BusinessImpact:     "moderate",
		SuccessProbability: 0.8,
		RollbackRequired:   true,
		EstimatedDowntime:  "30s",
	}
	
	// Adjust risk based on action type
	switch rule.Action {
	case ActionNodeRestart:
		assessment.RiskLevel = "high"
		assessment.BusinessImpact = "high"
		assessment.SuccessProbability = 0.9
		assessment.EstimatedDowntime = "2m"
		
	case ActionQueueRebalance:
		assessment.RiskLevel = "medium"
		assessment.BusinessImpact = "moderate"
		assessment.SuccessProbability = 0.85
		assessment.EstimatedDowntime = "30s"
		
	case ActionPartitionHeal:
		assessment.RiskLevel = "low"
		assessment.BusinessImpact = "low"
		assessment.SuccessProbability = 0.95
		assessment.EstimatedDowntime = "10s"
		
	case ActionResourceScale:
		assessment.RiskLevel = "low"
		assessment.BusinessImpact = "minimal"
		assessment.SuccessProbability = 0.9
		assessment.EstimatedDowntime = "0s"
		
	case ActionAlert:
		assessment.RiskLevel = "none"
		assessment.BusinessImpact = "none"
		assessment.SuccessProbability = 1.0
		assessment.RollbackRequired = false
		assessment.EstimatedDowntime = "0s"
		
	case ActionNoAction:
		assessment.RiskLevel = "none"
		assessment.BusinessImpact = "none"
		assessment.SuccessProbability = 1.0
		assessment.RollbackRequired = false
		assessment.EstimatedDowntime = "0s"
	}
	
	// Adjust based on severity
	if rule.Severity == SeverityCritical {
		assessment.SuccessProbability += 0.05
		if assessment.SuccessProbability > 1.0 {
			assessment.SuccessProbability = 1.0
		}
	}
	
	return assessment
}

// GetRuleCount returns the number of loaded rules
func (de *DecisionEngine) GetRuleCount() int {
	return len(de.ruleEvaluator.rules)
}