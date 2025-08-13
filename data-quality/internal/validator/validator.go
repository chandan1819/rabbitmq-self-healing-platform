package validator

import (
	"fmt"
	"math"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
)

// ValidationRule represents a data validation rule
type ValidationRule struct {
	Name        string
	Description string
	Validator   func(models.Metric) ValidationResult
}

// ValidationResult represents the result of a validation check
type ValidationResult struct {
	IsValid bool
	Message string
	Severity ValidationSeverity
}

// ValidationSeverity indicates the severity of a validation failure
type ValidationSeverity int

const (
	SeverityInfo ValidationSeverity = iota
	SeverityWarning
	SeverityError
	SeverityCritical
)

// String returns the string representation of ValidationSeverity
func (s ValidationSeverity) String() string {
	switch s {
	case SeverityInfo:
		return "INFO"
	case SeverityWarning:
		return "WARNING"
	case SeverityError:
		return "ERROR"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

// Validator handles data quality validation
type Validator struct {
	rules []ValidationRule
}

// NewValidator creates a new validator with default rules
func NewValidator() *Validator {
	v := &Validator{
		rules: make([]ValidationRule, 0),
	}
	
	// Add default validation rules
	v.AddDefaultRules()
	
	return v
}

// AddRule adds a custom validation rule
func (v *Validator) AddRule(rule ValidationRule) {
	v.rules = append(v.rules, rule)
}

// ValidateMetric validates a single metric against all rules
func (v *Validator) ValidateMetric(metric models.Metric) []ValidationResult {
	results := make([]ValidationResult, 0)
	
	for _, rule := range v.rules {
		result := rule.Validator(metric)
		if !result.IsValid {
			results = append(results, result)
		}
	}
	
	return results
}

// ValidateMetrics validates multiple metrics
func (v *Validator) ValidateMetrics(metrics []models.Metric) map[string][]ValidationResult {
	results := make(map[string][]ValidationResult)
	
	for i, metric := range metrics {
		key := fmt.Sprintf("metric_%d", i)
		if metric.NodeID != "" {
			key = fmt.Sprintf("%s_%s_%s", metric.NodeID, metric.Name, metric.Timestamp.Format("20060102_150405"))
		}
		
		validationResults := v.ValidateMetric(metric)
		if len(validationResults) > 0 {
			results[key] = validationResults
		}
	}
	
	return results
}

// AddDefaultRules adds the standard validation rules
func (v *Validator) AddDefaultRules() {
	// Required fields validation
	v.AddRule(ValidationRule{
		Name:        "required_fields",
		Description: "Validates that required fields are present",
		Validator:   v.validateRequiredFields,
	})
	
	// Timestamp validation
	v.AddRule(ValidationRule{
		Name:        "timestamp_validation",
		Description: "Validates timestamp is within acceptable range",
		Validator:   v.validateTimestamp,
	})
	
	// Value range validation
	v.AddRule(ValidationRule{
		Name:        "value_range",
		Description: "Validates metric values are within reasonable ranges",
		Validator:   v.validateValueRange,
	})
	
	// Data type validation
	v.AddRule(ValidationRule{
		Name:        "data_type",
		Description: "Validates data types and formats",
		Validator:   v.validateDataType,
	})
	
	// Duplicate detection
	v.AddRule(ValidationRule{
		Name:        "duplicate_detection",
		Description: "Detects potential duplicate metrics",
		Validator:   v.validateDuplicates,
	})
}

// validateRequiredFields checks that all required fields are present
func (v *Validator) validateRequiredFields(metric models.Metric) ValidationResult {
	if metric.Name == "" {
		return ValidationResult{
			IsValid:  false,
			Message:  "Metric name is required",
			Severity: SeverityError,
		}
	}
	
	if metric.NodeID == "" {
		return ValidationResult{
			IsValid:  false,
			Message:  "Node ID is required",
			Severity: SeverityError,
		}
	}
	
	if metric.Timestamp.IsZero() {
		return ValidationResult{
			IsValid:  false,
			Message:  "Timestamp is required",
			Severity: SeverityError,
		}
	}
	
	return ValidationResult{IsValid: true}
}

// validateTimestamp checks timestamp validity
func (v *Validator) validateTimestamp(metric models.Metric) ValidationResult {
	now := time.Now()
	
	// Check if timestamp is too far in the past (more than 7 days)
	if metric.Timestamp.Before(now.Add(-7 * 24 * time.Hour)) {
		return ValidationResult{
			IsValid:  false,
			Message:  fmt.Sprintf("Timestamp is too old: %v", metric.Timestamp),
			Severity: SeverityWarning,
		}
	}
	
	// Check if timestamp is in the future (more than 1 hour)
	if metric.Timestamp.After(now.Add(time.Hour)) {
		return ValidationResult{
			IsValid:  false,
			Message:  fmt.Sprintf("Timestamp is in the future: %v", metric.Timestamp),
			Severity: SeverityError,
		}
	}
	
	return ValidationResult{IsValid: true}
}

// validateValueRange checks if metric values are within reasonable ranges
func (v *Validator) validateValueRange(metric models.Metric) ValidationResult {
	// Check for NaN or Inf values
	if math.IsNaN(metric.Value) {
		return ValidationResult{
			IsValid:  false,
			Message:  "Metric value is NaN",
			Severity: SeverityError,
		}
	}
	
	if math.IsInf(metric.Value, 0) {
		return ValidationResult{
			IsValid:  false,
			Message:  "Metric value is infinite",
			Severity: SeverityError,
		}
	}
	
	// Metric-specific range validation
	switch metric.Name {
	case "memory_usage":
		if metric.Value < 0 || metric.Value > 100 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Memory usage should be between 0-100%%, got: %.2f", metric.Value),
				Severity: SeverityWarning,
			}
		}
	case "cpu_usage":
		if metric.Value < 0 || metric.Value > 100 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("CPU usage should be between 0-100%%, got: %.2f", metric.Value),
				Severity: SeverityWarning,
			}
		}
	case "queue_depth":
		if metric.Value < 0 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Queue depth cannot be negative, got: %.2f", metric.Value),
				Severity: SeverityError,
			}
		}
		if metric.Value > 1000000 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Queue depth seems unusually high: %.0f", metric.Value),
				Severity: SeverityWarning,
			}
		}
	case "connection_count":
		if metric.Value < 0 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Connection count cannot be negative, got: %.2f", metric.Value),
				Severity: SeverityError,
			}
		}
	case "disk_usage":
		if metric.Value < 0 || metric.Value > 100 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Disk usage should be between 0-100%%, got: %.2f", metric.Value),
				Severity: SeverityWarning,
			}
		}
	}
	
	return ValidationResult{IsValid: true}
}

