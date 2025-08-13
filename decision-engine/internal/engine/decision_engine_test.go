package engine

import (
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDecisionEngine_ProcessAnomaly(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel) // Reduce log noise in tests

	rules := []Rule{
		{
			ID:   "critical_queue_depth",
			Name: "Critical Queue Depth Rule",
			Description: "Handles critical queue depth spikes",
			Conditions: []Condition{
				{Field: "anomaly_type", Operator: "eq", Value: "queue_depth_spike"},
				{Field: "confidence_score", Operator: "gte", Value: 0.9},
			},
			Action:   ActionQueueRebalance,
			Severity: SeverityCritical,
			Priority: 100,
			Parameters: map[string]interface{}{
				"rebalance_percentage": 70,
				"target_queue_depth":   1000,
			},
		},
		{
			ID:   "memory_pressure",
			Name: "Memory Pressure Rule",
			Description: "Handles memory pressure issues",
			Conditions: []Condition{
				{Field: "anomaly_type", Operator: "eq", Value: "memory_pressure"},
				{Field: "confidence_score", Operator: "gte", Value: 0.8},
			},
			Action:   ActionNodeRestart,
			Severity: SeverityHigh,
			Priority: 90,
		},
		{
			ID:   "low_priority_alert",
			Name: "Low Priority Alert Rule",
			Description: "Handles low priority anomalies",
			Conditions: []Condition{
				{Field: "confidence_score", Operator: "gte", Value: 0.5},
			},
			Action:   ActionAlert,
			Severity: SeverityLow,
			Priority: 10,
		},
	}

	engine := NewDecisionEngine(rules, logger)

	tests := []struct {
		name     string
		anomaly  *Anomaly
		validate func(t *testing.T, decision *Decision, err error)
	}{
		{
			name: "critical queue depth anomaly",
			anomaly: &Anomaly{
				ID:              "anom_critical_queue",
				Timestamp:       time.Now(),
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.95,
				AffectedComponents: []string{"queue1", "node1"},
				Metrics: map[string]interface{}{
					"current_value": 15000,
					"expected_max":  2000,
				},
			},
			validate: func(t *testing.T, decision *Decision, err error) {
				require.NoError(t, err)
				assert.Equal(t, SeverityCritical, decision.Severity)
				assert.Equal(t, ActionQueueRebalance, decision.RecommendedAction)
				assert.Equal(t, 100, decision.Priority)
				assert.Contains(t, decision.Reasoning, "Critical Queue Depth Rule")
				assert.Greater(t, decision.SeverityScore, 0.9)
				assert.Equal(t, "high", decision.RiskAssessment.RiskLevel)
			},
		},
		{
			name: "memory pressure anomaly",
			anomaly: &Anomaly{
				ID:              "anom_memory",
				Timestamp:       time.Now(),
				AnomalyType:     "memory_pressure",
				ConfidenceScore: 0.85,
				AffectedComponents: []string{"node2"},
				Metrics: map[string]interface{}{
					"memory_usage_percent": 92.5,
				},
			},
			validate: func(t *testing.T, decision *Decision, err error) {
				require.NoError(t, err)
				assert.Equal(t, SeverityHigh, decision.Severity)
				assert.Equal(t, ActionNodeRestart, decision.RecommendedAction)
				assert.Equal(t, 90, decision.Priority)
				assert.Contains(t, decision.Reasoning, "Memory Pressure Rule")
			},
		},
		{
			name: "no matching specific rules - falls back to low priority",
			anomaly: &Anomaly{
				ID:              "anom_generic",
				Timestamp:       time.Now(),
				AnomalyType:     "unknown_type",
				ConfidenceScore: 0.6,
				AffectedComponents: []string{"node3"},
			},
			validate: func(t *testing.T, decision *Decision, err error) {
				require.NoError(t, err)
				assert.Equal(t, SeverityLow, decision.Severity)
				assert.Equal(t, ActionAlert, decision.RecommendedAction)
				assert.Equal(t, 10, decision.Priority)
			},
		},
		{
			name: "very low confidence - default decision",
			anomaly: &Anomaly{
				ID:              "anom_low_conf",
				Timestamp:       time.Now(),
				AnomalyType:     "some_type",
				ConfidenceScore: 0.3,
				AffectedComponents: []string{"node4"},
			},
			validate: func(t *testing.T, decision *Decision, err error) {
				require.NoError(t, err)
				assert.Equal(t, SeverityLow, decision.Severity)
				assert.Equal(t, ActionNoAction, decision.RecommendedAction)
				assert.Contains(t, decision.Reasoning, "Default decision")
			},
		},
		{
			name: "rule priority selection - higher priority wins",
			anomaly: &Anomaly{
				ID:              "anom_priority_test",
				Timestamp:       time.Now(),
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.95,
				AffectedComponents: []string{"queue1"},
			},
			validate: func(t *testing.T, decision *Decision, err error) {
				require.NoError(t, err)
				// Should select the critical rule (priority 100) over low priority rule (priority 10)
				assert.Equal(t, SeverityCritical, decision.Severity)
				assert.Equal(t, ActionQueueRebalance, decision.RecommendedAction)
				assert.Equal(t, 100, decision.Priority)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, err := engine.ProcessAnomaly(tt.anomaly)
			tt.validate(t, decision, err)
			
			// Common validations for all decisions
			if err == nil {
				assert.NotEmpty(t, decision.ID)
				assert.Equal(t, tt.anomaly.ID, decision.AnomalyID)
				assert.NotZero(t, decision.Timestamp)
				assert.NotEmpty(t, decision.Reasoning)
				assert.NotNil(t, decision.Parameters)
			}
		})
	}
}

