package collector

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/interfaces"
	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/rabbitmq"
)

// MetricsCollectorImpl implements the MetricsCollector interface
type MetricsCollectorImpl struct {
	client           *rabbitmq.ManagementClient
	collectionTicker *time.Ticker
	stopChan         chan struct{}
	metricsBuffer    []models.Metric
	bufferMutex      sync.RWMutex
	isRunning        bool
	runningMutex     sync.RWMutex
	config           CollectorConfig
}

// CollectorConfig holds configuration for the metrics collector
type CollectorConfig struct {
	CollectionInterval time.Duration
	BufferSize         int
	ClusterName        string
	Environment        string
	Region             string
}

// NewMetricsCollector creates a new metrics collector instance
func NewMetricsCollector(client *rabbitmq.ManagementClient, config CollectorConfig) interfaces.MetricsCollector {
	return &MetricsCollectorImpl{
		client:        client,
		stopChan:      make(chan struct{}),
		metricsBuffer: make([]models.Metric, 0, config.BufferSize),
		config:        config,
	}
}

// StartCollection begins the metrics collection process
func (mc *MetricsCollectorImpl) StartCollection(ctx context.Context) error {
	mc.runningMutex.Lock()
	defer mc.runningMutex.Unlock()

	if mc.isRunning {
		return fmt.Errorf("metrics collection is already running")
	}

	// Perform initial health check
	if err := mc.client.HealthCheck(); err != nil {
		return fmt.Errorf("RabbitMQ Management API health check failed: %w", err)
	}

	mc.collectionTicker = time.NewTicker(mc.config.CollectionInterval)
	mc.isRunning = true

	go mc.collectionLoop(ctx)

	log.Println("Metrics collection started")
	return nil
}

// StopCollection stops the metrics collection process
func (mc *MetricsCollectorImpl) StopCollection() error {
	mc.runningMutex.Lock()
	defer mc.runningMutex.Unlock()

	if !mc.isRunning {
		return fmt.Errorf("metrics collection is not running")
	}

	close(mc.stopChan)
	mc.collectionTicker.Stop()
	mc.isRunning = false

	log.Println("Metrics collection stopped")
	return nil
}

// GetMetrics retrieves collected metrics for a given time range
func (mc *MetricsCollectorImpl) GetMetrics(nodeID string, startTime, endTime int64) ([]models.Metric, error) {
	mc.bufferMutex.RLock()
	defer mc.bufferMutex.RUnlock()

	var filteredMetrics []models.Metric
	start := time.Unix(startTime, 0)
	end := time.Unix(endTime, 0)

	for _, metric := range mc.metricsBuffer {
		if (nodeID == "" || metric.NodeID == nodeID) &&
			metric.Timestamp.After(start) &&
			metric.Timestamp.Before(end) {
			filteredMetrics = append(filteredMetrics, metric)
		}
	}

	return filteredMetrics, nil
}

// GetHealth returns the health status of the collector
func (mc *MetricsCollectorImpl) GetHealth() (bool, error) {
	mc.runningMutex.RLock()
	isRunning := mc.isRunning
	mc.runningMutex.RUnlock()

	if !isRunning {
		return false, fmt.Errorf("metrics collector is not running")
	}

	// Check RabbitMQ Management API health
	if err := mc.client.HealthCheck(); err != nil {
		return false, fmt.Errorf("RabbitMQ Management API health check failed: %w", err)
	}

	return true, nil
}

// collectionLoop runs the main collection loop
func (mc *MetricsCollectorImpl) collectionLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			log.Println("Collection loop stopped due to context cancellation")
			return
		case <-mc.stopChan:
			log.Println("Collection loop stopped")
			return
		case <-mc.collectionTicker.C:
			if err := mc.collectMetrics(); err != nil {
				log.Printf("Error collecting metrics: %v", err)
			}
		}
	}
}

// collectMetrics collects metrics from RabbitMQ Management API
func (mc *MetricsCollectorImpl) collectMetrics() error {
	timestamp := time.Now()
	var newMetrics []models.Metric

	// Collect node metrics
	nodeMetrics, err := mc.collectNodeMetrics(timestamp)
	if err != nil {
		log.Printf("Error collecting node metrics: %v", err)
	} else {
		newMetrics = append(newMetrics, nodeMetrics...)
	}

	// Collect queue metrics
	queueMetrics, err := mc.collectQueueMetrics(timestamp)
	if err != nil {
		log.Printf("Error collecting queue metrics: %v", err)
	} else {
		newMetrics = append(newMetrics, queueMetrics...)
	}

	// Collect overview metrics
	overviewMetrics, err := mc.collectOverviewMetrics(timestamp)
	if err != nil {
		log.Printf("Error collecting overview metrics: %v", err)
	} else {
		newMetrics = append(newMetrics, overviewMetrics...)
	}

	// Add metrics to buffer
	mc.bufferMutex.Lock()
	mc.metricsBuffer = append(mc.metricsBuffer, newMetrics...)
	
	// Trim buffer if it exceeds the configured size
	if len(mc.metricsBuffer) > mc.config.BufferSize {
		excess := len(mc.metricsBuffer) - mc.config.BufferSize
		mc.metricsBuffer = mc.metricsBuffer[excess:]
	}
	mc.bufferMutex.Unlock()

	log.Printf("Collected %d metrics at %s", len(newMetrics), timestamp.Format(time.RFC3339))
	return nil
}

