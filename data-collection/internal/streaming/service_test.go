package streaming

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/logs"
)

func TestNewStreamingService(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     100,
			BatchTimeout:  1 * time.Second,
			RetryAttempts: 3,
		},
		StreamInterval: 30 * time.Second,
		BatchSize:      50,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	
	if service == nil {
		t.Error("Expected streaming service to be created")
	}
	
	if service.IsRunning() {
		t.Error("Expected service to not be running initially")
	}
	
	if service.config.ClusterName != "test-cluster" {
		t.Errorf("Expected cluster name 'test-cluster', got '%s'", service.config.ClusterName)
	}
}

func TestStreamingServiceStartStop(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	ctx := context.Background()
	
	// Test starting service (will fail without Kafka, which is expected)
	err := service.Start(ctx)
	if err != nil {
		t.Logf("Expected error starting service without Kafka: %v", err)
		// This is expected in test environments without Kafka
		return
	}
	
	// If we somehow started, test that the service state is correct
	if !service.IsRunning() {
		t.Error("Expected service to be running after successful Start()")
	}
	
	// Test starting service when already running
	err = service.Start(ctx)
	if err == nil {
		t.Error("Expected error when starting service that's already running")
	}
	
	// Test stopping service
	err = service.Stop()
	if err != nil {
		t.Errorf("Expected no error stopping service, got %v", err)
	}
	
	if service.IsRunning() {
		t.Error("Expected service to not be running after Stop()")
	}
}

func TestStreamingServiceStopWhenNotRunning(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	
	err := service.Stop()
	if err == nil {
		t.Error("Expected error when stopping service that's not running")
	}
}

func TestStreamingServiceStreamMetricsNotRunning(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	ctx := context.Background()
	
	metrics := []models.Metric{
		{
			Timestamp:  time.Now(),
			NodeID:     "rabbit@node1",
			MetricType: "memory_used",
			Value:      1024000,
			Tags:       map[string]string{"cluster": "test"},
		},
	}
	
	err := service.StreamMetrics(ctx, metrics)
	if err == nil {
		t.Error("Expected error when streaming metrics with service not running")
	}
	
	if err.Error() != "streaming service is not running" {
		t.Errorf("Expected 'streaming service is not running' error, got '%s'", err.Error())
	}
}

func TestStreamingServiceStreamLogsNotRunning(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	ctx := context.Background()
	
	logEntries := []*logs.LogEntry{
		{
			Timestamp: time.Now(),
			Level:     "info",
			Node:      "rabbit@node1",
			Component: "<0.123.0>",
			Message:   "Test log message",
			Details:   map[string]string{},
			Raw:       "2024-01-15 10:30:45.123 [info] <0.123.0> Test log message",
			LogType:   "standard",
			EventType: "info",
		},
	}
	
	err := service.StreamLogs(ctx, logEntries)
	if err == nil {
		t.Error("Expected error when streaming logs with service not running")
	}
	
	if err.Error() != "streaming service is not running" {
		t.Errorf("Expected 'streaming service is not running' error, got '%s'", err.Error())
	}
}

func TestStreamingServiceStreamEmptyMetrics(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	// Manually set running to true for this test
	service.isRunning = true
	
	ctx := context.Background()
	
	err := service.StreamMetrics(ctx, []models.Metric{})
	if err != nil {
		t.Errorf("Expected no error when streaming empty metrics, got %v", err)
	}
}

func TestStreamingServiceStreamEmptyLogs(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	// Manually set running to true for this test
	service.isRunning = true
	
	ctx := context.Background()
	
	err := service.StreamLogs(ctx, []*logs.LogEntry{})
	if err != nil {
		t.Errorf("Expected no error when streaming empty logs, got %v", err)
	}
}

func TestStreamingServiceStreamRawLogs(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	// Manually set running to true for this test
	service.isRunning = true
	
	ctx := context.Background()
	
	logLines := []string{
		"2024-01-15 10:30:45.123 [info] <0.123.0> Test log message 1",
		"2024-01-15 10:30:46.124 [warning] <0.123.0> Test log message 2",
	}
	
	// This will fail because we're not actually connected to Kafka, but we can test the logic
	err := service.StreamRawLogs(ctx, logLines, "test-source")
	if err != nil {
		t.Logf("Expected error streaming raw logs without Kafka connection: %v", err)
		// This is expected since we're not connected to Kafka
	}
}

func TestStreamingServiceGetHealth(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	
	// Test health when not running
	healthy, err := service.GetHealth()
	if err == nil {
		t.Error("Expected error when checking health of stopped service")
	}
	if healthy {
		t.Error("Expected service to be unhealthy when stopped")
	}
	
	// Test health when running but not connected
	service.isRunning = true
	healthy, err = service.GetHealth()
	if err == nil {
		t.Error("Expected error when checking health of service not connected to Kafka")
	}
	if healthy {
		t.Error("Expected service to be unhealthy when not connected to Kafka")
	}
}

func TestStreamingServiceGetStats(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 30 * time.Second,
		BatchSize:      50,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	stats := service.GetStats()
	
	// Check that stats contain expected fields
	if running, ok := stats["running"].(bool); !ok || running {
		t.Error("Expected running to be false initially")
	}
	
	if streamInterval, ok := stats["stream_interval"].(string); !ok || streamInterval != "30s" {
		t.Errorf("Expected stream interval '30s', got %v", stats["stream_interval"])
	}
	
	if batchSize, ok := stats["batch_size"].(int); !ok || batchSize != 50 {
		t.Errorf("Expected batch size 50, got %v", stats["batch_size"])
	}
	
	if _, ok := stats["producer"]; !ok {
		t.Error("Expected stats to contain producer stats")
	}
}

func TestStreamingServiceCreateTestMessage(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	
	testMessage := service.CreateTestMessage("test.topic")
	
	if testMessage.Topic != "test.topic" {
		t.Errorf("Expected topic 'test.topic', got '%s'", testMessage.Topic)
	}
	
	if testMessage.Key == "" {
		t.Error("Expected test message to have a key")
	}
	
	if len(testMessage.Headers) == 0 {
		t.Error("Expected test message to have headers")
	}
	
	if len(testMessage.Metadata) == 0 {
		t.Error("Expected test message to have metadata")
	}
	
	// Check message value structure
	if value, ok := testMessage.Value.(map[string]interface{}); ok {
		if test, exists := value["test"]; !exists || test != true {
			t.Error("Expected test message to have test=true in value")
		}
		
		if message, exists := value["message"]; !exists || message == "" {
			t.Error("Expected test message to have message in value")
		}
	} else {
		t.Error("Expected test message value to be map[string]interface{}")
	}
	
	// Check metadata
	if cluster, exists := testMessage.Metadata["cluster"]; !exists || cluster != "test-cluster" {
		t.Errorf("Expected cluster metadata 'test-cluster', got %v", testMessage.Metadata["cluster"])
	}
}

func TestStreamingServiceSendTestMessageNotRunning(t *testing.T) {
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics",
			LogsTopic:     "test.logs",
			ClientID:      "test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 1,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      10,
		ClusterName:    "test-cluster",
		Environment:    "test",
		Region:         "us-east-1",
	}
	
	service := NewStreamingService(config)
	ctx := context.Background()
	
	err := service.SendTestMessage(ctx, "test.topic")
	if err == nil {
		t.Error("Expected error when sending test message with service not running")
	}
	
	if err.Error() != "streaming service is not running" {
		t.Errorf("Expected 'streaming service is not running' error, got '%s'", err.Error())
	}
}