// validateDataType checks data type consistency
func (v *Validator) validateDataType(metric models.Metric) ValidationResult {
	// Check for reasonable string lengths
	if len(metric.Name) > 100 {
		return ValidationResult{
			IsValid:  false,
			Message:  fmt.Sprintf("Metric name is too long: %d characters", len(metric.Name)),
			Severity: SeverityWarning,
		}
	}
	
	if len(metric.NodeID) > 100 {
		return ValidationResult{
			IsValid:  false,
			Message:  fmt.Sprintf("Node ID is too long: %d characters", len(metric.NodeID)),
			Severity: SeverityWarning,
		}
	}
	
	if len(metric.QueueName) > 200 {
		return ValidationResult{
			IsValid:  false,
			Message:  fmt.Sprintf("Queue name is too long: %d characters", len(metric.QueueName)),
			Severity: SeverityWarning,
		}
	}
	
	// Validate tag values
	for key, value := range metric.Tags {
		if len(key) > 50 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Tag key is too long: %s (%d characters)", key, len(key)),
				Severity: SeverityWarning,
			}
		}
		if len(value) > 100 {
			return ValidationResult{
				IsValid:  false,
				Message:  fmt.Sprintf("Tag value is too long: %s (%d characters)", value, len(value)),
				Severity: SeverityWarning,
			}
		}
	}
	
	return ValidationResult{IsValid: true}
}

// validateDuplicates checks for potential duplicate metrics (simplified implementation)
func (v *Validator) validateDuplicates(metric models.Metric) ValidationResult {
	// This is a simplified implementation
	// In a real system, you'd maintain a cache of recent metrics for comparison
	
	// For now, just check if the metric has suspicious characteristics
	if metric.Value == 0 && metric.Name != "queue_depth" {
		return ValidationResult{
			IsValid:  false,
			Message:  "Metric value is zero, which might indicate a duplicate or missing data",
			Severity: SeverityInfo,
		}
	}
	
	return ValidationResult{IsValid: true}
}