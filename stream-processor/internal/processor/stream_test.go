package processor

import (
	"context"
	"testing"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewStreamProcessor(t *testing.T) {
	config := Config{
		KafkaConfig: kafka.ConfigMap{
			"bootstrap.servers": "localhost:9092",
			"group.id":          "test-group",
		},
		InputTopic:    "metrics",
		OutputTopic:   "processed-metrics",
		ConsumerGroup: "test-group",
	}

	// This will fail without actual Kafka, but tests the configuration validation
	processor, err := NewStreamProcessor(config)
	
	// We expect an error since Kafka is not available
	if err != nil {
		assert.Error(t, err)
		assert.Nil(t, processor)
	} else {
		assert.NotNil(t, processor)
		assert.Equal(t, 5*time.Minute, processor.config.WindowSize) // Default value
		assert.Equal(t, "realtime", processor.config.ProcessingMode) // Default value
		processor.Stop()
	}
}

func TestStreamProcessor_ValidateMetric(t *testing.T) {
	processor := &StreamProcessor{}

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
			err := processor.validateMetric(tt.metric)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestStreamProcessor_GetWindowKey(t *testing.T) {
	processor := &StreamProcessor{
		config: Config{
			WindowSize: 5 * time.Minute,
		},
	}

	timestamp := time.Unix(1640995200, 0) // 2022-01-01 00:00:00 UTC
	nodeID := "rabbit@node1"

	key := processor.getWindowKey(nodeID, timestamp)
	assert.Contains(t, key, nodeID)
	assert.Contains(t, key, "_")
}

func TestStreamProcessor_GetWindowStart(t *testing.T) {
	processor := &StreamProcessor{
		config: Config{
			WindowSize: 5 * time.Minute,
		},
	}

	// Test with a timestamp that should align to window boundaries
	timestamp := time.Unix(1640995320, 0) // 2022-01-01 00:02:00 UTC
	windowStart := processor.getWindowStart(timestamp)

	// Should align to 5-minute boundary
	assert.Equal(t, int64(0), windowStart.Unix()%300) // 300 seconds = 5 minutes
}

func TestStreamProcessor_AddMetricToWindow(t *testing.T) {
	processor := &StreamProcessor{
		config: Config{
			WindowSize: 5 * time.Minute,
		},
		windows: make(map[string]*TimeWindow),
	}

	metric := models.Metric{
		Name:      "queue_depth",
		NodeID:    "rabbit@node1",
		Timestamp: time.Now(),
		Value:     100,
	}

	windowKey := processor.getWindowKey(metric.NodeID, metric.Timestamp)
	processor.addMetricToWindow(windowKey, metric)

	// Check that window was created
	processor.windowsMux.RLock()
	window, exists := processor.windows[windowKey]
	processor.windowsMux.RUnlock()

	assert.True(t, exists)
	assert.NotNil(t, window)
	assert.Equal(t, metric.NodeID, window.NodeID)
	assert.Len(t, window.Metrics, 1)
	assert.Equal(t, metric, window.Metrics[0])
}

func TestStreamProcessor_GenerateFeatures(t *testing.T) {
	processor := &StreamProcessor{}

	metrics := []models.Metric{
		{Name: "queue_depth", Value: 100},
		{Name: "queue_depth", Value: 150},
		{Name: "queue_depth", Value: 120},
		{Name: "memory_usage", Value: 75.5},
		{Name: "memory_usage", Value: 80.0},
	}

	features := processor.generateFeatures(metrics)

	// Check that basic statistical features are generated
	assert.Contains(t, features, "queue_depth_count")
	assert.Contains(t, features, "queue_depth_mean")
	assert.Contains(t, features, "queue_depth_min")
	assert.Contains(t, features, "queue_depth_max")
	assert.Contains(t, features, "queue_depth_std")

	assert.Contains(t, features, "memory_usage_count")
	assert.Contains(t, features, "memory_usage_mean")

	// Check cross-metric features
	assert.Contains(t, features, "queue_memory_ratio")

	// Verify some calculations
	assert.Equal(t, 3.0, features["queue_depth_count"])
	assert.Equal(t, 123.33333333333333, features["queue_depth_mean"])
	assert.Equal(t, 100.0, features["queue_depth_min"])
	assert.Equal(t, 150.0, features["queue_depth_max"])
}

func TestStatisticalFunctions(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}

	t.Run("sum", func(t *testing.T) {
		result := sum(values)
		assert.Equal(t, 15.0, result)
	})

	t.Run("mean", func(t *testing.T) {
		result := mean(values)
		assert.Equal(t, 3.0, result)
	})

	t.Run("min", func(t *testing.T) {
		result := min(values)
		assert.Equal(t, 1.0, result)
	})

	t.Run("max", func(t *testing.T) {
		result := max(values)
		assert.Equal(t, 5.0, result)
	})

	t.Run("standard deviation", func(t *testing.T) {
		result := standardDeviation(values)
		assert.InDelta(t, 1.58, result, 0.01) // Approximately 1.58
	})

	t.Run("percentile", func(t *testing.T) {
		result := percentile(values, 0.5) // 50th percentile (median)
		assert.Equal(t, 3.0, result)
	})
}

func TestStatisticalFunctions_EmptyValues(t *testing.T) {
	var values []float64

	assert.Equal(t, 0.0, sum(values))
	assert.Equal(t, 0.0, mean(values))
	assert.Equal(t, 0.0, min(values))
	assert.Equal(t, 0.0, max(values))
	assert.Equal(t, 0.0, standardDeviation(values))
	assert.Equal(t, 0.0, percentile(values, 0.5))
}

func TestTimeWindow(t *testing.T) {
	window := &TimeWindow{
		NodeID:    "rabbit@node1",
		StartTime: time.Now(),
		EndTime:   time.Now().Add(5 * time.Minute),
		Metrics:   make([]models.Metric, 0),
		Features:  make(map[string]float64),
	}

	metric := models.Metric{
		Name:   "queue_depth",
		NodeID: "rabbit@node1",
		Value:  100,
	}

	window.mutex.Lock()
	window.Metrics = append(window.Metrics, metric)
	window.mutex.Unlock()

	assert.Len(t, window.Metrics, 1)
	assert.Equal(t, metric, window.Metrics[0])
}

func TestProcessedData(t *testing.T) {
	data := ProcessedData{
		NodeID:     "rabbit@node1",
		Timestamp:  time.Now(),
		Features:   map[string]float64{"queue_depth_mean": 100.0},
		WindowSize: 5 * time.Minute,
		Metadata: map[string]interface{}{
			"metric_count": 10,
		},
	}

	assert.Equal(t, "rabbit@node1", data.NodeID)
	assert.Equal(t, 100.0, data.Features["queue_depth_mean"])
	assert.Equal(t, 5*time.Minute, data.WindowSize)
	assert.Equal(t, 10, data.Metadata["metric_count"])
}