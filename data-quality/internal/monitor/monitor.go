package monitor

import (
	"fmt"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-quality/internal/validator"
)

// QualityMetrics represents data quality metrics
type QualityMetrics struct {
	TotalMetrics       int64                            `json:"total_metrics"`
	ValidMetrics       int64                            `json:"valid_metrics"`
	InvalidMetrics     int64                            `json:"invalid_metrics"`
	ValidationErrors   map[string]int64                 `json:"validation_errors"`
	CompletenessScore  float64                          `json:"completeness_score"`
	ConsistencyScore   float64                          `json:"consistency_score"`
	TimelinessScore    float64                          `json:"timeliness_score"`
	LastUpdated        time.Time                        `json:"last_updated"`
	NodeMetrics        map[string]*NodeQualityMetrics   `json:"node_metrics"`
	MetricTypeMetrics  map[string]*MetricTypeMetrics    `json:"metric_type_metrics"`
}

// NodeQualityMetrics represents quality metrics for a specific node
type NodeQualityMetrics struct {
	NodeID           string    `json:"node_id"`
	TotalMetrics     int64     `json:"total_metrics"`
	ValidMetrics     int64     `json:"valid_metrics"`
	LastMetricTime   time.Time `json:"last_metric_time"`
	ExpectedInterval time.Duration `json:"expected_interval"`
	MissedIntervals  int64     `json:"missed_intervals"`
}

// MetricTypeMetrics represents quality metrics for a specific metric type
type MetricTypeMetrics struct {
	MetricName    string    `json:"metric_name"`
	TotalCount    int64     `json:"total_count"`
	ValidCount    int64     `json:"valid_count"`
	MinValue      float64   `json:"min_value"`
	MaxValue      float64   `json:"max_value"`
	AvgValue      float64   `json:"avg_value"`
	LastSeen      time.Time `json:"last_seen"`
	OutOfRange    int64     `json:"out_of_range"`
}

// Monitor handles data quality monitoring and reporting
type Monitor struct {
	validator       *validator.Validator
	metrics         *QualityMetrics
	metricsMutex    sync.RWMutex
	expectedNodes   map[string]time.Duration // Expected reporting intervals per node
	expectedMetrics map[string]time.Duration // Expected intervals per metric type
}

// NewMonitor creates a new data quality monitor
func NewMonitor() *Monitor {
	return &Monitor{
		validator: validator.NewValidator(),
		metrics: &QualityMetrics{
			ValidationErrors:  make(map[string]int64),
			NodeMetrics:       make(map[string]*NodeQualityMetrics),
			MetricTypeMetrics: make(map[string]*MetricTypeMetrics),
			LastUpdated:       time.Now(),
		},
		expectedNodes: map[string]time.Duration{
			"default": 30 * time.Second, // Default expected interval
		},
		expectedMetrics: map[string]time.Duration{
			"queue_depth":      15 * time.Second,
			"memory_usage":     30 * time.Second,
			"cpu_usage":        30 * time.Second,
			"connection_count": 60 * time.Second,
			"disk_usage":       300 * time.Second, // 5 minutes
		},
	}
}

// ProcessMetrics processes a batch of metrics and updates quality metrics
func (m *Monitor) ProcessMetrics(metrics []models.Metric) *QualityReport {
	m.metricsMutex.Lock()
	defer m.metricsMutex.Unlock()

	report := &QualityReport{
		Timestamp:        time.Now(),
		ProcessedCount:   len(metrics),
		ValidationErrors: make(map[string][]validator.ValidationResult),
		Warnings:         make([]string, 0),
		Errors:          make([]string, 0),
	}

	for _, metric := range metrics {
		m.processMetric(metric, report)
	}

	// Update completeness and consistency scores
	m.updateQualityScores()
	m.metrics.LastUpdated = time.Now()

	return report
}

// processMetric processes a single metric
func (m *Monitor) processMetric(metric models.Metric, report *QualityReport) {
	m.metrics.TotalMetrics++

	// Validate the metric
	validationResults := m.validator.ValidateMetric(metric)
	
	if len(validationResults) == 0 {
		m.metrics.ValidMetrics++
		report.ValidCount++
	} else {
		m.metrics.InvalidMetrics++
		report.InvalidCount++
		
		// Store validation errors
		key := fmt.Sprintf("%s_%s", metric.NodeID, metric.Name)
		report.ValidationErrors[key] = validationResults
		
		// Update error counts
		for _, result := range validationResults {
			m.metrics.ValidationErrors[result.Message]++
			
			switch result.Severity {
			case validator.SeverityError, validator.SeverityCritical:
				report.Errors = append(report.Errors, result.Message)
			case validator.SeverityWarning:
				report.Warnings = append(report.Warnings, result.Message)
			}
		}
	}

	// Update node-specific metrics
	m.updateNodeMetrics(metric)
	
	// Update metric type metrics
	m.updateMetricTypeMetrics(metric)
}