func TestDecisionEngine_CalculateSeverityScore(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)
	
	engine := NewDecisionEngine([]Rule{}, logger)

	tests := []struct {
		name     string
		anomaly  *Anomaly
		rule     Rule
		expected float64
	}{
		{
			name: "critical severity with high confidence",
			anomaly: &Anomaly{
				ConfidenceScore:    0.9,
				AffectedComponents: []string{"comp1", "comp2"},
			},
			rule: Rule{
				Severity: SeverityCritical,
			},
			expected: 1.0, // 0.9 * 1.0 + 0.2 = 1.1, capped at 1.0
		},
		{
			name: "medium severity with moderate confidence",
			anomaly: &Anomaly{
				ConfidenceScore:    0.7,
				AffectedComponents: []string{"comp1"},
			},
			rule: Rule{
				Severity: SeverityMedium,
			},
			expected: 0.45, // 0.7 * 0.5 + 0.1 = 0.45
		},
		{
			name: "low severity with low confidence",
			anomaly: &Anomaly{
				ConfidenceScore:    0.4,
				AffectedComponents: []string{},
			},
			rule: Rule{
				Severity: SeverityLow,
			},
			expected: 0.1, // 0.4 * 0.25 + 0.0 = 0.1
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := engine.calculateSeverityScore(tt.anomaly, tt.rule)
			assert.InDelta(t, tt.expected, score, 0.01)
		})
	}
}

