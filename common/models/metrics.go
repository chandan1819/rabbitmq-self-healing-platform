package models

import "time"

// Metric represents a single metric data point from RabbitMQ
type Metric struct {
	Timestamp  time.Time         `json:"timestamp"`
	NodeID     string            `json:"node_id"`
	MetricType string            `json:"metric_type"`
	QueueName  string            `json:"queue_name,omitempty"`
	Value      float64           `json:"value"`
	Tags       map[string]string `json:"tags"`
}

// MetricBatch represents a collection of metrics for batch processing
type MetricBatch struct {
	Metrics   []Metric  `json:"metrics"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}