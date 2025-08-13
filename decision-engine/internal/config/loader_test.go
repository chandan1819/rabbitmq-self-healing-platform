package config

import (
	"io/ioutil"
	"os"
	"testing"

	"decision-engine/internal/engine"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadRules(t *testing.T) {
	// Create a temporary YAML file for testing
	testRulesYAML := `
version: "1.0"
rules:
  - id: "test_rule_1"
    name: "Test Rule 1"
    description: "A test rule for unit testing"
    conditions:
      - field: "anomaly_type"
        operator: "eq"
        value: "test_anomaly"
      - field: "confidence_score"
        operator: "gte"
        value: 0.8
    action: "queue_rebalance"
    severity: "high"
    priority: 90
    parameters:
      test_param: "test_value"
      numeric_param: 42

  - id: "test_rule_2"
    name: "Test Rule 2"
    description: "Another test rule"
    conditions:
      - field: "metrics.cpu_usage"
        operator: "gt"
        value: 80
    action: "alert"
    severity: "medium"
    priority: 50
`

	// Create temporary file
	tmpFile, err := ioutil.TempFile("", "test_rules_*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(testRulesYAML)
	require.NoError(t, err)
	tmpFile.Close()

	// Test loading rules
	rules, err := LoadRules(tmpFile.Name())
	require.NoError(t, err)
	assert.Len(t, rules, 2)

	// Validate first rule
	rule1 := rules[0]
	assert.Equal(t, "test_rule_1", rule1.ID)
	assert.Equal(t, "Test Rule 1", rule1.Name)
	assert.Equal(t, "A test rule for unit testing", rule1.Description)
	assert.Equal(t, engine.ActionQueueRebalance, rule1.Action)
	assert.Equal(t, engine.SeverityHigh, rule1.Severity)
	assert.Equal(t, 90, rule1.Priority)
	assert.Len(t, rule1.Conditions, 2)

	// Validate conditions
	assert.Equal(t, "anomaly_type", rule1.Conditions[0].Field)
	assert.Equal(t, "eq", rule1.Conditions[0].Operator)
	assert.Equal(t, "test_anomaly", rule1.Conditions[0].Value)

	assert.Equal(t, "confidence_score", rule1.Conditions[1].Field)
	assert.Equal(t, "gte", rule1.Conditions[1].Operator)
	assert.Equal(t, 0.8, rule1.Conditions[1].Value)

	// Validate parameters
	assert.Equal(t, "test_value", rule1.Parameters["test_param"])
	assert.Equal(t, 42, rule1.Parameters["numeric_param"])

	// Validate second rule
	rule2 := rules[1]
	assert.Equal(t, "test_rule_2", rule2.ID)
	assert.Equal(t, engine.ActionAlert, rule2.Action)
	assert.Equal(t, engine.SeverityMedium, rule2.Severity)
	assert.Equal(t, 50, rule2.Priority)
	assert.Len(t, rule2.Conditions, 1)
}

func TestLoadRules_FileNotFound(t *testing.T) {
	_, err := LoadRules("non_existent_file.yaml")
	assert.Error(t, err)
}

func TestLoadRules_InvalidYAML(t *testing.T) {
	// Create temporary file with invalid YAML
	tmpFile, err := ioutil.TempFile("", "invalid_rules_*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString("invalid: yaml: content: [")
	require.NoError(t, err)
	tmpFile.Close()

	_, err = LoadRules(tmpFile.Name())
	assert.Error(t, err)
}

func TestLoadRules_EmptyFile(t *testing.T) {
	// Create empty temporary file
	tmpFile, err := ioutil.TempFile("", "empty_rules_*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	rules, err := LoadRules(tmpFile.Name())
	require.NoError(t, err)
	assert.Empty(t, rules)
}

func TestLoadRules_ComplexConditions(t *testing.T) {
	// Test with more complex rule conditions
	complexRulesYAML := `
version: "1.0"
rules:
  - id: "complex_rule"
    name: "Complex Rule"
    description: "Rule with complex conditions"
    conditions:
      - field: "anomaly_type"
        operator: "in"
        value: ["type1", "type2", "type3"]
      - field: "metrics.memory_usage"
        operator: "between"
        value: [70, 90]
      - field: "affected_components.count"
        operator: "gte"
        value: 2
    action: "node_restart"
    severity: "critical"
    priority: 100
    parameters:
      restart_type: "graceful"
      timeout: 300
      notify_channels: ["email", "slack"]
`

	tmpFile, err := ioutil.TempFile("", "complex_rules_*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(complexRulesYAML)
	require.NoError(t, err)
	tmpFile.Close()

	rules, err := LoadRules(tmpFile.Name())
	require.NoError(t, err)
	assert.Len(t, rules, 1)

	rule := rules[0]
	assert.Equal(t, "complex_rule", rule.ID)
	assert.Equal(t, engine.ActionNodeRestart, rule.Action)
	assert.Equal(t, engine.SeverityCritical, rule.Severity)
	assert.Len(t, rule.Conditions, 3)

	// Check complex condition values
	assert.Equal(t, "in", rule.Conditions[0].Operator)
	inValues, ok := rule.Conditions[0].Value.([]interface{})
	assert.True(t, ok)
	assert.Len(t, inValues, 3)
	assert.Contains(t, inValues, "type1")

	// Check parameters with different types
	assert.Equal(t, "graceful", rule.Parameters["restart_type"])
	assert.Equal(t, 300, rule.Parameters["timeout"])
	
	channels, ok := rule.Parameters["notify_channels"].([]interface{})
	assert.True(t, ok)
	assert.Len(t, channels, 2)
	assert.Contains(t, channels, "email")
	assert.Contains(t, channels, "slack")
}