// updateNodeMetrics updates quality metrics for a specific node
func (m *Monitor) updateNodeMetrics(metric models.Metric) {
	nodeMetrics, exists := m.metrics.NodeMetrics[metric.NodeID]
	if !exists {
		nodeMetrics = &NodeQualityMetrics{
			NodeID:           metric.NodeID,
			ExpectedInterval: m.getExpectedInterval(metric.NodeID),
		}
		m.metrics.NodeMetrics[metric.NodeID] = nodeMetrics
	}

	nodeMetrics.TotalMetrics++
	nodeMetrics.LastMetricTime = metric.Timestamp

	// Check for missed intervals
	if !nodeMetrics.LastMetricTime.IsZero() {
		timeSinceLastMetric := metric.Timestamp.Sub(nodeMetrics.LastMetricTime)
		if timeSinceLastMetric > nodeMetrics.ExpectedInterval*2 {
			nodeMetrics.MissedIntervals++
		}
	}
}

// updateMetricTypeMetrics updates quality metrics for a specific metric type
func (m *Monitor) updateMetricTypeMetrics(metric models.Metric) {
	typeMetrics, exists := m.metrics.MetricTypeMetrics[metric.Name]
	if !exists {
		typeMetrics = &MetricTypeMetrics{
			MetricName: metric.Name,
			MinValue:   metric.Value,
			MaxValue:   metric.Value,
			AvgValue:   metric.Value,
		}
		m.metrics.MetricTypeMetrics[metric.Name] = typeMetrics
	}

	typeMetrics.TotalCount++
	typeMetrics.LastSeen = metric.Timestamp

	// Update min/max values
	if metric.Value < typeMetrics.MinValue {
		typeMetrics.MinValue = metric.Value
	}
	if metric.Value > typeMetrics.MaxValue {
		typeMetrics.MaxValue = metric.Value
	}

	// Update average (simple running average)
	typeMetrics.AvgValue = (typeMetrics.AvgValue*float64(typeMetrics.TotalCount-1) + metric.Value) / float64(typeMetrics.TotalCount)

	// Check if value is out of expected range (simplified)
	if m.isValueOutOfRange(metric.Name, metric.Value) {
		typeMetrics.OutOfRange++
	}
}

// updateQualityScores calculates and updates quality scores
func (m *Monitor) updateQualityScores() {
	// Completeness score (percentage of valid metrics)
	if m.metrics.TotalMetrics > 0 {
		m.metrics.CompletenessScore = float64(m.metrics.ValidMetrics) / float64(m.metrics.TotalMetrics) * 100
	}

	// Consistency score (based on validation errors)
	totalErrors := int64(0)
	for _, count := range m.metrics.ValidationErrors {
		totalErrors += count
	}
	if m.metrics.TotalMetrics > 0 {
		m.metrics.ConsistencyScore = (1.0 - float64(totalErrors)/float64(m.metrics.TotalMetrics)) * 100
	}

	// Timeliness score (based on missed intervals)
	totalMissedIntervals := int64(0)
	totalExpectedIntervals := int64(0)
	for _, nodeMetrics := range m.metrics.NodeMetrics {
		totalMissedIntervals += nodeMetrics.MissedIntervals
		totalExpectedIntervals += nodeMetrics.TotalMetrics
	}
	if totalExpectedIntervals > 0 {
		m.metrics.TimelinessScore = (1.0 - float64(totalMissedIntervals)/float64(totalExpectedIntervals)) * 100
	}
}

// GetQualityMetrics returns the current quality metrics
func (m *Monitor) GetQualityMetrics() *QualityMetrics {
	m.metricsMutex.RLock()
	defer m.metricsMutex.RUnlock()

	// Create a copy to avoid race conditions
	metricsCopy := *m.metrics
	return &metricsCopy
}

// QualityReport represents a data quality report for a batch of metrics
type QualityReport struct {
	Timestamp        time.Time                                        `json:"timestamp"`
	ProcessedCount   int                                              `json:"processed_count"`
	ValidCount       int                                              `json:"valid_count"`
	InvalidCount     int                                              `json:"invalid_count"`
	ValidationErrors map[string][]validator.ValidationResult         `json:"validation_errors"`
	Warnings         []string                                         `json:"warnings"`
	Errors           []string                                         `json:"errors"`
}

// Helper functions

func (m *Monitor) getExpectedInterval(nodeID string) time.Duration {
	if interval, exists := m.expectedNodes[nodeID]; exists {
		return interval
	}
	return m.expectedNodes["default"]
}

func (m *Monitor) isValueOutOfRange(metricName string, value float64) bool {
	switch metricName {
	case "memory_usage", "cpu_usage", "disk_usage":
		return value < 0 || value > 100
	case "queue_depth", "connection_count":
		return value < 0
	default:
		return false
	}
}

// SetExpectedInterval sets the expected reporting interval for a node
func (m *Monitor) SetExpectedInterval(nodeID string, interval time.Duration) {
	m.metricsMutex.Lock()
	defer m.metricsMutex.Unlock()
	m.expectedNodes[nodeID] = interval
}

// SetExpectedMetricInterval sets the expected reporting interval for a metric type
func (m *Monitor) SetExpectedMetricInterval(metricName string, interval time.Duration) {
	m.metricsMutex.Lock()
	defer m.metricsMutex.Unlock()
	m.expectedMetrics[metricName] = interval
}

// Reset resets all quality metrics
func (m *Monitor) Reset() {
	m.metricsMutex.Lock()
	defer m.metricsMutex.Unlock()

	m.metrics = &QualityMetrics{
		ValidationErrors:  make(map[string]int64),
		NodeMetrics:       make(map[string]*NodeQualityMetrics),
		MetricTypeMetrics: make(map[string]*MetricTypeMetrics),
		LastUpdated:       time.Now(),
	}
}