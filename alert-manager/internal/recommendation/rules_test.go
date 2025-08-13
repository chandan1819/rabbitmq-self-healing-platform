package recommendation

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetDefaultRules(t *testing.T) {
	rules := GetDefaultRules()
	
	assert.NotEmpty(t, rules)
	assert.True(t, len(rules) >= 5) // Should have at least 5 default rules
	
	// Verify we have rules for common anomaly types
	anomalyTypes := make(map[string]bool)
	for _, rule := range rules {
		anomalyTypes[rule.AnomalyType] = true
	}
	
	expectedTypes := []string{
		"queue_depth_spike",
		"memory_leak",
		"connection_spike",
		"disk_space_low",
		"performance_degradation",
	}
	
	for _, expectedType := range expectedTypes {
		assert.True(t, anomalyTypes[expectedType], "Missing rule for anomaly type: %s", expectedType)
	}
}

func TestDefaultRules_QueueDepthSpike(t *testing.T) {
	rules := GetDefaultRules()
	
	var queueRule *RecommendationRule
	for _, rule := range rules {
		if rule.AnomalyType == "queue_depth_spike" && rule.Severity == "critical" {
			queueRule = &rule
			break
		}
	}
	
	assert.NotNil(t, queueRule, "Queue depth spike rule not found")
	assert.Equal(t, ActionTypeRebalance, queueRule.ActionType)
	assert.Equal(t, RecommendationPriorityCritical, queueRule.Priority)
	assert.Equal(t, RiskLevelMedium, queueRule.RiskLevel)
	assert.Equal(t, ImpactLevelHigh, queueRule.ExpectedImpact)
	assert.Equal(t, 10*time.Minute, queueRule.Template.EstimatedDuration)
	assert.NotEmpty(t, queueRule.Template.Steps)
	assert.NotEmpty(t, queueRule.Template.Prerequisites)
	assert.NotEmpty(t, queueRule.Template.RollbackProcedure)
}

func TestDefaultRules_MemoryLeak(t *testing.T) {
	rules := GetDefaultRules()
	
	var memoryRule *RecommendationRule
	for _, rule := range rules {
		if rule.AnomalyType == "memory_leak" && rule.Severity == "high" {
			memoryRule = &rule
			break
		}
	}
	
	assert.NotNil(t, memoryRule, "Memory leak rule not found")
	assert.Equal(t, ActionTypeRestart, memoryRule.ActionType)
	assert.Equal(t, RecommendationPriorityHigh, memoryRule.Priority)
	assert.Equal(t, RiskLevelHigh, memoryRule.RiskLevel)
	assert.Equal(t, ImpactLevelHigh, memoryRule.ExpectedImpact)
	assert.Equal(t, 15*time.Minute, memoryRule.Template.EstimatedDuration)
	assert.Len(t, memoryRule.Template.Steps, 6) // Should have 6 steps for node restart
}

func TestDefaultRules_ConnectionSpike(t *testing.T) {
	rules := GetDefaultRules()
	
	var connectionRule *RecommendationRule
	for _, rule := range rules {
		if rule.AnomalyType == "connection_spike" {
			connectionRule = &rule
			break
		}
	}
	
	assert.NotNil(t, connectionRule, "Connection spike rule not found")
	assert.Equal(t, ActionTypeConfiguration, connectionRule.ActionType)
	assert.Equal(t, RecommendationPriorityMedium, connectionRule.Priority)
	assert.Equal(t, RiskLevelLow, connectionRule.RiskLevel)
	assert.Equal(t, ImpactLevelMedium, connectionRule.ExpectedImpact)
}

func TestDefaultRules_DiskSpaceLow(t *testing.T) {
	rules := GetDefaultRules()
	
	var diskRule *RecommendationRule
	for _, rule := range rules {
		if rule.AnomalyType == "disk_space_low" {
			diskRule = &rule
			break
		}
	}
	
	assert.NotNil(t, diskRule, "Disk space low rule not found")
	assert.Equal(t, ActionTypeCleanup, diskRule.ActionType)
	assert.Equal(t, RecommendationPriorityHigh, diskRule.Priority)
	assert.Equal(t, RiskLevelMedium, diskRule.RiskLevel)
	assert.Equal(t, ImpactLevelHigh, diskRule.ExpectedImpact)
	assert.Equal(t, 20*time.Minute, diskRule.Template.EstimatedDuration)
}

func TestDefaultRules_PerformanceDegradation(t *testing.T) {
	rules := GetDefaultRules()
	
	var perfRule *RecommendationRule
	for _, rule := range rules {
		if rule.AnomalyType == "performance_degradation" {
			perfRule = &rule
			break
		}
	}
	
	assert.NotNil(t, perfRule, "Performance degradation rule not found")
	assert.Equal(t, ActionTypeMonitoring, perfRule.ActionType)
	assert.Equal(t, RecommendationPriorityMedium, perfRule.Priority)
	assert.Equal(t, RiskLevelLow, perfRule.RiskLevel)
	assert.Equal(t, ImpactLevelMedium, perfRule.ExpectedImpact)
	assert.Equal(t, 30*time.Minute, perfRule.Template.EstimatedDuration)
}

func TestDefaultRules_AllHaveRequiredFields(t *testing.T) {
	rules := GetDefaultRules()
	
	for i, rule := range rules {
		t.Run(fmt.Sprintf("Rule_%d_%s", i, rule.AnomalyType), func(t *testing.T) {
			assert.NotEmpty(t, rule.AnomalyType, "AnomalyType should not be empty")
			assert.NotEmpty(t, rule.ActionType, "ActionType should not be empty")
			assert.NotEmpty(t, rule.Priority, "Priority should not be empty")
			assert.NotEmpty(t, rule.RiskLevel, "RiskLevel should not be empty")
			assert.NotEmpty(t, rule.ExpectedImpact, "ExpectedImpact should not be empty")
			
			// Template validation
			assert.NotEmpty(t, rule.Template.Title, "Template title should not be empty")
			assert.NotEmpty(t, rule.Template.Description, "Template description should not be empty")
			assert.NotEmpty(t, rule.Template.RiskDescription, "Template risk description should not be empty")
			assert.NotEmpty(t, rule.Template.ImpactDescription, "Template impact description should not be empty")
			assert.True(t, rule.Template.EstimatedDuration > 0, "Template estimated duration should be positive")
			
			// Steps validation
			for j, step := range rule.Template.Steps {
				assert.True(t, step.StepNumber > 0, "Step %d should have positive step number", j)
				assert.NotEmpty(t, step.Description, "Step %d should have description", j)
			}
		})
	}
}

func TestDefaultRules_StepNumbering(t *testing.T) {
	rules := GetDefaultRules()
	
	for _, rule := range rules {
		t.Run(rule.AnomalyType, func(t *testing.T) {
			// Check that step numbers are sequential starting from 1
			for i, step := range rule.Template.Steps {
				expectedStepNumber := i + 1
				assert.Equal(t, expectedStepNumber, step.StepNumber, 
					"Step %d should have step number %d", i, expectedStepNumber)
			}
			
			// Check rollback procedure step numbering
			for i, step := range rule.Template.RollbackProcedure {
				expectedStepNumber := i + 1
				assert.Equal(t, expectedStepNumber, step.StepNumber,
					"Rollback step %d should have step number %d", i, expectedStepNumber)
			}
		})
	}
}