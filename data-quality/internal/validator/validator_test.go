package validator

import (
	"math"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/stretchr/testify/assert"
)

func TestNewValidator(t *testing.T) {
	validator := NewValidator()
	
	assert.NotNil(t, validator)
	assert.Greater(t, len(validator.rules), 0, "Should have default rules")
}

func TestValidator_ValidateRequiredFields(t *testing.T) {
	validator := NewValidator()
	
	tests := []struct {
		name    string
		metric  models.Metric
		wantErr bool
	}{
		{
			name: "valid metric",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				Timestamp: time.Now(),
				Value:     100,
			},
			wantErr: false,
		},
		{
			name: "missing name",
			metric: models.Metric{
				NodeID:    "rabbit@node1",
				Timestamp: time.Now(),
				Value:     100,
			},
			wantErr: true,
		},
		{
			name: "missing node ID",
			metric: models.Metric{
				Name:      "queue_depth",
				Timestamp: time.Now(),
				Value:     100,
			},
			wantErr: true,
		},
		{
			name: "missing timestamp",
			metric: models.Metric{
				Name:   "queue_depth",
				NodeID: "rabbit@node1",
				Value:  100,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.validateRequiredFields(tt.metric)
			
			if tt.wantErr {
				assert.False(t, result.IsValid)
				assert.NotEmpty(t, result.Message)
			} else {
				assert.True(t, result.IsValid)
			}
		})
	}
}

func TestValidator_ValidateTimestamp(t *testing.T) {
	validator := NewValidator()
	now := time.Now()
	
	tests := []struct {
		name      string
		timestamp time.Time
		wantErr   bool
		severity  ValidationSeverity
	}{
		{
			name:      "current timestamp",
			timestamp: now,
			wantErr:   false,
		},
		{
			name:      "timestamp 1 hour ago",
			timestamp: now.Add(-time.Hour),
			wantErr:   false,
		},
		{
			name:      "timestamp 8 days ago",
			timestamp: now.Add(-8 * 24 * time.Hour),
			wantErr:   true,
			severity:  SeverityWarning,
		},
		{
			name:      "timestamp 2 hours in future",
			timestamp: now.Add(2 * time.Hour),
			wantErr:   true,
			severity:  SeverityError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric := models.Metric{
				Name:      "test",
				NodeID:    "node1",
				Timestamp: tt.timestamp,
			}
			
			result := validator.validateTimestamp(metric)
			
			if tt.wantErr {
				assert.False(t, result.IsValid)
				assert.Equal(t, tt.severity, result.Severity)
			} else {
				assert.True(t, result.IsValid)
			}
		})
	}
}

func TestValidator_ValidateValueRange(t *testing.T) {
	validator := NewValidator()
	
	tests := []struct {
		name       string
		metricName string
		value      float64
		wantErr    bool
		severity   ValidationSeverity
	}{
		{
			name:       "valid memory usage",
			metricName: "memory_usage",
			value:      75.5,
			wantErr:    false,
		},
		{
			name:       "invalid memory usage - negative",
			metricName: "memory_usage",
			value:      -10,
			wantErr:    true,
			severity:   SeverityWarning,
		},
		{
			name:       "invalid memory usage - over 100",
			metricName: "memory_usage",
			value:      150,
			wantErr:    true,
			severity:   SeverityWarning,
		},
		{
			name:       "valid queue depth",
			metricName: "queue_depth",
			value:      1000,
			wantErr:    false,
		},
		{
			name:       "invalid queue depth - negative",
			metricName: "queue_depth",
			value:      -5,
			wantErr:    true,
			severity:   SeverityError,
		},
		{
			name:       "suspicious queue depth - very high",
			metricName: "queue_depth",
			value:      2000000,
			wantErr:    true,
			severity:   SeverityWarning,
		},
		{
			name:       "NaN value",
			metricName: "cpu_usage",
			value:      math.NaN(),
			wantErr:    true,
			severity:   SeverityError,
		},
		{
			name:       "infinite value",
			metricName: "cpu_usage",
			value:      math.Inf(1),
			wantErr:    true,
			severity:   SeverityError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metric := models.Metric{
				Name:      tt.metricName,
				NodeID:    "node1",
				Timestamp: time.Now(),
				Value:     tt.value,
			}
			
			result := validator.validateValueRange(metric)
			
			if tt.wantErr {
				assert.False(t, result.IsValid)
				assert.Equal(t, tt.severity, result.Severity)
				assert.NotEmpty(t, result.Message)
			} else {
				assert.True(t, result.IsValid)
			}
		})
	}
}

