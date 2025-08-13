package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaProducer handles streaming data to Kafka
type KafkaProducer struct {
	writer       *kafka.Writer
	config       KafkaConfig
	isConnected  bool
}

// KafkaConfig holds Kafka producer configuration
type KafkaConfig struct {
	Brokers       []string
	MetricsTopic  string
	LogsTopic     string
	ClientID      string
	BatchSize     int
	BatchTimeout  time.Duration
	RetryAttempts int
}

// StreamMessage represents a message to be streamed
type StreamMessage struct {
	Key       string                 `json:"key"`
	Value     interface{}            `json:"value"`
	Headers   map[string]string      `json:"headers"`
	Timestamp time.Time              `json:"timestamp"`
	Topic     string                 `json:"topic"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// NewKafkaProducer creates a new Kafka producer instance
func NewKafkaProducer(config KafkaConfig) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    config.BatchSize,
		BatchTimeout: config.BatchTimeout,
		RequiredAcks: kafka.RequireOne,
		Async:        false, // Synchronous writes for reliability
	}

	return &KafkaProducer{
		writer: writer,
		config: config,
	}
}

// Connect establishes connection to Kafka brokers
func (kp *KafkaProducer) Connect(ctx context.Context) error {
	// Test connection by creating a test message
	testMsg := kafka.Message{
		Topic: kp.config.MetricsTopic,
		Key:   []byte("test"),
		Value: []byte(`{"test": "connection"}`),
		Time:  time.Now(),
	}

	// Try to write a test message with a timeout
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// We'll use a separate writer for the connection test to avoid affecting the main writer
	testWriter := &kafka.Writer{
		Addr:         kafka.TCP(kp.config.Brokers...),
		RequiredAcks: kafka.RequireOne,
	}
	defer testWriter.Close()

	if err := testWriter.WriteMessages(ctx, testMsg); err != nil {
		return fmt.Errorf("failed to connect to Kafka brokers: %w", err)
	}

	kp.isConnected = true
	log.Printf("Connected to Kafka brokers: %v", kp.config.Brokers)
	return nil
}

// Disconnect closes the connection to Kafka
func (kp *KafkaProducer) Disconnect() error {
	if kp.writer != nil {
		if err := kp.writer.Close(); err != nil {
			return fmt.Errorf("failed to close Kafka writer: %w", err)
		}
	}
	kp.isConnected = false
	log.Println("Disconnected from Kafka")
	return nil
}

// IsConnected returns whether the producer is connected to Kafka
func (kp *KafkaProducer) IsConnected() bool {
	return kp.isConnected
}

// SendMessage sends a single message to Kafka
func (kp *KafkaProducer) SendMessage(ctx context.Context, message StreamMessage) error {
	if !kp.isConnected {
		return fmt.Errorf("not connected to Kafka")
	}

	// Serialize the message value
	valueBytes, err := json.Marshal(message.Value)
	if err != nil {
		return fmt.Errorf("failed to serialize message value: %w", err)
	}

	// Create Kafka message
	kafkaMsg := kafka.Message{
		Topic:     message.Topic,
		Key:       []byte(message.Key),
		Value:     valueBytes,
		Time:      message.Timestamp,
		Headers:   make([]kafka.Header, 0, len(message.Headers)),
	}

	// Add headers
	for key, value := range message.Headers {
		kafkaMsg.Headers = append(kafkaMsg.Headers, kafka.Header{
			Key:   key,
			Value: []byte(value),
		})
	}

	// Add metadata as headers
	for key, value := range message.Metadata {
		if strValue, ok := value.(string); ok {
			kafkaMsg.Headers = append(kafkaMsg.Headers, kafka.Header{
				Key:   "meta_" + key,
				Value: []byte(strValue),
			})
		}
	}

	// Send message with retry logic
	var lastErr error
	for attempt := 0; attempt < kp.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			time.Sleep(backoff)
		}

		if err := kp.writer.WriteMessages(ctx, kafkaMsg); err != nil {
			lastErr = err
			log.Printf("Failed to send message (attempt %d/%d): %v", attempt+1, kp.config.RetryAttempts, err)
			continue
		}

		return nil // Success
	}

	return fmt.Errorf("failed to send message after %d attempts: %w", kp.config.RetryAttempts, lastErr)
}

// SendMessages sends multiple messages to Kafka in a batch
func (kp *KafkaProducer) SendMessages(ctx context.Context, messages []StreamMessage) error {
	if !kp.isConnected {
		return fmt.Errorf("not connected to Kafka")
	}

	if len(messages) == 0 {
		return nil
	}

	// Convert to Kafka messages
	kafkaMessages := make([]kafka.Message, 0, len(messages))
	for _, message := range messages {
		// Serialize the message value
		valueBytes, err := json.Marshal(message.Value)
		if err != nil {
			log.Printf("Failed to serialize message value: %v", err)
			continue
		}

		// Create Kafka message
		kafkaMsg := kafka.Message{
			Topic:     message.Topic,
			Key:       []byte(message.Key),
			Value:     valueBytes,
			Time:      message.Timestamp,
			Headers:   make([]kafka.Header, 0, len(message.Headers)+len(message.Metadata)),
		}

		// Add headers
		for key, value := range message.Headers {
			kafkaMsg.Headers = append(kafkaMsg.Headers, kafka.Header{
				Key:   key,
				Value: []byte(value),
			})
		}

		// Add metadata as headers
		for key, value := range message.Metadata {
			if strValue, ok := value.(string); ok {
				kafkaMsg.Headers = append(kafkaMsg.Headers, kafka.Header{
					Key:   "meta_" + key,
					Value: []byte(strValue),
				})
			}
		}

		kafkaMessages = append(kafkaMessages, kafkaMsg)
	}

	// Send messages with retry logic
	var lastErr error
	for attempt := 0; attempt < kp.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt) * time.Second
			time.Sleep(backoff)
		}

		if err := kp.writer.WriteMessages(ctx, kafkaMessages...); err != nil {
			lastErr = err
			log.Printf("Failed to send batch of %d messages (attempt %d/%d): %v", 
				len(kafkaMessages), attempt+1, kp.config.RetryAttempts, err)
			continue
		}

		log.Printf("Successfully sent batch of %d messages", len(kafkaMessages))
		return nil // Success
	}

	return fmt.Errorf("failed to send batch after %d attempts: %w", kp.config.RetryAttempts, lastErr)
}

// GetStats returns producer statistics
func (kp *KafkaProducer) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["connected"] = kp.isConnected
	stats["brokers"] = kp.config.Brokers
	stats["metrics_topic"] = kp.config.MetricsTopic
	stats["logs_topic"] = kp.config.LogsTopic
	stats["batch_size"] = kp.config.BatchSize
	stats["batch_timeout"] = kp.config.BatchTimeout.String()
	stats["retry_attempts"] = kp.config.RetryAttempts

	// Get writer stats if available
	if kp.writer != nil {
		writerStats := kp.writer.Stats()
		stats["messages_sent"] = writerStats.Messages
		stats["bytes_sent"] = writerStats.Bytes
		stats["errors"] = writerStats.Errors
		stats["write_time"] = writerStats.WriteTime.String()
	}

	return stats
}

// CreateTopics creates the required Kafka topics if they don't exist
func (kp *KafkaProducer) CreateTopics(ctx context.Context) error {
	conn, err := kafka.DialContext(ctx, "tcp", kp.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka for topic creation: %w", err)
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return fmt.Errorf("failed to get Kafka controller: %w", err)
	}

	controllerConn, err := kafka.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", controller.Host, controller.Port))
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka controller: %w", err)
	}
	defer controllerConn.Close()

	topicConfigs := []kafka.TopicConfig{
		{
			Topic:             kp.config.MetricsTopic,
			NumPartitions:     3,
			ReplicationFactor: 1,
			ConfigEntries: []kafka.ConfigEntry{
				{ConfigName: "retention.ms", ConfigValue: "604800000"}, // 7 days
				{ConfigName: "compression.type", ConfigValue: "snappy"},
			},
		},
		{
			Topic:             kp.config.LogsTopic,
			NumPartitions:     3,
			ReplicationFactor: 1,
			ConfigEntries: []kafka.ConfigEntry{
				{ConfigName: "retention.ms", ConfigValue: "259200000"}, // 3 days
				{ConfigName: "compression.type", ConfigValue: "snappy"},
			},
		},
	}

	if err := controllerConn.CreateTopics(topicConfigs...); err != nil {
		// Ignore error if topics already exist
		if kafkaErr, ok := err.(kafka.Error); ok && kafkaErr.Code == kafka.TopicAlreadyExists {
			log.Printf("Topics already exist: %v", []string{kp.config.MetricsTopic, kp.config.LogsTopic})
			return nil
		}
		return fmt.Errorf("failed to create topics: %w", err)
	}

	log.Printf("Created Kafka topics: %v", []string{kp.config.MetricsTopic, kp.config.LogsTopic})
	return nil
}

// HealthCheck performs a health check on the Kafka connection
func (kp *KafkaProducer) HealthCheck(ctx context.Context) error {
	if !kp.isConnected {
		return fmt.Errorf("not connected to Kafka")
	}

	// Try to get metadata from Kafka
	conn, err := kafka.DialContext(ctx, "tcp", kp.config.Brokers[0])
	if err != nil {
		return fmt.Errorf("failed to connect to Kafka for health check: %w", err)
	}
	defer conn.Close()

	// Set a short timeout for the health check
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err = conn.ReadPartitions(kp.config.MetricsTopic)
	if err != nil {
		return fmt.Errorf("failed to read topic partitions: %w", err)
	}

	return nil
}