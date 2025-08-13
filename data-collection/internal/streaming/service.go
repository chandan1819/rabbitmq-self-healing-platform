package streaming

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/logs"
)

// StreamingService manages data streaming to Kafka
type StreamingService struct {
	producer     *KafkaProducer
	config       StreamingConfig
	isRunning    bool
	runningMutex sync.RWMutex
	stopChan     chan struct{}
}

// StreamingConfig holds configuration for the streaming service
type StreamingConfig struct {
	KafkaConfig     KafkaConfig
	StreamInterval  time.Duration
	BatchSize       int
	ClusterName     string
	Environment     string
	Region          string
}

// MetricsStreamer defines interface for streaming metrics
type MetricsStreamer interface {
	StreamMetrics(ctx context.Context, metrics []models.Metric) error
}

// LogsStreamer defines interface for streaming logs
type LogsStreamer interface {
	StreamLogs(ctx context.Context, logEntries []*logs.LogEntry) error
}

// NewStreamingService creates a new streaming service instance
func NewStreamingService(config StreamingConfig) *StreamingService {
	producer := NewKafkaProducer(config.KafkaConfig)
	
	return &StreamingService{
		producer: producer,
		config:   config,
		stopChan: make(chan struct{}),
	}
}

// Start begins the streaming service
func (ss *StreamingService) Start(ctx context.Context) error {
	ss.runningMutex.Lock()
	defer ss.runningMutex.Unlock()

	if ss.isRunning {
		return fmt.Errorf("streaming service is already running")
	}

	// Connect to Kafka
	if err := ss.producer.Connect(ctx); err != nil {
		return fmt.Errorf("failed to connect to Kafka: %w", err)
	}

	// Create topics if they don't exist
	if err := ss.producer.CreateTopics(ctx); err != nil {
		log.Printf("Warning: failed to create topics: %v", err)
	}

	ss.isRunning = true
	log.Println("Streaming service started")
	return nil
}

// Stop stops the streaming service
func (ss *StreamingService) Stop() error {
	ss.runningMutex.Lock()
	defer ss.runningMutex.Unlock()

	if !ss.isRunning {
		return fmt.Errorf("streaming service is not running")
	}

	close(ss.stopChan)
	
	// Disconnect from Kafka
	if err := ss.producer.Disconnect(); err != nil {
		log.Printf("Error disconnecting from Kafka: %v", err)
	}

	ss.isRunning = false
	log.Println("Streaming service stopped")
	return nil
}

// IsRunning returns whether the streaming service is running
func (ss *StreamingService) IsRunning() bool {
	ss.runningMutex.RLock()
	defer ss.runningMutex.RUnlock()
	return ss.isRunning
}

// StreamMetrics streams metrics to Kafka
func (ss *StreamingService) StreamMetrics(ctx context.Context, metrics []models.Metric) error {
	if !ss.isRunning {
		return fmt.Errorf("streaming service is not running")
	}

	if len(metrics) == 0 {
		return nil
	}

	// Convert metrics to stream messages
	messages := make([]StreamMessage, 0, len(metrics))
	for _, metric := range metrics {
		message := StreamMessage{
			Key:       fmt.Sprintf("%s_%s_%s", metric.NodeID, metric.MetricType, metric.QueueName),
			Value:     metric,
			Timestamp: metric.Timestamp,
			Topic:     ss.config.KafkaConfig.MetricsTopic,
			Headers: map[string]string{
				"content-type": "application/json",
				"source":       "rabbitmq-data-collection",
				"node_id":      metric.NodeID,
				"metric_type":  metric.MetricType,
			},
			Metadata: map[string]interface{}{
				"cluster":     ss.config.ClusterName,
				"environment": ss.config.Environment,
				"region":      ss.config.Region,
				"queue_name":  metric.QueueName,
			},
		}
		messages = append(messages, message)
	}

	// Send messages in batches
	return ss.sendMessagesBatch(ctx, messages)
}

// StreamLogs streams log entries to Kafka
func (ss *StreamingService) StreamLogs(ctx context.Context, logEntries []*logs.LogEntry) error {
	if !ss.isRunning {
		return fmt.Errorf("streaming service is not running")
	}

	if len(logEntries) == 0 {
		return nil
	}

	// Convert log entries to stream messages
	messages := make([]StreamMessage, 0, len(logEntries))
	for _, entry := range logEntries {
		message := StreamMessage{
			Key:       fmt.Sprintf("%s_%s_%d", entry.Node, entry.EventType, entry.Timestamp.Unix()),
			Value:     entry,
			Timestamp: entry.Timestamp,
			Topic:     ss.config.KafkaConfig.LogsTopic,
			Headers: map[string]string{
				"content-type": "application/json",
				"source":       "rabbitmq-data-collection",
				"log_level":    entry.Level,
				"event_type":   entry.EventType,
				"log_type":     entry.LogType,
			},
			Metadata: map[string]interface{}{
				"cluster":     ss.config.ClusterName,
				"environment": ss.config.Environment,
				"region":      ss.config.Region,
				"node":        entry.Node,
				"component":   entry.Component,
			},
		}
		messages = append(messages, message)
	}

	// Send messages in batches
	return ss.sendMessagesBatch(ctx, messages)
}

