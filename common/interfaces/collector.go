package interfaces

import (
	"context"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// MetricsCollector defines the interface for collecting metrics from RabbitMQ
type MetricsCollector interface {
	// StartCollection begins the metrics collection process
	StartCollection(ctx context.Context) error
	
	// StopCollection stops the metrics collection process
	StopCollection() error
	
	// GetMetrics retrieves collected metrics for a given time range
	GetMetrics(nodeID string, startTime, endTime int64) ([]models.Metric, error)
	
	// GetHealth returns the health status of the collector
	GetHealth() (bool, error)
}

// LogCollector defines the interface for collecting logs from RabbitMQ
type LogCollector interface {
	// StartCollection begins the log collection process
	StartCollection(ctx context.Context) error
	
	// StopCollection stops the log collection process
	StopCollection() error
	
	// GetLogs retrieves collected logs for a given time range
	GetLogs(nodeID string, startTime, endTime int64) ([]string, error)
	
	// GetHealth returns the health status of the collector
	GetHealth() (bool, error)
}