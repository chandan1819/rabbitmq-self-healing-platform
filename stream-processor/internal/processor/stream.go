package processor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// Config holds configuration for the stream processor
type Config struct {
	KafkaConfig    kafka.ConfigMap
	InputTopic     string
	OutputTopic    string
	ConsumerGroup  string
	WindowSize     time.Duration
	ProcessingMode string // "realtime" or "batch"
}

// StreamProcessor handles real-time data processing and feature engineering
type StreamProcessor struct {
	config     Config
	consumer   *kafka.Consumer
	producer   *kafka.Producer
	windows    map[string]*TimeWindow
	windowsMux sync.RWMutex
	stopCh     chan struct{}
	wg         sync.WaitGroup
}

// TimeWindow represents a sliding time window for aggregations
type TimeWindow struct {
	NodeID    string
	StartTime time.Time
	EndTime   time.Time
	Metrics   []models.Metric
	Features  map[string]float64
	mutex     sync.RWMutex
}

// ProcessedData represents the output of stream processing
type ProcessedData struct {
	NodeID     string                 `json:"node_id"`
	Timestamp  time.Time              `json:"timestamp"`
	Features   map[string]float64     `json:"features"`
	Metrics    []models.Metric        `json:"metrics"`
	WindowSize time.Duration          `json:"window_size"`
	Metadata   map[string]interface{} `json:"metadata"`
}

// NewStreamProcessor creates a new stream processor instance
func NewStreamProcessor(config Config) (*StreamProcessor, error) {
	if config.WindowSize <= 0 {
		config.WindowSize = 5 * time.Minute
	}
	if config.ProcessingMode == "" {
		config.ProcessingMode = "realtime"
	}

	// Create Kafka consumer
	consumer, err := kafka.NewConsumer(&config.KafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
	}

	// Create Kafka producer
	producer, err := kafka.NewProducer(&config.KafkaConfig)
	if err != nil {
		consumer.Close()
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	return &StreamProcessor{
		config:   config,
		consumer: consumer,
		producer: producer,
		windows:  make(map[string]*TimeWindow),
		stopCh:   make(chan struct{}),
	}, nil
}

// Start begins the stream processing
func (sp *StreamProcessor) Start(ctx context.Context) error {
	// Subscribe to input topic
	if err := sp.consumer.SubscribeTopics([]string{sp.config.InputTopic}, nil); err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", sp.config.InputTopic, err)
	}

	sp.wg.Add(2)
	go sp.processMessages(ctx)
	go sp.windowCleaner(ctx)

	log.Printf("Stream processor started, consuming from topic: %s", sp.config.InputTopic)
	return nil
}

// Stop gracefully stops the stream processor
func (sp *StreamProcessor) Stop() error {
	close(sp.stopCh)
	sp.wg.Wait()

	if sp.consumer != nil {
		sp.consumer.Close()
	}
	if sp.producer != nil {
		sp.producer.Close()
	}

	log.Println("Stream processor stopped")
	return nil
}

// processMessages handles incoming messages from Kafka
func (sp *StreamProcessor) processMessages(ctx context.Context) {
	defer sp.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-sp.stopCh:
			return
		default:
			msg, err := sp.consumer.ReadMessage(100 * time.Millisecond)
			if err != nil {
				if err.(kafka.Error).Code() == kafka.ErrTimedOut {
					continue
				}
				log.Printf("Error reading message: %v", err)
				continue
			}

			if err := sp.processMessage(msg); err != nil {
				log.Printf("Error processing message: %v", err)
			}
		}
	}
}

// processMessage processes a single Kafka message
func (sp *StreamProcessor) processMessage(msg *kafka.Message) error {
	var metric models.Metric
	if err := json.Unmarshal(msg.Value, &metric); err != nil {
		return fmt.Errorf("failed to unmarshal metric: %w", err)
	}

	// Validate metric
	if err := sp.validateMetric(metric); err != nil {
		return fmt.Errorf("invalid metric: %w", err)
	}

	// Add metric to appropriate time window
	windowKey := sp.getWindowKey(metric.NodeID, metric.Timestamp)
	sp.addMetricToWindow(windowKey, metric)

	// Check if window is ready for processing
	if sp.isWindowReady(windowKey) {
		return sp.processWindow(windowKey)
	}

	return nil
}

// addMetricToWindow adds a metric to the appropriate time window
func (sp *StreamProcessor) addMetricToWindow(windowKey string, metric models.Metric) {
	sp.windowsMux.Lock()
	defer sp.windowsMux.Unlock()

	window, exists := sp.windows[windowKey]
	if !exists {
		window = &TimeWindow{
			NodeID:    metric.NodeID,
			StartTime: sp.getWindowStart(metric.Timestamp),
			EndTime:   sp.getWindowStart(metric.Timestamp).Add(sp.config.WindowSize),
			Metrics:   make([]models.Metric, 0),
			Features:  make(map[string]float64),
		}
		sp.windows[windowKey] = window
	}

	window.mutex.Lock()
	window.Metrics = append(window.Metrics, metric)
	window.mutex.Unlock()
}

