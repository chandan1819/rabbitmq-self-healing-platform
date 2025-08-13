// +build integration

package streaming

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/logs"
)

// TestStreamingServiceIntegration tests the streaming service with a real Kafka instance
// This test requires a running Kafka instance
func TestStreamingServiceIntegration(t *testing.T) {
	// Skip if not running integration tests
	if testing.Short() {
		t.Skip("Skipping integration test")
	}
	
	config := StreamingConfig{
		KafkaConfig: KafkaConfig{
			Brokers:       []string{"localhost:9092"},
			MetricsTopic:  "test.metrics.integration",
			LogsTopic:     "test.logs.integration",
			ClientID:      "integration-test-client",
			BatchSize:     10,
			BatchTimeout:  100 * time.Millisecond,
			RetryAttempts: 3,
		},
		StreamInterval: 1 * time.Second,
		BatchSize:      5,
		ClusterName:    "integration-test-cluster",
		Environment:    "integration-test",
		Region:         "local",
	}
	
	service := NewStreamingService(config)
	ctx := context.Background()
	
	// Start the service
	err := service.Start(ctx)
	if err != nil {
		t.Skipf("Kafka not available for integration test: %v", err)
	}
	defer service.Stop()
	
	// Test streaming metrics
	metrics := []models.Metric{
		{
			Timestamp:  time.Now(),
			NodeID:     "rabbit@integration-node1",
			MetricType: "memory_used",
			Value:      1024000,
			Tags: map[string]string{
				"cluster":     "integration-test",
				"environment": "test",
			},
		},
		{
			Timestamp:  time.Now(),
			NodeID:     "rabbit@integration-node1",
			MetricType: "queue_messages",
			QueueName:  "integration.test.queue",
			Value:      100,
			Tags: map[string]string{
				"cluster":     "integration-test",
				"environment": "test",
			},
		},
	}
	
	err = service.StreamMetrics(ctx, metrics)
	if err != nil {
		t.Fatalf("Failed to stream metrics: %v", err)
	}
	
	t.Logf("Successfully streamed %d metrics", len(metrics))
	
	// Test streaming logs
	logEntries := []*logs.LogEntry{
		{
			Timestamp: time.Now(),
			Level:     "info",
			Node:      "rabbit@integration-node1",
			Component: "<0.123.0>",
			Message:   "Integration test log message",
			Details:   map[string]string{"test": "integration"},
			Raw:       "2024-01-15 10:30:45.123 [info] <0.123.0> Integration test log message",
			LogType:   "standard",
			EventType: "info",
		},
		{
			Timestamp: time.Now(),
			Level:     "warning",
			Node:      "rabbit@integration-node1",
			Component: "<0.124.0>",
			Message:   "Integration test warning message",
			Details:   map[string]string{"alarm_type": "memory"},
			Raw:       "2024-01-15 10:30:46.124 [warning] <0.124.0> Integration test warning message",
			LogType:   "memory_alarm",
			EventType: "memory_alarm_set",
		},
	}
	
	err = service.StreamLogs(ctx, logEntries)
	if err != nil {
		t.Fatalf("Failed to stream logs: %v", err)
	}
	
	t.Logf("Successfully streamed %d log entries", len(logEntries))
	
	// Test streaming raw logs
	rawLogs := []string{
		"2024-01-15 10:30:47.125 [info] <0.125.0> Raw log message 1",
		"2024-01-15 10:30:48.126 [error] <0.126.0> Raw log message 2",
	}
	
	err = service.StreamRawLogs(ctx, rawLogs, "integration-test-source")
	if err != nil {
		t.Fatalf("Failed to stream raw logs: %v", err)
	}
	
	t.Logf("Successfully streamed %d raw log lines", len(rawLogs))
	
	// Test sending test message
	err = service.SendTestMessage(ctx, config.KafkaConfig.MetricsTopic)
	if err != nil {
		t.Fatalf("Failed to send test message: %v", err)
	}
	
	t.Log("Successfully sent test message")
	
	// Test health check
	healthy, err := service.GetHealth()
	if err != nil {
		t.Fatalf("Health check failed: %v", err)
	}
	
	if !healthy {
		t.Error("Expected service to be healthy")
	}
	
	t.Log("Service health check passed")
	
	// Get and verify stats
	stats := service.GetStats()
	if !stats["running"].(bool) {
		t.Error("Expected service to be running in stats")
	}
	
	t.Logf("Service stats: %+v", stats)
}

// TestKafkaProducerIntegration tests the Kafka producer with a real Kafka instance
func TestKafkaProducerIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}
	
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.producer.metrics",
		LogsTopic:     "test.producer.logs",
		ClientID:      "producer-integration-test",
		BatchSize:     5,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 3,
	}
	
	producer := NewKafkaProducer(config)
	ctx := context.Background()
	
	// Test connection
	err := producer.Connect(ctx)
	if err != nil {
		t.Skipf("Kafka not available for integration test: %v", err)
	}
	defer producer.Disconnect()
	
	// Test topic creation
	err = producer.CreateTopics(ctx)
	if err != nil {
		t.Fatalf("Failed to create topics: %v", err)
	}
	
	t.Log("Successfully created topics")
	
	// Test sending single message
	message := StreamMessage{
		Key:       "integration-test-key",
		Value:     map[string]interface{}{"test": "integration", "timestamp": time.Now()},
		Timestamp: time.Now(),
		Topic:     config.MetricsTopic,
		Headers:   map[string]string{"content-type": "application/json"},
		Metadata:  map[string]interface{}{"source": "integration-test"},
	}
	
	err = producer.SendMessage(ctx, message)
	if err != nil {
		t.Fatalf("Failed to send single message: %v", err)
	}
	
	t.Log("Successfully sent single message")
	
	// Test sending batch of messages
	messages := make([]StreamMessage, 3)
	for i := 0; i < 3; i++ {
		messages[i] = StreamMessage{
			Key:       fmt.Sprintf("batch-test-key-%d", i),
			Value:     map[string]interface{}{"batch_index": i, "timestamp": time.Now()},
			Timestamp: time.Now(),
			Topic:     config.LogsTopic,
			Headers:   map[string]string{"content-type": "application/json", "batch": "true"},
			Metadata:  map[string]interface{}{"source": "integration-test", "batch_size": 3},
		}
	}
	
	err = producer.SendMessages(ctx, messages)
	if err != nil {
		t.Fatalf("Failed to send batch messages: %v", err)
	}
	
	t.Logf("Successfully sent batch of %d messages", len(messages))
	
	// Test health check
	err = producer.HealthCheck(ctx)
	if err != nil {
		t.Fatalf("Producer health check failed: %v", err)
	}
	
	t.Log("Producer health check passed")
	
	// Get and verify stats
	stats := producer.GetStats()
	if !stats["connected"].(bool) {
		t.Error("Expected producer to be connected in stats")
	}
	
	t.Logf("Producer stats: %+v", stats)
}