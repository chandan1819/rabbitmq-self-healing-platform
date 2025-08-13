package models

import "time"

// AnomalySeverity represents the severity level of an anomaly
type AnomalySeverity string

const (
	SeverityLow      AnomalySeverity = "low"
	SeverityMedium   AnomalySeverity = "medium"
	SeverityHigh     AnomalySeverity = "high"
	SeverityCritical AnomalySeverity = "critical"
)

// Anomaly represents a detected anomaly in the system
type Anomaly struct {
	ID                 string            `json:"id"`
	Timestamp          time.Time         `json:"timestamp"`
	AnomalyType        string            `json:"anomaly_type"`
	Severity           AnomalySeverity   `json:"severity"`
	ConfidenceScore    float64           `json:"confidence_score"`
	AffectedComponents []string          `json:"affected_components"`
	Metrics            AnomalyMetrics    `json:"metrics"`
	Context            AnomalyContext    `json:"context"`
}

// AnomalyMetrics contains the metric details for an anomaly
type AnomalyMetrics struct {
	CurrentValue    float64   `json:"current_value"`
	ExpectedRange   [2]float64 `json:"expected_range"`
	DeviationScore  float64   `json:"deviation_score"`
}

// AnomalyContext provides additional context for an anomaly
type AnomalyContext struct {
	RelatedEvents []string `json:"related_events"`
	TimeWindow    string   `json:"time_window"`
}