package recommendation

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
)

// RecommendationEngine generates actionable recommendations based on anomalies
type RecommendationEngine struct {
	rules   []RecommendationRule
	context RecommendationContext
}

// NewRecommendationEngine creates a new recommendation engine
func NewRecommendationEngine(rules []RecommendationRule, context RecommendationContext) *RecommendationEngine {
	return &RecommendationEngine{
		rules:   rules,
		context: context,
	}
}

// GenerateRecommendations generates recommendations for an anomaly
func (re *RecommendationEngine) GenerateRecommendations(anomaly *models.Anomaly) ([]*Recommendation, error) {
	recommendations := make([]*Recommendation, 0)

	// Find matching rules
	matchingRules := re.findMatchingRules(anomaly)
	if len(matchingRules) == 0 {
		// Generate default recommendation for unknown anomaly types
		defaultRec := re.generateDefaultRecommendation(anomaly)
		recommendations = append(recommendations, defaultRec)
	} else {
		// Generate recommendations from matching rules
		for _, rule := range matchingRules {
			rec := re.generateRecommendationFromRule(anomaly, rule)
			recommendations = append(recommendations, rec)
		}
	}

	// Enhance recommendations with context
	for _, rec := range recommendations {
		re.enhanceRecommendation(rec, anomaly)
	}

	// Sort by priority and confidence
	re.sortRecommendations(recommendations)

	return recommendations, nil
}

// findMatchingRules finds rules that match the given anomaly
func (re *RecommendationEngine) findMatchingRules(anomaly *models.Anomaly) []RecommendationRule {
	matchingRules := make([]RecommendationRule, 0)

	for _, rule := range re.rules {
		if re.ruleMatches(rule, anomaly) {
			matchingRules = append(matchingRules, rule)
		}
	}

	return matchingRules
}

// ruleMatches checks if a rule matches the given anomaly
func (re *RecommendationEngine) ruleMatches(rule RecommendationRule, anomaly *models.Anomaly) bool {
	// Check anomaly type
	if rule.AnomalyType != "" && rule.AnomalyType != anomaly.AnomalyType {
		return false
	}

	// Check severity
	if rule.Severity != "" && rule.Severity != anomaly.Severity {
		return false
	}

	// Check additional conditions
	for key, expectedValue := range rule.Conditions {
		if !re.checkCondition(key, expectedValue, anomaly) {
			return false
		}
	}

	return true
}

// checkCondition checks if a specific condition is met
func (re *RecommendationEngine) checkCondition(key string, expectedValue interface{}, anomaly *models.Anomaly) bool {
	switch key {
	case "confidence_threshold":
		if threshold, ok := expectedValue.(float64); ok {
			return anomaly.ConfidenceScore >= threshold
		}
	case "affected_components_count":
		if count, ok := expectedValue.(float64); ok {
			return len(anomaly.AffectedComponents) >= int(count)
		}
	case "component_type":
		if componentType, ok := expectedValue.(string); ok {
			for _, component := range anomaly.AffectedComponents {
				if strings.Contains(component, componentType) {
					return true
				}
			}
		}
	}
	
	// Check in anomaly context
	if anomaly.Context != nil {
		if contextValue, exists := anomaly.Context[key]; exists {
			return contextValue == expectedValue
		}
	}

	return false
}

