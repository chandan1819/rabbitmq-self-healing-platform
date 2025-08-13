package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRuleEvaluator_EvaluateAnomaly(t *testing.T) {
	rules := []Rule{
		{
			ID:   "test_rule_1",
			Name: "High Confidence Queue Depth",
			Conditions: []Condition{
				{Field: "anomaly_type", Operator: "eq", Value: "queue_depth_spike"},
				{Field: "confidence_score", Operator: "gte", Value: 0.8},
			},
			Action:   ActionQueueRebalance,
			Severity: SeverityHigh,
			Priority: 90,
		},
		{
			ID:   "test_rule_2",
			Name: "Memory Pressure",
			Conditions: []Condition{
				{Field: "anomaly_type", Operator: "eq", Value: "memory_pressure"},
				{Field: "metrics.memory_usage", Operator: "gt", Value: 85.0},
			},
			Action:   ActionNodeRestart,
			Severity: SeverityCritical,
			Priority: 100,
		},
	}

	evaluator := NewRuleEvaluator(rules)

	tests := []struct {
		name     string
		anomaly  *Anomaly
		expected int // number of matching rules
	}{
		{
			name: "matches first rule",
			anomaly: &Anomaly{
				ID:              "anom_1",
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.9,
				Metrics:         map[string]interface{}{"queue_depth": 5000},
			},
			expected: 1,
		},
		{
			name: "matches second rule",
			anomaly: &Anomaly{
				ID:              "anom_2",
				AnomalyType:     "memory_pressure",
				ConfidenceScore: 0.7,
				Metrics:         map[string]interface{}{"memory_usage": 90.0},
			},
			expected: 1,
		},
		{
			name: "no matches",
			anomaly: &Anomaly{
				ID:              "anom_3",
				AnomalyType:     "unknown_type",
				ConfidenceScore: 0.5,
				Metrics:         map[string]interface{}{"some_metric": 10},
			},
			expected: 0,
		},
		{
			name: "partial match - confidence too low",
			anomaly: &Anomaly{
				ID:              "anom_4",
				AnomalyType:     "queue_depth_spike",
				ConfidenceScore: 0.7, // below 0.8 threshold
				Metrics:         map[string]interface{}{"queue_depth": 5000},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := evaluator.EvaluateAnomaly(tt.anomaly)
			assert.Equal(t, tt.expected, len(matches))
		})
	}
}

func TestRuleEvaluator_EvaluateCondition(t *testing.T) {
	evaluator := NewRuleEvaluator([]Rule{})
	
	anomaly := &Anomaly{
		ID:                 "test_anom",
		AnomalyType:        "queue_depth_spike",
		ConfidenceScore:    0.85,
		AffectedComponents: []string{"node1", "node2"},
		Metrics: map[string]interface{}{
			"queue_depth":    5000,
			"memory_usage":   75.5,
			"connection_count": 1200,
		},
		Context: map[string]interface{}{
			"cluster_id": "prod-cluster",
			"region":     "us-east-1",
		},
	}

	tests := []struct {
		name      string
		condition Condition
		expected  bool
	}{
		{
			name:      "string equality - match",
			condition: Condition{Field: "anomaly_type", Operator: "eq", Value: "queue_depth_spike"},
			expected:  true,
		},
		{
			name:      "string equality - no match",
			condition: Condition{Field: "anomaly_type", Operator: "eq", Value: "memory_pressure"},
			expected:  false,
		},
		{
			name:      "numeric greater than - true",
			condition: Condition{Field: "confidence_score", Operator: "gt", Value: 0.8},
			expected:  true,
		},
		{
			name:      "numeric greater than - false",
			condition: Condition{Field: "confidence_score", Operator: "gt", Value: 0.9},
			expected:  false,
		},
		{
			name:      "numeric greater than or equal - true",
			condition: Condition{Field: "confidence_score", Operator: "gte", Value: 0.85},
			expected:  true,
		},
		{
			name:      "numeric less than - true",
			condition: Condition{Field: "metrics.memory_usage", Operator: "lt", Value: 80.0},
			expected:  true,
		},
		{
			name:      "numeric less than or equal - true",
			condition: Condition{Field: "metrics.memory_usage", Operator: "lte", Value: 75.5},
			expected:  true,
		},
		{
			name:      "affected components count",
			condition: Condition{Field: "affected_components.count", Operator: "eq", Value: 2},
			expected:  true,
		},
		{
			name:      "contains operator",
			condition: Condition{Field: "context.cluster_id", Operator: "contains", Value: "prod"},
			expected:  true,
		},
		{
			name:      "in operator",
			condition: Condition{Field: "context.region", Operator: "in", Value: []interface{}{"us-east-1", "us-west-2"}},
			expected:  true,
		},
		{
			name:      "not equal operator",
			condition: Condition{Field: "anomaly_type", Operator: "ne", Value: "memory_pressure"},
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluator.evaluateCondition(tt.condition, anomaly)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRuleEvaluator_GetFieldValue(t *testing.T) {
	evaluator := NewRuleEvaluator([]Rule{})
	
	anomaly := &Anomaly{
		AnomalyType:        "test_type",
		ConfidenceScore:    0.75,
		AffectedComponents: []string{"comp1", "comp2", "comp3"},
		Metrics: map[string]interface{}{
			"metric1": 100,
			"metric2": "test_value",
		},
		Context: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
	}

	tests := []struct {
		name     string
		field    string
		expected interface{}
	}{
		{
			name:     "anomaly_type field",
			field:    "anomaly_type",
			expected: "test_type",
		},
		{
			name:     "confidence_score field",
			field:    "confidence_score",
			expected: 0.75,
		},
		{
			name:     "affected_components count",
			field:    "affected_components.count",
			expected: 3,
		},
		{
			name:     "metrics field",
			field:    "metrics.metric1",
			expected: 100,
		},
		{
			name:     "context field",
			field:    "context.key1",
			expected: "value1",
		},
		{
			name:     "non-existent field",
			field:    "non_existent",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluator.getFieldValue(tt.field, anomaly)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRuleEvaluator_CompareValues(t *testing.T) {
	evaluator := NewRuleEvaluator([]Rule{})

	tests := []struct {
		name           string
		fieldValue     interface{}
		operator       string
		conditionValue interface{}
		expected       bool
	}{
		{
			name:           "equal strings",
			fieldValue:     "test",
			operator:       "eq",
			conditionValue: "test",
			expected:       true,
		},
		{
			name:           "not equal strings",
			fieldValue:     "test1",
			operator:       "ne",
			conditionValue: "test2",
			expected:       true,
		},
		{
			name:           "greater than numbers",
			fieldValue:     10,
			operator:       "gt",
			conditionValue: 5,
			expected:       true,
		},
		{
			name:           "less than numbers",
			fieldValue:     5,
			operator:       "lt",
			conditionValue: 10,
			expected:       true,
		},
		{
			name:           "contains string",
			fieldValue:     "hello world",
			operator:       "contains",
			conditionValue: "world",
			expected:       true,
		},
		{
			name:           "in slice",
			fieldValue:     "apple",
			operator:       "in",
			conditionValue: []interface{}{"apple", "banana", "orange"},
			expected:       true,
		},
		{
			name:           "not in slice",
			fieldValue:     "grape",
			operator:       "in",
			conditionValue: []interface{}{"apple", "banana", "orange"},
			expected:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluator.compareValues(tt.fieldValue, tt.operator, tt.conditionValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}