func TestDecisionEngine_AssessRisk(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)
	
	engine := NewDecisionEngine([]Rule{}, logger)

	tests := []struct {
		name     string
		rule     Rule
		validate func(t *testing.T, assessment RiskAssessment)
	}{
		{
			name: "node restart action",
			rule: Rule{
				Action:   ActionNodeRestart,
				Severity: SeverityHigh,
			},
			validate: func(t *testing.T, assessment RiskAssessment) {
				assert.Equal(t, "high", assessment.RiskLevel)
				assert.Equal(t, "high", assessment.BusinessImpact)
				assert.Equal(t, 0.9, assessment.SuccessProbability)
				assert.True(t, assessment.RollbackRequired)
				assert.Equal(t, "2m", assessment.EstimatedDowntime)
			},
		},
		{
			name: "queue rebalance action",
			rule: Rule{
				Action:   ActionQueueRebalance,
				Severity: SeverityMedium,
			},
			validate: func(t *testing.T, assessment RiskAssessment) {
				assert.Equal(t, "medium", assessment.RiskLevel)
				assert.Equal(t, "moderate", assessment.BusinessImpact)
				assert.Equal(t, 0.85, assessment.SuccessProbability)
				assert.True(t, assessment.RollbackRequired)
				assert.Equal(t, "30s", assessment.EstimatedDowntime)
			},
		},
		{
			name: "alert only action",
			rule: Rule{
				Action:   ActionAlert,
				Severity: SeverityLow,
			},
			validate: func(t *testing.T, assessment RiskAssessment) {
				assert.Equal(t, "none", assessment.RiskLevel)
				assert.Equal(t, "none", assessment.BusinessImpact)
				assert.Equal(t, 1.0, assessment.SuccessProbability)
				assert.False(t, assessment.RollbackRequired)
				assert.Equal(t, "0s", assessment.EstimatedDowntime)
			},
		},
		{
			name: "critical severity increases success probability",
			rule: Rule{
				Action:   ActionPartitionHeal,
				Severity: SeverityCritical,
			},
			validate: func(t *testing.T, assessment RiskAssessment) {
				assert.Equal(t, 1.0, assessment.SuccessProbability) // 0.95 + 0.05 = 1.0
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			anomaly := &Anomaly{ID: "test"}
			assessment := engine.assessRisk(anomaly, tt.rule)
			tt.validate(t, assessment)
		})
	}
}

func TestDecisionEngine_GetRuleCount(t *testing.T) {
	logger := logrus.New()
	
	rules := []Rule{
		{ID: "rule1"},
		{ID: "rule2"},
		{ID: "rule3"},
	}
	
	engine := NewDecisionEngine(rules, logger)
	assert.Equal(t, 3, engine.GetRuleCount())
}

func TestDecisionEngine_CreateDefaultDecision(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)
	
	engine := NewDecisionEngine([]Rule{}, logger)

	tests := []struct {
		name     string
		anomaly  *Anomaly
		validate func(t *testing.T, decision *Decision)
	}{
		{
			name: "high confidence anomaly",
			anomaly: &Anomaly{
				ID:              "test_high",
				ConfidenceScore: 0.95,
			},
			validate: func(t *testing.T, decision *Decision) {
				assert.Equal(t, SeverityHigh, decision.Severity)
				assert.Equal(t, ActionAlert, decision.RecommendedAction)
				assert.Equal(t, 0.95, decision.SeverityScore)
			},
		},
		{
			name: "medium confidence anomaly",
			anomaly: &Anomaly{
				ID:              "test_medium",
				ConfidenceScore: 0.75,
			},
			validate: func(t *testing.T, decision *Decision) {
				assert.Equal(t, SeverityMedium, decision.Severity)
				assert.Equal(t, ActionAlert, decision.RecommendedAction)
				assert.Equal(t, 0.75, decision.SeverityScore)
			},
		},
		{
			name: "low confidence anomaly",
			anomaly: &Anomaly{
				ID:              "test_low",
				ConfidenceScore: 0.5,
			},
			validate: func(t *testing.T, decision *Decision) {
				assert.Equal(t, SeverityLow, decision.Severity)
				assert.Equal(t, ActionNoAction, decision.RecommendedAction)
				assert.Equal(t, 0.5, decision.SeverityScore)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision := engine.createDefaultDecision(tt.anomaly)
			tt.validate(t, decision)
			
			// Common validations
			assert.NotEmpty(t, decision.ID)
			assert.Equal(t, tt.anomaly.ID, decision.AnomalyID)
			assert.Contains(t, decision.Reasoning, "Default decision")
			assert.Equal(t, 1, decision.Priority)
			assert.NotNil(t, decision.Parameters)
		})
	}
}