// generateRecommendationFromRule generates a recommendation from a matching rule
func (re *RecommendationEngine) generateRecommendationFromRule(anomaly *models.Anomaly, rule RecommendationRule) *Recommendation {
	now := time.Now()
	
	rec := &Recommendation{
		ID:                 fmt.Sprintf("rec_%s_%d", anomaly.ID, now.Unix()),
		Title:              re.interpolateTemplate(rule.Template.Title, anomaly),
		Description:        re.interpolateTemplate(rule.Template.Description, anomaly),
		Priority:           rule.Priority,
		ActionType:         rule.ActionType,
		AnomalyID:          anomaly.ID,
		AffectedComponents: anomaly.AffectedComponents,
		RiskLevel:          rule.RiskLevel,
		RiskDescription:    re.interpolateTemplate(rule.Template.RiskDescription, anomaly),
		ExpectedImpact:     rule.ExpectedImpact,
		ImpactDescription:  re.interpolateTemplate(rule.Template.ImpactDescription, anomaly),
		EstimatedDuration:  rule.Template.EstimatedDuration,
		Steps:              re.interpolateSteps(rule.Template.Steps, anomaly),
		Prerequisites:      rule.Template.Prerequisites,
		RollbackProcedure:  re.interpolateSteps(rule.Template.RollbackProcedure, anomaly),
		CreatedAt:          now,
		UpdatedAt:          now,
		Confidence:         re.calculateConfidence(anomaly, rule),
		BusinessImpact:     re.assessBusinessImpact(anomaly),
		Metadata:           make(map[string]interface{}),
	}

	return rec
}

// generateDefaultRecommendation generates a default recommendation for unknown anomaly types
func (re *RecommendationEngine) generateDefaultRecommendation(anomaly *models.Anomaly) *Recommendation {
	now := time.Now()
	
	return &Recommendation{
		ID:                 fmt.Sprintf("rec_%s_%d", anomaly.ID, now.Unix()),
		Title:              fmt.Sprintf("Investigate %s Anomaly", anomaly.AnomalyType),
		Description:        fmt.Sprintf("An anomaly of type '%s' has been detected. Manual investigation is recommended to determine the appropriate action.", anomaly.AnomalyType),
		Priority:           re.mapSeverityToPriority(anomaly.Severity),
		ActionType:         ActionTypeInvestigation,
		AnomalyID:          anomaly.ID,
		AffectedComponents: anomaly.AffectedComponents,
		RiskLevel:          RiskLevelLow,
		RiskDescription:    "Low risk - investigation only, no automated actions",
		ExpectedImpact:     ImpactLevelLow,
		ImpactDescription:  "Investigation should have minimal impact on system performance",
		EstimatedDuration:  30 * time.Minute,
		Steps: []ActionStep{
			{
				StepNumber:  1,
				Description: "Review anomaly details and affected components",
			},
			{
				StepNumber:  2,
				Description: "Check system logs for related errors or warnings",
			},
			{
				StepNumber:  3,
				Description: "Monitor system metrics for trends",
			},
			{
				StepNumber:  4,
				Description: "Determine if manual intervention is required",
			},
		},
		Prerequisites:     []string{"Access to monitoring dashboards", "System logs access"},
		RollbackProcedure: []ActionStep{},
		CreatedAt:         now,
		UpdatedAt:         now,
		Confidence:        0.7,
		BusinessImpact:    re.assessBusinessImpact(anomaly),
		Metadata:          map[string]interface{}{"generated_by": "default_rule"},
	}
}

// enhanceRecommendation enhances a recommendation with additional context
func (re *RecommendationEngine) enhanceRecommendation(rec *Recommendation, anomaly *models.Anomaly) {
	// Add cluster context
	rec.Metadata["cluster_nodes"] = re.context.ClusterInfo.NodeCount
	rec.Metadata["cluster_memory"] = re.context.ClusterInfo.TotalMemory
	rec.Metadata["cluster_version"] = re.context.ClusterInfo.Version

	// Add historical context
	if len(re.context.HistoricalData) > 0 {
		similarAnomalies := re.findSimilarAnomalies(anomaly)
		rec.Metadata["similar_anomalies_count"] = len(similarAnomalies)
		
		if len(similarAnomalies) > 0 {
			rec.Metadata["last_similar_anomaly"] = similarAnomalies[0].Timestamp
		}
	}

	// Adjust priority based on current load
	if re.isHighLoad() {
		rec.Priority = re.increasePriority(rec.Priority)
		rec.Metadata["priority_adjusted"] = "increased_due_to_high_load"
	}

	// Add maintenance window information
	if re.context.MaintenanceWindow != nil {
		rec.Metadata["maintenance_window"] = map[string]interface{}{
			"start": re.context.MaintenanceWindow.Start,
			"end":   re.context.MaintenanceWindow.End,
		}
		
		// Adjust timing recommendations for high-risk actions
		if rec.RiskLevel == RiskLevelHigh {
			rec.Metadata["recommended_execution_time"] = "during_maintenance_window"
		}
	}
}

