// +build integration

package collector

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/data-collection/internal/rabbitmq"
)

// TestMetricsCollectorIntegration tests the metrics collector with a real RabbitMQ instance
// This test requires a running RabbitMQ instance with management plugin enabled
func TestMetricsCollectorIntegration(t *testing.T) {
	// Skip if not running integration tests
	if testing.Short() {
		t.Skip("Skipping integration test")
	}
	
	// Create RabbitMQ client (assumes RabbitMQ is running on localhost:15672)
	client := rabbitmq.NewManagementClient("http://localhost:15672", "guest", "guest")
	
	// Test health check first
	if err := client.HealthCheck(); err != nil {
		t.Skipf("RabbitMQ not available for integration test: %v", err)
	}
	
	config := CollectorConfig{
		CollectionInterval: 1 * time.Second,
		BufferSize:         100,
		ClusterName:        "test-cluster",
		Environment:        "integration-test",
		Region:             "local",
	}
	
	collector := NewMetricsCollector(client, config)
	ctx := context.Background()
	
	// Start collection
	err := collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Failed to start collection: %v", err)
	}
	defer collector.StopCollection()
	
	// Wait for some metrics to be collected
	time.Sleep(3 * time.Second)
	
	// Get metrics
	now := time.Now()
	startTime := now.Add(-5 * time.Minute).Unix()
	endTime := now.Unix()
	
	metrics, err := collector.GetMetrics("", startTime, endTime)
	if err != nil {
		t.Fatalf("Failed to get metrics: %v", err)
	}
	
	if len(metrics) == 0 {
		t.Error("Expected some metrics to be collected")
	}
	
	// Verify metric structure
	for _, metric := range metrics {
		if metric.Timestamp.IsZero() {
			t.Error("Expected metric to have timestamp")
		}
		if metric.NodeID == "" {
			t.Error("Expected metric to have node ID")
		}
		if metric.MetricType == "" {
			t.Error("Expected metric to have type")
		}
		if metric.Tags == nil {
			t.Error("Expected metric to have tags")
		}
		
		// Check for expected tags
		if metric.Tags["cluster"] != "test-cluster" {
			t.Errorf("Expected cluster tag 'test-cluster', got '%s'", metric.Tags["cluster"])
		}
		if metric.Tags["environment"] != "integration-test" {
			t.Errorf("Expected environment tag 'integration-test', got '%s'", metric.Tags["environment"])
		}
	}
	
	t.Logf("Successfully collected %d metrics", len(metrics))
}

// TestRabbitMQClientIntegration tests the RabbitMQ client with a real instance
func TestRabbitMQClientIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}
	
	client := rabbitmq.NewManagementClient("http://localhost:15672", "guest", "guest")
	
	// Test health check
	if err := client.HealthCheck(); err != nil {
		t.Skipf("RabbitMQ not available for integration test: %v", err)
	}
	
	// Test getting nodes
	nodes, err := client.GetNodes()
	if err != nil {
		t.Fatalf("Failed to get nodes: %v", err)
	}
	
	if len(nodes) == 0 {
		t.Error("Expected at least one node")
	}
	
	for _, node := range nodes {
		if node.Name == "" {
			t.Error("Expected node to have name")
		}
		t.Logf("Found node: %s (running: %v)", node.Name, node.Running)
	}
	
	// Test getting queues
	queues, err := client.GetQueues()
	if err != nil {
		t.Fatalf("Failed to get queues: %v", err)
	}
	
	t.Logf("Found %d queues", len(queues))
	
	// Test getting overview
	overview, err := client.GetOverview()
	if err != nil {
		t.Fatalf("Failed to get overview: %v", err)
	}
	
	if overview.RabbitmqVersion == "" {
		t.Error("Expected overview to have RabbitMQ version")
	}
	
	t.Logf("RabbitMQ version: %s", overview.RabbitmqVersion)
}