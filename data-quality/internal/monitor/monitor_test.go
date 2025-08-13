package monitor

import (
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/stretchr/testify/assert"
)

func TestNewMonitor(t *testing.T) {
	monitor := NewMonitor()
	
	assert.NotNil(t, monitor)
	assert.NotNil(t, monitor.validator)
	assert.NotNil(t, monitor.metrics)
	assert.NotEmpty(t, monitor.expectedNodes)
	assert.NotEmpty(t, monitor.expectedMetrics)
}

func TestMonitor_ProcessMetrics(t *testing.T) {
	monitor := NewMonitor()
	
	metrics := []models.Metric{
		{
			Name:      "queue_depth",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     100,
		},
		{
			Name:      "memory_usage",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     75.5,
		},
		{
			// Invalid metric - missing name
			NodeID:    "rabbit@node2",
			Timestamp: time.Now(),
			Value:     200,
		},
	}
	
	report := monitor.ProcessMetrics(metrics)
	
	assert.NotNil(t, report)
	assert.Equal(t, 3, report.ProcessedCount)
	assert.Equal(t, 2, report.ValidCount)
	assert.Equal(t, 1, report.InvalidCount)
	assert.NotEmpty(t, report.ValidationErrors)
	
	// Check that metrics were updated
	qualityMetrics := monitor.GetQualityMetrics()
	assert.Equal(t, int64(3), qualityMetrics.TotalMetrics)
	assert.Equal(t, int64(2), qualityMetrics.ValidMetrics)
	assert.Equal(t, int64(1), qualityMetrics.InvalidMetrics)
}

func TestMonitor_UpdateNodeMetrics(t *testing.T) {
	monitor := NewMonitor()
	
	metric := models.Metric{
		Name:      "queue_depth",
		NodeID:    "rabbit@node1",
		Timestamp: time.Now(),
		Value:     100,
	}
	
	monitor.updateNodeMetrics(metric)
	
	qualityMetrics := monitor.GetQualityMetrics()
	nodeMetrics, exists := qualityMetrics.NodeMetrics["rabbit@node1"]
	
	assert.True(t, exists)
	assert.Equal(t, "rabbit@node1", nodeMetrics.NodeID)
	assert.Equal(t, int64(1), nodeMetrics.TotalMetrics)
	assert.Equal(t, metric.Timestamp, nodeMetrics.LastMetricTime)
}

func TestMonitor_UpdateMetricTypeMetrics(t *testing.T) {
	monitor := NewMonitor()
	
	metrics := []models.Metric{
		{Name: "queue_depth", Value: 100, Timestamp: time.Now()},
		{Name: "queue_depth", Value: 150, Timestamp: time.Now()},
		{Name: "queue_depth", Value: 75, Timestamp: time.Now()},
	}
	
	for _, metric := range metrics {
		monitor.updateMetricTypeMetrics(metric)
	}
	
	qualityMetrics := monitor.GetQualityMetrics()
	typeMetrics, exists := qualityMetrics.MetricTypeMetrics["queue_depth"]
	
	assert.True(t, exists)
	assert.Equal(t, "queue_depth", typeMetrics.MetricName)
	assert.Equal(t, int64(3), typeMetrics.TotalCount)
	assert.Equal(t, 75.0, typeMetrics.MinValue)
	assert.Equal(t, 150.0, typeMetrics.MaxValue)
	assert.InDelta(t, 108.33, typeMetrics.AvgValue, 0.01)
}

func TestMonitor_UpdateQualityScores(t *testing.T) {
	monitor := NewMonitor()
	
	// Set up some test data
	monitor.metrics.TotalMetrics = 100
	monitor.metrics.ValidMetrics = 95
	monitor.metrics.InvalidMetrics = 5
	monitor.metrics.ValidationErrors = map[string]int64{
		"error1": 3,
		"error2": 2,
	}
	
	// Add node metrics with missed intervals
	monitor.metrics.NodeMetrics["node1"] = &NodeQualityMetrics{
		TotalMetrics:    50,
		MissedIntervals: 2,
	}
	monitor.metrics.NodeMetrics["node2"] = &NodeQualityMetrics{
		TotalMetrics:    50,
		MissedIntervals: 1,
	}
	
	monitor.updateQualityScores()
	
	// Check completeness score (95/100 = 95%)
	assert.Equal(t, 95.0, monitor.metrics.CompletenessScore)
	
	// Check consistency score (1 - 5/100 = 95%)
	assert.Equal(t, 95.0, monitor.metrics.ConsistencyScore)
	
	// Check timeliness score (1 - 3/100 = 97%)
	assert.Equal(t, 97.0, monitor.metrics.TimelinessScore)
}

