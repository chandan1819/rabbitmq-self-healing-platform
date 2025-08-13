package influxdb

import (
	"context"
	"fmt"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// Config holds InfluxDB connection configuration
type Config struct {
	URL    string
	Token  string
	Org    string
	Bucket string
}

// Client wraps InfluxDB client with application-specific methods
type Client struct {
	client   influxdb2.Client
	writeAPI api.WriteAPIBlocking
	queryAPI api.QueryAPI
	config   Config
}

// NewClient creates a new InfluxDB client with the provided configuration
func NewClient(config Config) (*Client, error) {
	if config.URL == "" || config.Token == "" || config.Org == "" || config.Bucket == "" {
		return nil, fmt.Errorf("invalid configuration: all fields are required")
	}

	client := influxdb2.NewClient(config.URL, config.Token)
	
	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	health, err := client.Health(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to InfluxDB: %w", err)
	}
	
	if health.Status != "pass" {
		client.Close()
		return nil, fmt.Errorf("InfluxDB health check failed: %s", health.Status)
	}

	writeAPI := client.WriteAPIBlocking(config.Org, config.Bucket)
	queryAPI := client.QueryAPI(config.Org)

	return &Client{
		client:   client,
		writeAPI: writeAPI,
		queryAPI: queryAPI,
		config:   config,
	}, nil
}

// Close closes the InfluxDB client connection
func (c *Client) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

// WriteMetrics writes a batch of metrics to InfluxDB
func (c *Client) WriteMetrics(ctx context.Context, metrics []models.Metric) error {
	if len(metrics) == 0 {
		return nil
	}

	points := make([]*influxdb2.Point, 0, len(metrics))
	
	for _, metric := range metrics {
		point := influxdb2.NewPoint(
			metric.Name,
			map[string]string{
				"node_id":     metric.NodeID,
				"queue_name":  metric.QueueName,
				"cluster":     metric.Tags["cluster"],
				"environment": metric.Tags["environment"],
			},
			map[string]interface{}{
				"value": metric.Value,
			},
			metric.Timestamp,
		)
		points = append(points, point)
	}

	return c.writeAPI.WritePoint(ctx, points...)
}

// QueryMetrics queries metrics from InfluxDB within a time range
func (c *Client) QueryMetrics(ctx context.Context, query string) ([]models.Metric, error) {
	result, err := c.queryAPI.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer result.Close()

	var metrics []models.Metric
	
	for result.Next() {
		record := result.Record()
		
		metric := models.Metric{
			Name:      record.Measurement(),
			NodeID:    getStringValue(record.ValueByKey("node_id")),
			QueueName: getStringValue(record.ValueByKey("queue_name")),
			Value:     getFloatValue(record.Value()),
			Timestamp: record.Time(),
			Tags: map[string]string{
				"cluster":     getStringValue(record.ValueByKey("cluster")),
				"environment": getStringValue(record.ValueByKey("environment")),
			},
		}
		
		metrics = append(metrics, metric)
	}

	if result.Err() != nil {
		return nil, fmt.Errorf("query result error: %w", result.Err())
	}

	return metrics, nil
}

// CreateRetentionPolicy creates a retention policy for the bucket
func (c *Client) CreateRetentionPolicy(ctx context.Context, name string, duration time.Duration) error {
	// Note: InfluxDB 2.x uses retention policies differently than 1.x
	// This is a placeholder for bucket configuration
	return nil
}

// getStringValue safely extracts string value from interface{}
func getStringValue(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// getFloatValue safely extracts float64 value from interface{}
func getFloatValue(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	default:
		return 0
	}
}