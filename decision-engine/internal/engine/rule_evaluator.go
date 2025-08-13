package engine

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// RuleEvaluator evaluates rules against anomalies
type RuleEvaluator struct {
	rules []Rule
}

// NewRuleEvaluator creates a new rule evaluator
func NewRuleEvaluator(rules []Rule) *RuleEvaluator {
	return &RuleEvaluator{
		rules: rules,
	}
}

// EvaluateAnomaly evaluates an anomaly against all rules and returns matching rules
func (re *RuleEvaluator) EvaluateAnomaly(anomaly *Anomaly) []Rule {
	var matchingRules []Rule
	
	for _, rule := range re.rules {
		if re.evaluateRule(rule, anomaly) {
			matchingRules = append(matchingRules, rule)
		}
	}
	
	return matchingRules
}

// evaluateRule checks if a rule matches an anomaly
func (re *RuleEvaluator) evaluateRule(rule Rule, anomaly *Anomaly) bool {
	for _, condition := range rule.Conditions {
		if !re.evaluateCondition(condition, anomaly) {
			return false
		}
	}
	return true
}

// evaluateCondition evaluates a single condition against an anomaly
func (re *RuleEvaluator) evaluateCondition(condition Condition, anomaly *Anomaly) bool {
	fieldValue := re.getFieldValue(condition.Field, anomaly)
	if fieldValue == nil {
		return false
	}
	
	return re.compareValues(fieldValue, condition.Operator, condition.Value)
}

// getFieldValue extracts a field value from an anomaly
func (re *RuleEvaluator) getFieldValue(field string, anomaly *Anomaly) interface{} {
	parts := strings.Split(field, ".")
	
	switch parts[0] {
	case "anomaly_type":
		return anomaly.AnomalyType
	case "confidence_score":
		return anomaly.ConfidenceScore
	case "affected_components":
		if len(parts) > 1 && parts[1] == "count" {
			return len(anomaly.AffectedComponents)
		}
		return anomaly.AffectedComponents
	case "metrics":
		if len(parts) > 1 {
			if value, exists := anomaly.Metrics[parts[1]]; exists {
				return value
			}
		}
		return anomaly.Metrics
	case "context":
		if len(parts) > 1 {
			if value, exists := anomaly.Context[parts[1]]; exists {
				return value
			}
		}
		return anomaly.Context
	default:
		return nil
	}
}

// compareValues compares two values using the specified operator
func (re *RuleEvaluator) compareValues(fieldValue interface{}, operator string, conditionValue interface{}) bool {
	switch operator {
	case "eq", "==":
		return reflect.DeepEqual(fieldValue, conditionValue)
	case "ne", "!=":
		return !reflect.DeepEqual(fieldValue, conditionValue)
	case "gt", ">":
		return re.compareNumeric(fieldValue, conditionValue, func(a, b float64) bool { return a > b })
	case "gte", ">=":
		return re.compareNumeric(fieldValue, conditionValue, func(a, b float64) bool { return a >= b })
	case "lt", "<":
		return re.compareNumeric(fieldValue, conditionValue, func(a, b float64) bool { return a < b })
	case "lte", "<=":
		return re.compareNumeric(fieldValue, conditionValue, func(a, b float64) bool { return a <= b })
	case "contains":
		return re.containsValue(fieldValue, conditionValue)
	case "in":
		return re.inSlice(fieldValue, conditionValue)
	default:
		return false
	}
}

// compareNumeric compares numeric values
func (re *RuleEvaluator) compareNumeric(fieldValue, conditionValue interface{}, compareFn func(float64, float64) bool) bool {
	fv, err1 := re.toFloat64(fieldValue)
	cv, err2 := re.toFloat64(conditionValue)
	
	if err1 != nil || err2 != nil {
		return false
	}
	
	return compareFn(fv, cv)
}

// toFloat64 converts a value to float64
func (re *RuleEvaluator) toFloat64(value interface{}) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case float32:
		return float64(v), nil
	case int:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", value)
	}
}

// containsValue checks if fieldValue contains conditionValue
func (re *RuleEvaluator) containsValue(fieldValue, conditionValue interface{}) bool {
	fieldStr := fmt.Sprintf("%v", fieldValue)
	conditionStr := fmt.Sprintf("%v", conditionValue)
	return strings.Contains(fieldStr, conditionStr)
}

// inSlice checks if fieldValue is in the conditionValue slice
func (re *RuleEvaluator) inSlice(fieldValue, conditionValue interface{}) bool {
	conditionSlice, ok := conditionValue.([]interface{})
	if !ok {
		return false
	}
	
	for _, item := range conditionSlice {
		if reflect.DeepEqual(fieldValue, item) {
			return true
		}
	}
	
	return false
}