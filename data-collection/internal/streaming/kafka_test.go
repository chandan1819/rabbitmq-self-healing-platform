package streaming

import (
	"context"
	"testing"
	"time"
)

func TestNewKafkaProducer(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "rabbitmq.metrics",
		LogsTopic:     "rabbitmq.logs",
		ClientID:      "test-client",
		BatchSize:     100,
		BatchTimeout:  1 * time.Second,
		RetryAttempts: 3,
	}
	
	producer := NewKafkaProducer(config)
	
	if producer == nil {
		t.Error("Expected producer to be created")
	}
	
	if producer.config.MetricsTopic != "rabbitmq.metrics" {
		t.Errorf("Expected metrics topic 'rabbitmq.metrics', got '%s'", producer.config.MetricsTopic)
	}
	
	if producer.config.LogsTopic != "rabbitmq.logs" {
		t.Errorf("Expected logs topic 'rabbitmq.logs', got '%s'", producer.config.LogsTopic)
	}
	
	if producer.IsConnected() {
		t.Error("Expected producer to not be connected initially")
	}
}

func TestKafkaProducerConnect(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     10,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 1,
	}
	
	producer := NewKafkaProducer(config)
	ctx := context.Background()
	
	// This test will fail if Kafka is not running, which is expected in most test environments
	err := producer.Connect(ctx)
	if err != nil {
		t.Logf("Expected error connecting to Kafka (Kafka not running): %v", err)
		// This is expected in test environments without Kafka
		return
	}
	
	// If we somehow connected, test that the connection state is correct
	if !producer.IsConnected() {
		t.Error("Expected producer to be connected after successful Connect()")
	}
	
	// Test disconnect
	err = producer.Disconnect()
	if err != nil {
		t.Errorf("Expected no error disconnecting, got %v", err)
	}
	
	if producer.IsConnected() {
		t.Error("Expected producer to not be connected after Disconnect()")
	}
}

func TestKafkaProducerSendMessageNotConnected(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     10,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 1,
	}
	
	producer := NewKafkaProducer(config)
	ctx := context.Background()
	
	message := StreamMessage{
		Key:       "test-key",
		Value:     map[string]string{"test": "value"},
		Timestamp: time.Now(),
		Topic:     "test.topic",
		Headers:   map[string]string{"header": "value"},
		Metadata:  map[string]interface{}{"meta": "data"},
	}
	
	err := producer.SendMessage(ctx, message)
	if err == nil {
		t.Error("Expected error when sending message without connection")
	}
	
	if err.Error() != "not connected to Kafka" {
		t.Errorf("Expected 'not connected to Kafka' error, got '%s'", err.Error())
	}
}

func TestKafkaProducerSendMessagesNotConnected(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     10,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 1,
	}
	
	producer := NewKafkaProducer(config)
	ctx := context.Background()
	
	messages := []StreamMessage{
		{
			Key:       "test-key-1",
			Value:     map[string]string{"test": "value1"},
			Timestamp: time.Now(),
			Topic:     "test.topic",
		},
		{
			Key:       "test-key-2",
			Value:     map[string]string{"test": "value2"},
			Timestamp: time.Now(),
			Topic:     "test.topic",
		},
	}
	
	err := producer.SendMessages(ctx, messages)
	if err == nil {
		t.Error("Expected error when sending messages without connection")
	}
	
	if err.Error() != "not connected to Kafka" {
		t.Errorf("Expected 'not connected to Kafka' error, got '%s'", err.Error())
	}
}

func TestKafkaProducerSendEmptyMessages(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     10,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 1,
	}
	
	producer := NewKafkaProducer(config)
	// Manually set connected to true for this test
	producer.isConnected = true
	
	ctx := context.Background()
	
	err := producer.SendMessages(ctx, []StreamMessage{})
	if err != nil {
		t.Errorf("Expected no error when sending empty message slice, got %v", err)
	}
}

func TestKafkaProducerGetStats(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092", "localhost:9093"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     50,
		BatchTimeout:  500 * time.Millisecond,
		RetryAttempts: 5,
	}
	
	producer := NewKafkaProducer(config)
	stats := producer.GetStats()
	
	// Check that stats contain expected fields
	if connected, ok := stats["connected"].(bool); !ok || connected {
		t.Error("Expected connected to be false initially")
	}
	
	if brokers, ok := stats["brokers"].([]string); !ok || len(brokers) != 2 {
		t.Errorf("Expected 2 brokers, got %v", stats["brokers"])
	}
	
	if metricsTopic, ok := stats["metrics_topic"].(string); !ok || metricsTopic != "test.metrics" {
		t.Errorf("Expected metrics topic 'test.metrics', got %v", stats["metrics_topic"])
	}
	
	if logsTopic, ok := stats["logs_topic"].(string); !ok || logsTopic != "test.logs" {
		t.Errorf("Expected logs topic 'test.logs', got %v", stats["logs_topic"])
	}
	
	if batchSize, ok := stats["batch_size"].(int); !ok || batchSize != 50 {
		t.Errorf("Expected batch size 50, got %v", stats["batch_size"])
	}
	
	if retryAttempts, ok := stats["retry_attempts"].(int); !ok || retryAttempts != 5 {
		t.Errorf("Expected retry attempts 5, got %v", stats["retry_attempts"])
	}
}

func TestKafkaProducerHealthCheckNotConnected(t *testing.T) {
	config := KafkaConfig{
		Brokers:       []string{"localhost:9092"},
		MetricsTopic:  "test.metrics",
		LogsTopic:     "test.logs",
		ClientID:      "test-client",
		BatchSize:     10,
		BatchTimeout:  100 * time.Millisecond,
		RetryAttempts: 1,
	}
	
	producer := NewKafkaProducer(config)
	ctx := context.Background()
	
	err := producer.HealthCheck(ctx)
	if err == nil {
		t.Error("Expected error when performing health check without connection")
	}
	
	if err.Error() != "not connected to Kafka" {
		t.Errorf("Expected 'not connected to Kafka' error, got '%s'", err.Error())
	}
}

func TestStreamMessage(t *testing.T) {
	message := StreamMessage{
		Key:       "test-key",
		Value:     map[string]interface{}{"field": "value", "number": 42},
		Headers:   map[string]string{"content-type": "application/json"},
		Timestamp: time.Now(),
		Topic:     "test.topic",
		Metadata:  map[string]interface{}{"source": "test", "version": "1.0"},
	}
	
	if message.Key != "test-key" {
		t.Errorf("Expected key 'test-key', got '%s'", message.Key)
	}
	
	if message.Topic != "test.topic" {
		t.Errorf("Expected topic 'test.topic', got '%s'", message.Topic)
	}
	
	if len(message.Headers) != 1 {
		t.Errorf("Expected 1 header, got %d", len(message.Headers))
	}
	
	if len(message.Metadata) != 2 {
		t.Errorf("Expected 2 metadata entries, got %d", len(message.Metadata))
	}
	
	// Test value structure
	if value, ok := message.Value.(map[string]interface{}); ok {
		if field, exists := value["field"]; !exists || field != "value" {
			t.Errorf("Expected field 'value', got %v", field)
		}
		
		if number, exists := value["number"]; !exists || number != 42 {
			t.Errorf("Expected number 42, got %v", number)
		}
	} else {
		t.Error("Expected value to be map[string]interface{}")
	}
}