func TestValidator_ValidateDataType(t *testing.T) {
	validator := NewValidator()
	
	tests := []struct {
		name    string
		metric  models.Metric
		wantErr bool
	}{
		{
			name: "valid metric",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				QueueName: "orders.processing",
				Tags: map[string]string{
					"cluster": "production",
					"env":     "prod",
				},
			},
			wantErr: false,
		},
		{
			name: "metric name too long",
			metric: models.Metric{
				Name:   string(make([]byte, 101)), // 101 characters
				NodeID: "rabbit@node1",
			},
			wantErr: true,
		},
		{
			name: "node ID too long",
			metric: models.Metric{
				Name:   "queue_depth",
				NodeID: string(make([]byte, 101)), // 101 characters
			},
			wantErr: true,
		},
		{
			name: "queue name too long",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				QueueName: string(make([]byte, 201)), // 201 characters
			},
			wantErr: true,
		},
		{
			name: "tag key too long",
			metric: models.Metric{
				Name:   "queue_depth",
				NodeID: "rabbit@node1",
				Tags: map[string]string{
					string(make([]byte, 51)): "value", // 51 characters
				},
			},
			wantErr: true,
		},
		{
			name: "tag value too long",
			metric: models.Metric{
				Name:   "queue_depth",
				NodeID: "rabbit@node1",
				Tags: map[string]string{
					"key": string(make([]byte, 101)), // 101 characters
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validator.validateDataType(tt.metric)
			
			if tt.wantErr {
				assert.False(t, result.IsValid)
				assert.NotEmpty(t, result.Message)
			} else {
				assert.True(t, result.IsValid)
			}
		})
	}
}

func TestValidator_ValidateMetric(t *testing.T) {
	validator := NewValidator()
	
	// Valid metric should pass all validations
	validMetric := models.Metric{
		Name:      "queue_depth",
		NodeID:    "rabbit@node1",
		Timestamp: time.Now(),
		Value:     100,
		QueueName: "orders.processing",
		Tags: map[string]string{
			"cluster": "production",
		},
	}
	
	results := validator.ValidateMetric(validMetric)
	assert.Empty(t, results, "Valid metric should have no validation errors")
	
	// Invalid metric should fail validations
	invalidMetric := models.Metric{
		Name:      "", // Missing name
		NodeID:    "rabbit@node1",
		Timestamp: time.Now().Add(2 * time.Hour), // Future timestamp
		Value:     math.NaN(),                    // NaN value
	}
	
	results = validator.ValidateMetric(invalidMetric)
	assert.NotEmpty(t, results, "Invalid metric should have validation errors")
	assert.Greater(t, len(results), 1, "Should have multiple validation errors")
}

func TestValidator_ValidateMetrics(t *testing.T) {
	validator := NewValidator()
	
	metrics := []models.Metric{
		{
			Name:      "queue_depth",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     100,
		},
		{
			Name:      "", // Invalid - missing name
			NodeID:    "rabbit@node2",
			Timestamp: time.Now(),
			Value:     200,
		},
	}
	
	results := validator.ValidateMetrics(metrics)
	
	// Should have validation errors for the second metric only
	assert.Len(t, results, 1, "Should have validation errors for one metric")
}

func TestValidationSeverity_String(t *testing.T) {
	tests := []struct {
		severity ValidationSeverity
		expected string
	}{
		{SeverityInfo, "INFO"},
		{SeverityWarning, "WARNING"},
		{SeverityError, "ERROR"},
		{SeverityCritical, "CRITICAL"},
		{ValidationSeverity(999), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.severity.String())
		})
	}
}

func TestValidator_AddRule(t *testing.T) {
	validator := NewValidator()
	initialRuleCount := len(validator.rules)
	
	customRule := ValidationRule{
		Name:        "custom_rule",
		Description: "A custom validation rule",
		Validator: func(metric models.Metric) ValidationResult {
			return ValidationResult{IsValid: true}
		},
	}
	
	validator.AddRule(customRule)
	
	assert.Equal(t, initialRuleCount+1, len(validator.rules))
}