// processWindow processes a complete time window and generates features
func (sp *StreamProcessor) processWindow(windowKey string) error {
	sp.windowsMux.RLock()
	window, exists := sp.windows[windowKey]
	sp.windowsMux.RUnlock()

	if !exists {
		return fmt.Errorf("window %s not found", windowKey)
	}

	window.mutex.Lock()
	defer window.mutex.Unlock()

	// Generate features from metrics in the window
	features := sp.generateFeatures(window.Metrics)
	window.Features = features

	// Create processed data
	processedData := ProcessedData{
		NodeID:     window.NodeID,
		Timestamp:  window.EndTime,
		Features:   features,
		Metrics:    window.Metrics,
		WindowSize: sp.config.WindowSize,
		Metadata: map[string]interface{}{
			"window_start": window.StartTime,
			"window_end":   window.EndTime,
			"metric_count": len(window.Metrics),
		},
	}

	// Send processed data to output topic
	return sp.sendProcessedData(processedData)
}

// generateFeatures creates feature vectors from metrics
func (sp *StreamProcessor) generateFeatures(metrics []models.Metric) map[string]float64 {
	features := make(map[string]float64)
	
	if len(metrics) == 0 {
		return features
	}

	// Group metrics by name for aggregation
	metricGroups := make(map[string][]float64)
	for _, metric := range metrics {
		metricGroups[metric.Name] = append(metricGroups[metric.Name], metric.Value)
	}

	// Generate statistical features for each metric type
	for metricName, values := range metricGroups {
		prefix := fmt.Sprintf("%s_", metricName)
		
		// Basic statistics
		features[prefix+"count"] = float64(len(values))
		features[prefix+"sum"] = sum(values)
		features[prefix+"mean"] = mean(values)
		features[prefix+"min"] = min(values)
		features[prefix+"max"] = max(values)
		features[prefix+"std"] = standardDeviation(values)
		
		// Percentiles
		features[prefix+"p50"] = percentile(values, 0.5)
		features[prefix+"p95"] = percentile(values, 0.95)
		features[prefix+"p99"] = percentile(values, 0.99)
		
		// Rate of change (if we have multiple values)
		if len(values) > 1 {
			features[prefix+"rate_of_change"] = (values[len(values)-1] - values[0]) / float64(len(values)-1)
		}
	}

	// Cross-metric features
	if queueDepth, exists := metricGroups["queue_depth"]; exists {
		if memoryUsage, exists := metricGroups["memory_usage"]; exists {
			features["queue_memory_ratio"] = mean(queueDepth) / mean(memoryUsage)
		}
	}

	return features
}

// sendProcessedData sends processed data to the output topic
func (sp *StreamProcessor) sendProcessedData(data ProcessedData) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal processed data: %w", err)
	}

	message := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &sp.config.OutputTopic,
			Partition: kafka.PartitionAny,
		},
		Key:   []byte(data.NodeID),
		Value: jsonData,
	}

	return sp.producer.Produce(message, nil)
}

// windowCleaner removes old windows periodically
func (sp *StreamProcessor) windowCleaner(ctx context.Context) {
	defer sp.wg.Done()
	
	ticker := time.NewTicker(sp.config.WindowSize)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-sp.stopCh:
			return
		case <-ticker.C:
			sp.cleanOldWindows()
		}
	}
}

// cleanOldWindows removes windows that are older than the retention period
func (sp *StreamProcessor) cleanOldWindows() {
	sp.windowsMux.Lock()
	defer sp.windowsMux.Unlock()

	cutoff := time.Now().Add(-2 * sp.config.WindowSize)
	
	for key, window := range sp.windows {
		if window.EndTime.Before(cutoff) {
			delete(sp.windows, key)
		}
	}
}

// Helper functions

func (sp *StreamProcessor) getWindowKey(nodeID string, timestamp time.Time) string {
	windowStart := sp.getWindowStart(timestamp)
	return fmt.Sprintf("%s_%d", nodeID, windowStart.Unix())
}

func (sp *StreamProcessor) getWindowStart(timestamp time.Time) time.Time {
	windowSizeSeconds := int64(sp.config.WindowSize.Seconds())
	windowStart := timestamp.Unix() / windowSizeSeconds * windowSizeSeconds
	return time.Unix(windowStart, 0)
}

func (sp *StreamProcessor) isWindowReady(windowKey string) bool {
	sp.windowsMux.RLock()
	window, exists := sp.windows[windowKey]
	sp.windowsMux.RUnlock()

	if !exists {
		return false
	}

	return time.Now().After(window.EndTime)
}

func (sp *StreamProcessor) validateMetric(metric models.Metric) error {
	if metric.Name == "" {
		return fmt.Errorf("metric name is required")
	}
	if metric.NodeID == "" {
		return fmt.Errorf("node ID is required")
	}
	if metric.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	return nil
}

// Statistical helper functions

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return sum(values) / float64(len(values))
}

func min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	minVal := values[0]
	for _, v := range values[1:] {
		if v < minVal {
			minVal = v
		}
	}
	return minVal
}

func max(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	maxVal := values[0]
	for _, v := range values[1:] {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

func standardDeviation(values []float64) float64 {
	if len(values) <= 1 {
		return 0
	}
	
	meanVal := mean(values)
	sumSquaredDiffs := 0.0
	
	for _, v := range values {
		diff := v - meanVal
		sumSquaredDiffs += diff * diff
	}
	
	variance := sumSquaredDiffs / float64(len(values)-1)
	return math.Sqrt(variance)
}

func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	
	// Simple percentile calculation (in production, use a proper sorting algorithm)
	sorted := make([]float64, len(values))
	copy(sorted, values)
	
	// Basic bubble sort for simplicity
	for i := 0; i < len(sorted); i++ {
		for j := 0; j < len(sorted)-1-i; j++ {
			if sorted[j] > sorted[j+1] {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}
	
	index := int(float64(len(sorted)-1) * p)
	return sorted[index]
}