// sortRecommendations sorts recommendations by priority and confidence
func (re *RecommendationEngine) sortRecommendations(recommendations []*Recommendation) {
	sort.Slice(recommendations, func(i, j int) bool {
		// First sort by priority
		priorityOrder := map[RecommendationPriority]int{
			RecommendationPriorityCritical: 4,
			RecommendationPriorityHigh:     3,
			RecommendationPriorityMedium:   2,
			RecommendationPriorityLow:      1,
		}
		
		if priorityOrder[recommendations[i].Priority] != priorityOrder[recommendations[j].Priority] {
			return priorityOrder[recommendations[i].Priority] > priorityOrder[recommendations[j].Priority]
		}
		
		// Then sort by confidence
		return recommendations[i].Confidence > recommendations[j].Confidence
	})
}

// Helper methods

func (re *RecommendationEngine) interpolateTemplate(template string, anomaly *models.Anomaly) string {
	result := template
	result = strings.ReplaceAll(result, "{anomaly_type}", anomaly.AnomalyType)
	result = strings.ReplaceAll(result, "{severity}", anomaly.Severity)
	result = strings.ReplaceAll(result, "{confidence}", fmt.Sprintf("%.2f", anomaly.ConfidenceScore))
	result = strings.ReplaceAll(result, "{affected_components}", strings.Join(anomaly.AffectedComponents, ", "))
	
	return result
}

func (re *RecommendationEngine) interpolateSteps(steps []ActionStep, anomaly *models.Anomaly) []ActionStep {
	result := make([]ActionStep, len(steps))
	
	for i, step := range steps {
		result[i] = ActionStep{
			StepNumber:  step.StepNumber,
			Description: re.interpolateTemplate(step.Description, anomaly),
			Command:     re.interpolateTemplate(step.Command, anomaly),
			Expected:    re.interpolateTemplate(step.Expected, anomaly),
			Warning:     re.interpolateTemplate(step.Warning, anomaly),
		}
	}
	
	return result
}

func (re *RecommendationEngine) calculateConfidence(anomaly *models.Anomaly, rule RecommendationRule) float64 {
	baseConfidence := anomaly.ConfidenceScore
	
	// Adjust based on historical data
	similarAnomalies := re.findSimilarAnomalies(anomaly)
	if len(similarAnomalies) > 5 {
		baseConfidence += 0.1 // Increase confidence if we've seen this before
	}
	
	// Adjust based on affected components count
	if len(anomaly.AffectedComponents) > 1 {
		baseConfidence += 0.05 // Slightly more confident if multiple components affected
	}
	
	// Cap at 1.0
	if baseConfidence > 1.0 {
		baseConfidence = 1.0
	}
	
	return baseConfidence
}

func (re *RecommendationEngine) assessBusinessImpact(anomaly *models.Anomaly) BusinessImpact {
	impact := BusinessImpact{
		Severity:         anomaly.Severity,
		AffectedServices: re.mapComponentsToServices(anomaly.AffectedComponents),
		UserImpact:       re.assessUserImpact(anomaly),
		RevenueImpact:    re.assessRevenueImpact(anomaly),
		SLAImpact:        re.assessSLAImpact(anomaly),
	}
	
	// Estimate downtime based on anomaly type and severity
	switch anomaly.Severity {
	case "critical":
		impact.EstimatedDowntime = 15 * time.Minute
	case "high":
		impact.EstimatedDowntime = 5 * time.Minute
	case "medium":
		impact.EstimatedDowntime = 2 * time.Minute
	default:
		impact.EstimatedDowntime = 0
	}
	
	return impact
}