// collectNodeMetrics collects node-level metrics
func (mc *MetricsCollectorImpl) collectNodeMetrics(timestamp time.Time) ([]models.Metric, error) {
	nodes, err := mc.client.GetNodes()
	if err != nil {
		return nil, fmt.Errorf("failed to get node stats: %w", err)
	}

	var metrics []models.Metric
	tags := mc.getBaseTags()

	for _, node := range nodes {
		nodeMetrics := []models.Metric{
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "memory_used",
				Value:      float64(node.MemUsed),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "memory_limit",
				Value:      float64(node.MemLimit),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "memory_alarm",
				Value:      boolToFloat(node.MemAlarm),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "disk_free",
				Value:      float64(node.DiskFree),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "disk_free_limit",
				Value:      float64(node.DiskFreeLimit),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "disk_free_alarm",
				Value:      boolToFloat(node.DiskFreeAlarm),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "fd_used",
				Value:      float64(node.FdUsed),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "fd_total",
				Value:      float64(node.FdTotal),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "sockets_used",
				Value:      float64(node.SocketsUsed),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "sockets_total",
				Value:      float64(node.SocketsTotal),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "run_queue",
				Value:      float64(node.RunQueue),
				Tags:       tags,
			},
			{
				Timestamp:  timestamp,
				NodeID:     node.Name,
				MetricType: "uptime",
				Value:      float64(node.Uptime),
				Tags:       tags,
			},
		}
		metrics = append(metrics, nodeMetrics...)
	}

	return metrics, nil
}

// collectQueueMetrics collects queue-level metrics
func (mc *MetricsCollectorImpl) collectQueueMetrics(timestamp time.Time) ([]models.Metric, error) {
	queues, err := mc.client.GetQueues()
	if err != nil {
		return nil, fmt.Errorf("failed to get queue stats: %w", err)
	}

	var metrics []models.Metric
	tags := mc.getBaseTags()

	for _, queue := range queues {
		queueMetrics := []models.Metric{
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_messages",
				QueueName:  queue.Name,
				Value:      float64(queue.Messages),
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_messages_ready",
				QueueName:  queue.Name,
				Value:      float64(queue.MessagesReady),
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_messages_unacked",
				QueueName:  queue.Name,
				Value:      float64(queue.MessagesUnacked),
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_consumers",
				QueueName:  queue.Name,
				Value:      float64(queue.Consumers),
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_consumer_utilisation",
				QueueName:  queue.Name,
				Value:      queue.ConsumerUtilisation,
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_memory",
				QueueName:  queue.Name,
				Value:      float64(queue.Memory),
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_publish_rate",
				QueueName:  queue.Name,
				Value:      queue.MessageStats.PublishDetails.Rate,
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
			{
				Timestamp:  timestamp,
				NodeID:     queue.Node,
				MetricType: "queue_deliver_rate",
				QueueName:  queue.Name,
				Value:      queue.MessageStats.DeliverDetails.Rate,
				Tags:       mergeTags(tags, map[string]string{"vhost": queue.Vhost}),
			},
		}
		metrics = append(metrics, queueMetrics...)
	}

	return metrics, nil
}

// collectOverviewMetrics collects cluster-level overview metrics
func (mc *MetricsCollectorImpl) collectOverviewMetrics(timestamp time.Time) ([]models.Metric, error) {
	overview, err := mc.client.GetOverview()
	if err != nil {
		return nil, fmt.Errorf("failed to get overview stats: %w", err)
	}

	tags := mc.getBaseTags()
	metrics := []models.Metric{
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_messages",
			Value:      float64(overview.QueueTotals.Messages),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_messages_ready",
			Value:      float64(overview.QueueTotals.MessagesReady),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_messages_unacked",
			Value:      float64(overview.QueueTotals.MessagesUnacked),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_consumers",
			Value:      float64(overview.ObjectTotals.Consumers),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_queues",
			Value:      float64(overview.ObjectTotals.Queues),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_exchanges",
			Value:      float64(overview.ObjectTotals.Exchanges),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_connections",
			Value:      float64(overview.ObjectTotals.Connections),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_total_channels",
			Value:      float64(overview.ObjectTotals.Channels),
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_publish_rate",
			Value:      overview.MessageStats.PublishDetails.Rate,
			Tags:       tags,
		},
		{
			Timestamp:  timestamp,
			NodeID:     overview.Node,
			MetricType: "cluster_deliver_rate",
			Value:      overview.MessageStats.DeliverDetails.Rate,
			Tags:       tags,
		},
	}

	return metrics, nil
}

// getBaseTags returns the base tags for all metrics
func (mc *MetricsCollectorImpl) getBaseTags() map[string]string {
	return map[string]string{
		"cluster":     mc.config.ClusterName,
		"environment": mc.config.Environment,
		"region":      mc.config.Region,
	}
}

// boolToFloat converts a boolean to float64 (1.0 for true, 0.0 for false)
func boolToFloat(b bool) float64 {
	if b {
		return 1.0
	}
	return 0.0
}

// mergeTags merges two tag maps
func mergeTags(base, additional map[string]string) map[string]string {
	result := make(map[string]string)
	for k, v := range base {
		result[k] = v
	}
	for k, v := range additional {
		result[k] = v
	}
	return result
}