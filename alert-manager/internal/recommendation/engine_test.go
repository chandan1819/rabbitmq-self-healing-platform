package recommendation

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rabbitmq-anomaly-detection/common/models"
)

func TestRecommendationEngine_GenerateRecommendations(t *testing.T) {
	rules := []RecommendationRule{
		{
			AnomalyType:    "queue_depth_spike",
			Severity:       "high",
			ActionType:     ActionTypeRebalance,
			Priority:       RecommendationPriorityHigh,
			RiskLevel:      RiskLevelMedium,
			ExpectedImpact: ImpactLevelHigh,
			Template: RecommendationTemplate{
				Title:             "Queue Depth Spike - Rebalance Required",
				Description:       "Queue depth spike detected on {affected_components}",
				RiskDescription:   "Medium risk operation",
				ImpactDescription: "High positive impact expected",
				EstimatedDuration: 10 * time.Minute,
				Steps: []ActionStep{
					{StepNumber: 1, Description: "Identify overloaded queues"},
					{StepNumber: 2, Description: "Rebalance queues"},
				},
				Prerequisites:     []string{"Admin access"},
				RollbackProcedure: []ActionStep{{StepNumber: 1, Description: "Restore original state"}},
			},
		},
	}

	context := RecommendationContext{
		ClusterInfo: ClusterInfo{
			NodeCount:   3,
			TotalMemory: 8192,
			Version:     "3.8.0",
		},
		CurrentLoad: map[string]interface{}{
			"cpu_usage":    70.0,
			"memory_usage": 60.0,
		},
	}

	engine := NewRecommendationEngine(rules, context)

	anomaly := &models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1", "node1"},
		Timestamp:          time.Now(),
	}

	recommendations, err := engine.GenerateRecommendations(anomaly)
	require.NoError(t, err)
	require.Len(t, recommendations, 1)

	rec := recommendations[0]
	assert.NotEmpty(t, rec.ID)
	assert.Equal(t, "Queue Depth Spike - Rebalance Required", rec.Title)
	assert.Contains(t, rec.Description, "queue1, node1")
	assert.Equal(t, RecommendationPriorityHigh, rec.Priority)
	assert.Equal(t, ActionTypeRebalance, rec.ActionType)
	assert.Equal(t, anomaly.ID, rec.AnomalyID)
	assert.Equal(t, RiskLevelMedium, rec.RiskLevel)
	assert.Equal(t, ImpactLevelHigh, rec.ExpectedImpact)
	assert.Len(t, rec.Steps, 2)
	assert.Len(t, rec.Prerequisites, 1)
	assert.Len(t, rec.RollbackProcedure, 1)
}

func TestRecommendationEngine_GenerateDefaultRecommendation(t *testing.T) {
	engine := NewRecommendationEngine([]RecommendationRule{}, RecommendationContext{})

	anomaly := &models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "unknown_anomaly",
		Severity:           "medium",
		ConfidenceScore:    0.8,
		AffectedComponents: []string{"component1"},
		Timestamp:          time.Now(),
	}

	recommendations, err := engine.GenerateRecommendations(anomaly)
	require.NoError(t, err)
	require.Len(t, recommendations, 1)

	rec := recommendations[0]
	assert.Contains(t, rec.Title, "Investigate unknown_anomaly Anomaly")
	assert.Equal(t, ActionTypeInvestigation, rec.ActionType)
	assert.Equal(t, RecommendationPriorityMedium, rec.Priority)
	assert.Equal(t, RiskLevelLow, rec.RiskLevel)
	assert.Equal(t, ImpactLevelLow, rec.ExpectedImpact)
	assert.Equal(t, 30*time.Minute, rec.EstimatedDuration)
	assert.Len(t, rec.Steps, 4)
	assert.Equal(t, "default_rule", rec.Metadata["generated_by"])
}