func (re *RecommendationEngine) mapSeverityToPriority(severity string) RecommendationPriority {
	switch severity {
	case "critical":
		return RecommendationPriorityCritical
	case "high":
		return RecommendationPriorityHigh
	case "medium":
		return RecommendationPriorityMedium
	case "low":
		return RecommendationPriorityLow
	default:
		return RecommendationPriorityMedium
	}
}

func (re *RecommendationEngine) findSimilarAnomalies(anomaly *models.Anomaly) []models.Anomaly {
	similar := make([]models.Anomaly, 0)
	
	for _, historical := range re.context.HistoricalData {
		if historical.AnomalyType == anomaly.AnomalyType &&
		   historical.Severity == anomaly.Severity {
			similar = append(similar, historical)
		}
	}
	
	// Sort by timestamp (most recent first)
	sort.Slice(similar, func(i, j int) bool {
		return similar[i].Timestamp.After(similar[j].Timestamp)
	})
	
	return similar
}

func (re *RecommendationEngine) isHighLoad() bool {
	if load, exists := re.context.CurrentLoad["cpu_usage"]; exists {
		if cpuUsage, ok := load.(float64); ok {
			return cpuUsage > 80.0
		}
	}
	
	if load, exists := re.context.CurrentLoad["memory_usage"]; exists {
		if memUsage, ok := load.(float64); ok {
			return memUsage > 85.0
		}
	}
	
	return false
}

func (re *RecommendationEngine) increasePriority(priority RecommendationPriority) RecommendationPriority {
	switch priority {
	case RecommendationPriorityLow:
		return RecommendationPriorityMedium
	case RecommendationPriorityMedium:
		return RecommendationPriorityHigh
	case RecommendationPriorityHigh:
		return RecommendationPriorityCritical
	default:
		return priority
	}
}

func (re *RecommendationEngine) mapComponentsToServices(components []string) []string {
	services := make([]string, 0)
	serviceMap := make(map[string]bool)
	
	for _, component := range components {
		// Map component names to service names
		if strings.Contains(component, "queue") {
			serviceMap["message_processing"] = true
		}
		if strings.Contains(component, "node") {
			serviceMap["cluster_management"] = true
		}
		if strings.Contains(component, "connection") {
			serviceMap["client_connectivity"] = true
		}
	}
	
	for service := range serviceMap {
		services = append(services, service)
	}
	
	return services
}

func (re *RecommendationEngine) assessUserImpact(anomaly *models.Anomaly) string {
	switch anomaly.Severity {
	case "critical":
		return "High - Users may experience service unavailability"
	case "high":
		return "Medium - Users may experience degraded performance"
	case "medium":
		return "Low - Users may experience minor delays"
	default:
		return "Minimal - No significant user impact expected"
	}
}

func (re *RecommendationEngine) assessRevenueImpact(anomaly *models.Anomaly) string {
	switch anomaly.Severity {
	case "critical":
		return "High - Potential revenue loss due to service disruption"
	case "high":
		return "Medium - Possible revenue impact from performance issues"
	case "medium":
		return "Low - Minimal revenue impact expected"
	default:
		return "None - No revenue impact expected"
	}
}

func (re *RecommendationEngine) assessSLAImpact(anomaly *models.Anomaly) bool {
	return anomaly.Severity == "critical" || anomaly.Severity == "high"
}

// UpdateContext updates the recommendation context
func (re *RecommendationEngine) UpdateContext(context RecommendationContext) {
	re.context = context
}

// AddRule adds a new recommendation rule
func (re *RecommendationEngine) AddRule(rule RecommendationRule) {
	re.rules = append(re.rules, rule)
}

// GetRules returns all recommendation rules
func (re *RecommendationEngine) GetRules() []RecommendationRule {
	return re.rules
}