func TestMonitor_SetExpectedInterval(t *testing.T) {
	monitor := NewMonitor()
	
	interval := 45 * time.Second
	monitor.SetExpectedInterval("rabbit@node1", interval)
	
	assert.Equal(t, interval, monitor.expectedNodes["rabbit@node1"])
}

func TestMonitor_SetExpectedMetricInterval(t *testing.T) {
	monitor := NewMonitor()
	
	interval := 20 * time.Second
	monitor.SetExpectedMetricInterval("custom_metric", interval)
	
	assert.Equal(t, interval, monitor.expectedMetrics["custom_metric"])
}

func TestMonitor_GetExpectedInterval(t *testing.T) {
	monitor := NewMonitor()
	
	// Test default interval
	defaultInterval := monitor.getExpectedInterval("unknown_node")
	assert.Equal(t, 30*time.Second, defaultInterval)
	
	// Test custom interval
	customInterval := 60 * time.Second
	monitor.SetExpectedInterval("custom_node", customInterval)
	retrievedInterval := monitor.getExpectedInterval("custom_node")
	assert.Equal(t, customInterval, retrievedInterval)
}

func TestMonitor_IsValueOutOfRange(t *testing.T) {
	monitor := NewMonitor()
	
	tests := []struct {
		metricName string
		value      float64
		expected   bool
	}{
		{"memory_usage", 50.0, false},
		{"memory_usage", -10.0, true},
		{"memory_usage", 150.0, true},
		{"queue_depth", 1000.0, false},
		{"queue_depth", -5.0, true},
		{"connection_count", 100.0, false},
		{"connection_count", -1.0, true},
		{"unknown_metric", 999.0, false},
	}
	
	for _, tt := range tests {
		t.Run(tt.metricName, func(t *testing.T) {
			result := monitor.isValueOutOfRange(tt.metricName, tt.value)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMonitor_Reset(t *testing.T) {
	monitor := NewMonitor()
	
	// Add some data
	monitor.metrics.TotalMetrics = 100
	monitor.metrics.ValidMetrics = 95
	monitor.metrics.ValidationErrors["error1"] = 5
	
	// Reset
	monitor.Reset()
	
	// Check that data was reset
	assert.Equal(t, int64(0), monitor.metrics.TotalMetrics)
	assert.Equal(t, int64(0), monitor.metrics.ValidMetrics)
	assert.Empty(t, monitor.metrics.ValidationErrors)
	assert.Empty(t, monitor.metrics.NodeMetrics)
	assert.Empty(t, monitor.metrics.MetricTypeMetrics)
}

func TestQualityReport(t *testing.T) {
	report := &QualityReport{
		Timestamp:        time.Now(),
		ProcessedCount:   10,
		ValidCount:       8,
		InvalidCount:     2,
		ValidationErrors: make(map[string][]ValidationResult),
		Warnings:         []string{"warning1"},
		Errors:          []string{"error1"},
	}
	
	assert.Equal(t, 10, report.ProcessedCount)
	assert.Equal(t, 8, report.ValidCount)
	assert.Equal(t, 2, report.InvalidCount)
	assert.Len(t, report.Warnings, 1)
	assert.Len(t, report.Errors, 1)
}

func TestNodeQualityMetrics(t *testing.T) {
	nodeMetrics := &NodeQualityMetrics{
		NodeID:           "rabbit@node1",
		TotalMetrics:     100,
		ValidMetrics:     95,
		LastMetricTime:   time.Now(),
		ExpectedInterval: 30 * time.Second,
		MissedIntervals:  2,
	}
	
	assert.Equal(t, "rabbit@node1", nodeMetrics.NodeID)
	assert.Equal(t, int64(100), nodeMetrics.TotalMetrics)
	assert.Equal(t, int64(95), nodeMetrics.ValidMetrics)
	assert.Equal(t, int64(2), nodeMetrics.MissedIntervals)
}

func TestMetricTypeMetrics(t *testing.T) {
	typeMetrics := &MetricTypeMetrics{
		MetricName:  "queue_depth",
		TotalCount:  100,
		ValidCount:  98,
		MinValue:    0.0,
		MaxValue:    1000.0,
		AvgValue:    250.5,
		LastSeen:    time.Now(),
		OutOfRange:  2,
	}
	
	assert.Equal(t, "queue_depth", typeMetrics.MetricName)
	assert.Equal(t, int64(100), typeMetrics.TotalCount)
	assert.Equal(t, int64(98), typeMetrics.ValidCount)
	assert.Equal(t, 0.0, typeMetrics.MinValue)
	assert.Equal(t, 1000.0, typeMetrics.MaxValue)
	assert.Equal(t, 250.5, typeMetrics.AvgValue)
	assert.Equal(t, int64(2), typeMetrics.OutOfRange)
}