func TestRecommendationEngine_ruleMatches(t *testing.T) {
	engine := &RecommendationEngine{}

	tests := []struct {
		name     string
		rule     RecommendationRule
		anomaly  *models.Anomaly
		expected bool
	}{
		{
			name: "exact match",
			rule: RecommendationRule{
				AnomalyType: "queue_depth_spike",
				Severity:    "high",
			},
			anomaly: &models.Anomaly{
				AnomalyType: "queue_depth_spike",
				Severity:    "high",
			},
			expected: true,
		},
		{
			name: "anomaly type mismatch",
			rule: RecommendationRule{
				AnomalyType: "memory_leak",
				Severity:    "high",
			},
			anomaly: &models.Anomaly{
				AnomalyType: "queue_depth_spike",
				Severity:    "high",
			},
			expected: false,
		},
		{
			name: "severity mismatch",
			rule: RecommendationRule{
				AnomalyType: "queue_depth_spike",
				Severity:    "critical",
			},
			anomaly: &models.Anomaly{
				AnomalyType: "queue_depth_spike",
				Severity:    "high",
			},
			expected: false,
		},
		{
			name: "confidence threshold condition",
			rule: RecommendationRule{
				AnomalyType: "queue_depth_spike",
				Conditions: map[string]interface{}{
					"confidence_threshold": 0.9,
				},
			},
			anomaly: &models.Anomaly{
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.95,
			},
			expected: true,
		},
		{
			name: "confidence threshold not met",
			rule: RecommendationRule{
				AnomalyType: "queue_depth_spike",
				Conditions: map[string]interface{}{
					"confidence_threshold": 0.9,
				},
			},
			anomaly: &models.Anomaly{
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.8,
			},
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := engine.ruleMatches(test.rule, test.anomaly)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRecommendationEngine_checkCondition(t *testing.T) {
	engine := &RecommendationEngine{}

	anomaly := &models.Anomaly{
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1", "queue2", "node1"},
		Context: map[string]interface{}{
			"queue_type": "durable",
		},
	}

	tests := []struct {
		name          string
		key           string
		expectedValue interface{}
		expected      bool
	}{
		{
			name:          "confidence threshold met",
			key:           "confidence_threshold",
			expectedValue: 0.9,
			expected:      true,
		},
		{
			name:          "confidence threshold not met",
			key:           "confidence_threshold",
			expectedValue: 0.98,
			expected:      false,
		},
		{
			name:          "affected components count met",
			key:           "affected_components_count",
			expectedValue: 2.0,
			expected:      true,
		},
		{
			name:          "affected components count not met",
			key:           "affected_components_count",
			expectedValue: 5.0,
			expected:      false,
		},
		{
			name:          "component type match",
			key:           "component_type",
			expectedValue: "queue",
			expected:      true,
		},
		{
			name:          "component type no match",
			key:           "component_type",
			expectedValue: "exchange",
			expected:      false,
		},
		{
			name:          "context value match",
			key:           "queue_type",
			expectedValue: "durable",
			expected:      true,
		},
		{
			name:          "context value no match",
			key:           "queue_type",
			expectedValue: "transient",
			expected:      false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := engine.checkCondition(test.key, test.expectedValue, anomaly)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRecommendationEngine_interpolateTemplate(t *testing.T) {
	engine := &RecommendationEngine{}

	anomaly := &models.Anomaly{
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1", "node1"},
	}

	template := "Anomaly {anomaly_type} with severity {severity} and confidence {confidence} on {affected_components}"
	expected := "Anomaly queue_depth_spike with severity high and confidence 0.95 on queue1, node1"

	result := engine.interpolateTemplate(template, anomaly)
	assert.Equal(t, expected, result)
}

func TestRecommendationEngine_mapSeverityToPriority(t *testing.T) {
	engine := &RecommendationEngine{}

	tests := []struct {
		severity string
		expected RecommendationPriority
	}{
		{"critical", RecommendationPriorityCritical},
		{"high", RecommendationPriorityHigh},
		{"medium", RecommendationPriorityMedium},
		{"low", RecommendationPriorityLow},
		{"unknown", RecommendationPriorityMedium},
	}

	for _, test := range tests {
		t.Run(test.severity, func(t *testing.T) {
			result := engine.mapSeverityToPriority(test.severity)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRecommendationEngine_assessBusinessImpact(t *testing.T) {
	engine := &RecommendationEngine{}

	anomaly := &models.Anomaly{
		Severity:           "critical",
		AffectedComponents: []string{"queue1", "node1"},
	}

	impact := engine.assessBusinessImpact(anomaly)

	assert.Equal(t, "critical", impact.Severity)
	assert.Equal(t, 15*time.Minute, impact.EstimatedDowntime)
	assert.Contains(t, impact.UserImpact, "High")
	assert.Contains(t, impact.RevenueImpact, "High")
	assert.True(t, impact.SLAImpact)
	assert.Contains(t, impact.AffectedServices, "message_processing")
}

func TestRecommendationEngine_sortRecommendations(t *testing.T) {
	engine := &RecommendationEngine{}

	recommendations := []*Recommendation{
		{
			Priority:   RecommendationPriorityMedium,
			Confidence: 0.8,
		},
		{
			Priority:   RecommendationPriorityCritical,
			Confidence: 0.9,
		},
		{
			Priority:   RecommendationPriorityHigh,
			Confidence: 0.95,
		},
		{
			Priority:   RecommendationPriorityCritical,
			Confidence: 0.85,
		},
	}

	engine.sortRecommendations(recommendations)

	// Should be sorted by priority first, then confidence
	assert.Equal(t, RecommendationPriorityCritical, recommendations[0].Priority)
	assert.Equal(t, 0.9, recommendations[0].Confidence)
	assert.Equal(t, RecommendationPriorityCritical, recommendations[1].Priority)
	assert.Equal(t, 0.85, recommendations[1].Confidence)
	assert.Equal(t, RecommendationPriorityHigh, recommendations[2].Priority)
	assert.Equal(t, RecommendationPriorityMedium, recommendations[3].Priority)
}

func TestRecommendationEngine_isHighLoad(t *testing.T) {
	tests := []struct {
		name        string
		currentLoad map[string]interface{}
		expected    bool
	}{
		{
			name: "high CPU load",
			currentLoad: map[string]interface{}{
				"cpu_usage": 85.0,
			},
			expected: true,
		},
		{
			name: "high memory load",
			currentLoad: map[string]interface{}{
				"memory_usage": 90.0,
			},
			expected: true,
		},
		{
			name: "normal load",
			currentLoad: map[string]interface{}{
				"cpu_usage":    70.0,
				"memory_usage": 75.0,
			},
			expected: false,
		},
		{
			name:        "no load data",
			currentLoad: map[string]interface{}{},
			expected:    false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := &RecommendationEngine{
				context: RecommendationContext{
					CurrentLoad: test.currentLoad,
				},
			}
			result := engine.isHighLoad()
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRecommendationEngine_increasePriority(t *testing.T) {
	engine := &RecommendationEngine{}

	tests := []struct {
		input    RecommendationPriority
		expected RecommendationPriority
	}{
		{RecommendationPriorityLow, RecommendationPriorityMedium},
		{RecommendationPriorityMedium, RecommendationPriorityHigh},
		{RecommendationPriorityHigh, RecommendationPriorityCritical},
		{RecommendationPriorityCritical, RecommendationPriorityCritical},
	}

	for _, test := range tests {
		t.Run(string(test.input), func(t *testing.T) {
			result := engine.increasePriority(test.input)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRecommendationEngine_AddRule(t *testing.T) {
	engine := NewRecommendationEngine([]RecommendationRule{}, RecommendationContext{})
	
	initialCount := len(engine.GetRules())
	
	newRule := RecommendationRule{
		AnomalyType: "test_anomaly",
		ActionType:  ActionTypeInvestigation,
	}
	
	engine.AddRule(newRule)
	
	rules := engine.GetRules()
	assert.Len(t, rules, initialCount+1)
	assert.Equal(t, "test_anomaly", rules[len(rules)-1].AnomalyType)
}

func TestRecommendationEngine_UpdateContext(t *testing.T) {
	engine := NewRecommendationEngine([]RecommendationRule{}, RecommendationContext{})
	
	newContext := RecommendationContext{
		ClusterInfo: ClusterInfo{
			NodeCount: 5,
			Version:   "3.9.0",
		},
	}
	
	engine.UpdateContext(newContext)
	
	assert.Equal(t, 5, engine.context.ClusterInfo.NodeCount)
	assert.Equal(t, "3.9.0", engine.context.ClusterInfo.Version)
}