// StreamRawLogs streams raw log lines to Kafka (for backward compatibility)
func (ss *StreamingService) StreamRawLogs(ctx context.Context, logLines []string, source string) error {
	if !ss.isRunning {
		return fmt.Errorf("streaming service is not running")
	}

	if len(logLines) == 0 {
		return nil
	}

	// Convert raw log lines to stream messages
	messages := make([]StreamMessage, 0, len(logLines))
	timestamp := time.Now()
	
	for i, line := range logLines {
		message := StreamMessage{
			Key:       fmt.Sprintf("%s_%d_%d", source, timestamp.Unix(), i),
			Value:     map[string]interface{}{
				"raw_log":   line,
				"source":    source,
				"timestamp": timestamp,
			},
			Timestamp: timestamp,
			Topic:     ss.config.KafkaConfig.LogsTopic,
			Headers: map[string]string{
				"content-type": "application/json",
				"source":       "rabbitmq-data-collection",
				"log_format":   "raw",
			},
			Metadata: map[string]interface{}{
				"cluster":     ss.config.ClusterName,
				"environment": ss.config.Environment,
				"region":      ss.config.Region,
				"log_source":  source,
			},
		}
		messages = append(messages, message)
	}

	// Send messages in batches
	return ss.sendMessagesBatch(ctx, messages)
}

// sendMessagesBatch sends messages in batches to avoid overwhelming Kafka
func (ss *StreamingService) sendMessagesBatch(ctx context.Context, messages []StreamMessage) error {
	batchSize := ss.config.BatchSize
	if batchSize <= 0 {
		batchSize = 100 // Default batch size
	}

	for i := 0; i < len(messages); i += batchSize {
		end := i + batchSize
		if end > len(messages) {
			end = len(messages)
		}

		batch := messages[i:end]
		if err := ss.producer.SendMessages(ctx, batch); err != nil {
			return fmt.Errorf("failed to send batch %d-%d: %w", i, end-1, err)
		}
	}

	return nil
}

// GetHealth returns the health status of the streaming service
func (ss *StreamingService) GetHealth() (bool, error) {
	ss.runningMutex.RLock()
	isRunning := ss.isRunning
	ss.runningMutex.RUnlock()

	if !isRunning {
		return false, fmt.Errorf("streaming service is not running")
	}

	if !ss.producer.IsConnected() {
		return false, fmt.Errorf("Kafka producer is not connected")
	}

	// Perform Kafka health check
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := ss.producer.HealthCheck(ctx); err != nil {
		return false, fmt.Errorf("Kafka health check failed: %w", err)
	}

	return true, nil
}

// GetStats returns streaming service statistics
func (ss *StreamingService) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["running"] = ss.isRunning
	stats["stream_interval"] = ss.config.StreamInterval.String()
	stats["batch_size"] = ss.config.BatchSize
	
	// Add producer stats
	producerStats := ss.producer.GetStats()
	stats["producer"] = producerStats
	
	return stats
}

// CreateTestMessage creates a test message for validation
func (ss *StreamingService) CreateTestMessage(topic string) StreamMessage {
	return StreamMessage{
		Key:       "test_" + time.Now().Format("20060102_150405"),
		Value: map[string]interface{}{
			"test":      true,
			"timestamp": time.Now(),
			"message":   "Test message from streaming service",
		},
		Timestamp: time.Now(),
		Topic:     topic,
		Headers: map[string]string{
			"content-type": "application/json",
			"source":       "rabbitmq-data-collection",
			"message_type": "test",
		},
		Metadata: map[string]interface{}{
			"cluster":     ss.config.ClusterName,
			"environment": ss.config.Environment,
			"region":      ss.config.Region,
		},
	}
}

// SendTestMessage sends a test message to validate the streaming pipeline
func (ss *StreamingService) SendTestMessage(ctx context.Context, topic string) error {
	if !ss.isRunning {
		return fmt.Errorf("streaming service is not running")
	}

	testMessage := ss.createTestMessage(topic)
	return ss.producer.SendMessage(ctx, testMessage)
}

// createTestMessage creates a test message (internal helper)
func (ss *StreamingService) createTestMessage(topic string) StreamMessage {
	return StreamMessage{
		Key:       "test_" + time.Now().Format("20060102_150405"),
		Value: map[string]interface{}{
			"test":      true,
			"timestamp": time.Now(),
			"message":   "Test message from streaming service",
		},
		Timestamp: time.Now(),
		Topic:     topic,
		Headers: map[string]string{
			"content-type": "application/json",
			"source":       "rabbitmq-data-collection",
			"message_type": "test",
		},
		Metadata: map[string]interface{}{
			"cluster":     ss.config.ClusterName,
			"environment": ss.config.Environment,
			"region":      ss.config.Region,
		},
	}
}