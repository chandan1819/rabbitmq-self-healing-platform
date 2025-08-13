package collector

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/data-collection/internal/rabbitmq"
)

// MockManagementClient implements a mock RabbitMQ Management API client for testing
type MockManagementClient struct {
	shouldFailHealthCheck bool
	shouldFailNodes       bool
	shouldFailQueues      bool
	shouldFailOverview    bool
}

func (m *MockManagementClient) GetNodes() ([]rabbitmq.NodeStats, error) {
	if m.shouldFailNodes {
		return nil, &MockError{message: "failed to get nodes"}
	}
	
	return []rabbitmq.NodeStats{
		{
			Name:          "rabbit@node1",
			Type:          "disc",
			Running:       true,
			MemUsed:       1024000,
			MemLimit:      2048000,
			MemAlarm:      false,
			DiskFree:      5000000,
			DiskFreeLimit: 1000000,
			DiskFreeAlarm: false,
			FdUsed:        100,
			FdTotal:       1024,
			SocketsUsed:   50,
			SocketsTotal:  829,
			RunQueue:      0,
			Processors:    4,
			Uptime:        3600000,
		},
	}, nil
}

func (m *MockManagementClient) GetQueues() ([]rabbitmq.QueueStats, error) {
	if m.shouldFailQueues {
		return nil, &MockError{message: "failed to get queues"}
	}
	
	return []rabbitmq.QueueStats{
		{
			Name:                "test.queue",
			Vhost:               "/",
			Durable:             true,
			AutoDelete:          false,
			Node:                "rabbit@node1",
			Status:              "running",
			Messages:            100,
			MessagesReady:       80,
			MessagesUnacked:     20,
			Consumers:           2,
			ConsumerUtilisation: 0.8,
			Memory:              1024,
			MessageStats: rabbitmq.MessageStats{
				Publish: 1000,
				PublishDetails: rabbitmq.Details{Rate: 10.5},
				Deliver: 900,
				DeliverDetails: rabbitmq.Details{Rate: 9.2},
				Ack:     850,
				AckDetails: rabbitmq.Details{Rate: 8.8},
			},
		},
	}, nil
}

func (m *MockManagementClient) GetOverview() (*rabbitmq.OverviewStats, error) {
	if m.shouldFailOverview {
		return nil, &MockError{message: "failed to get overview"}
	}
	
	return &rabbitmq.OverviewStats{
		ManagementVersion: "3.8.9",
		RabbitmqVersion:   "3.8.9",
		ErlangVersion:     "23.0.3",
		ClusterName:       "rabbit@localhost",
		Node:              "rabbit@node1",
		MessageStats: rabbitmq.MessageStats{
			Publish: 5000,
			PublishDetails: rabbitmq.Details{Rate: 50.0},
			Deliver: 4800,
			DeliverDetails: rabbitmq.Details{Rate: 48.0},
		},
		QueueTotals: rabbitmq.QueueTotals{
			Messages:            500,
			MessagesReady:       400,
			MessagesUnacked:     100,
		},
		ObjectTotals: rabbitmq.ObjectTotals{
			Consumers:   10,
			Queues:      5,
			Exchanges:   7,
			Connections: 3,
			Channels:    8,
		},
	}, nil
}

func (m *MockManagementClient) HealthCheck() error {
	if m.shouldFailHealthCheck {
		return &MockError{message: "health check failed"}
	}
	return nil
}

type MockError struct {
	message string
}

func (e *MockError) Error() string {
	return e.message
}

func TestNewMetricsCollector(t *testing.T) {
	mockClient := &MockManagementClient{}
	config := CollectorConfig{
		CollectionInterval: 15 * time.Second,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	
	if collector == nil {
		t.Error("Expected collector to be created")
	}
	
	// Type assertion to access internal fields for testing
	impl, ok := collector.(*MetricsCollectorImpl)
	if !ok {
		t.Fatal("Expected MetricsCollectorImpl type")
	}
	
	if impl.config.ClusterName != "test-cluster" {
		t.Errorf("Expected cluster name 'test-cluster', got '%s'", impl.config.ClusterName)
	}
}

func TestStartCollection(t *testing.T) {
	mockClient := &MockManagementClient{}
	config := CollectorConfig{
		CollectionInterval: 100 * time.Millisecond, // Short interval for testing
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	ctx := context.Background()
	
	// Test successful start
	err := collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	
	// Test that collection is running
	health, err := collector.GetHealth()
	if err != nil {
		t.Fatalf("Expected no error checking health, got %v", err)
	}
	if !health {
		t.Error("Expected collector to be healthy")
	}
	
	// Test starting collection when already running
	err = collector.StartCollection(ctx)
	if err == nil {
		t.Error("Expected error when starting collection that's already running")
	}
	
	// Stop collection
	err = collector.StopCollection()
	if err != nil {
		t.Fatalf("Expected no error stopping collection, got %v", err)
	}
}

func TestStartCollectionHealthCheckFailure(t *testing.T) {
	mockClient := &MockManagementClient{shouldFailHealthCheck: true}
	config := CollectorConfig{
		CollectionInterval: 15 * time.Second,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	ctx := context.Background()
	
	err := collector.StartCollection(ctx)
	if err == nil {
		t.Error("Expected error when health check fails")
	}
}

func TestStopCollection(t *testing.T) {
	mockClient := &MockManagementClient{}
	config := CollectorConfig{
		CollectionInterval: 15 * time.Second,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	
	// Test stopping collection when not running
	err := collector.StopCollection()
	if err == nil {
		t.Error("Expected error when stopping collection that's not running")
	}
	
	// Start collection
	ctx := context.Background()
	err = collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	
	// Test successful stop
	err = collector.StopCollection()
	if err != nil {
		t.Fatalf("Expected no error stopping collection, got %v", err)
	}
	
	// Test that collection is stopped
	health, err := collector.GetHealth()
	if err == nil {
		t.Error("Expected error when checking health of stopped collector")
	}
	if health {
		t.Error("Expected collector to be unhealthy when stopped")
	}
}

func TestGetMetrics(t *testing.T) {
	mockClient := &MockManagementClient{}
	config := CollectorConfig{
		CollectionInterval: 50 * time.Millisecond, // Short interval for testing
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	ctx := context.Background()
	
	// Start collection
	err := collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	defer collector.StopCollection()
	
	// Wait for some metrics to be collected
	time.Sleep(200 * time.Millisecond)
	
	// Get all metrics
	now := time.Now()
	startTime := now.Add(-1 * time.Hour).Unix()
	endTime := now.Add(1 * time.Hour).Unix()
	
	metrics, err := collector.GetMetrics("", startTime, endTime)
	if err != nil {
		t.Fatalf("Expected no error getting metrics, got %v", err)
	}
	
	if len(metrics) == 0 {
		t.Error("Expected some metrics to be collected")
	}
	
	// Test filtering by node ID
	nodeMetrics, err := collector.GetMetrics("rabbit@node1", startTime, endTime)
	if err != nil {
		t.Fatalf("Expected no error getting node metrics, got %v", err)
	}
	
	// All metrics should be for the specified node
	for _, metric := range nodeMetrics {
		if metric.NodeID != "rabbit@node1" {
			t.Errorf("Expected metric for node 'rabbit@node1', got '%s'", metric.NodeID)
		}
	}
}

func TestGetHealth(t *testing.T) {
	mockClient := &MockManagementClient{}
	config := CollectorConfig{
		CollectionInterval: 15 * time.Second,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	
	// Test health when not running
	health, err := collector.GetHealth()
	if err == nil {
		t.Error("Expected error when checking health of stopped collector")
	}
	if health {
		t.Error("Expected collector to be unhealthy when stopped")
	}
	
	// Start collection
	ctx := context.Background()
	err = collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	defer collector.StopCollection()
	
	// Test health when running
	health, err = collector.GetHealth()
	if err != nil {
		t.Fatalf("Expected no error checking health, got %v", err)
	}
	if !health {
		t.Error("Expected collector to be healthy when running")
	}
}

func TestGetHealthWithAPIFailure(t *testing.T) {
	mockClient := &MockManagementClient{shouldFailHealthCheck: true}
	config := CollectorConfig{
		CollectionInterval: 15 * time.Second,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	ctx := context.Background()
	
	// We need to bypass the initial health check to test this scenario
	// This is a limitation of the current design - we might want to refactor
	// to allow starting with a failed health check for testing
	
	// For now, let's test with a client that fails health check after starting
	mockClient.shouldFailHealthCheck = false
	err := collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	defer collector.StopCollection()
	
	// Now make health check fail
	mockClient.shouldFailHealthCheck = true
	
	health, err := collector.GetHealth()
	if err == nil {
		t.Error("Expected error when API health check fails")
	}
	if health {
		t.Error("Expected collector to be unhealthy when API fails")
	}
}

func TestCollectMetricsWithErrors(t *testing.T) {
	// Test that collection continues even when some API calls fail
	mockClient := &MockManagementClient{
		shouldFailNodes: true, // This will cause node collection to fail
	}
	config := CollectorConfig{
		CollectionInterval: 50 * time.Millisecond,
		BufferSize:         1000,
		ClusterName:        "test-cluster",
		Environment:        "test",
		Region:             "us-east-1",
	}
	
	collector := NewMetricsCollector(mockClient, config)
	ctx := context.Background()
	
	err := collector.StartCollection(ctx)
	if err != nil {
		t.Fatalf("Expected no error starting collection, got %v", err)
	}
	defer collector.StopCollection()
	
	// Wait for some collection attempts
	time.Sleep(200 * time.Millisecond)
	
	// Should still collect queue and overview metrics
	now := time.Now()
	startTime := now.Add(-1 * time.Hour).Unix()
	endTime := now.Add(1 * time.Hour).Unix()
	
	metrics, err := collector.GetMetrics("", startTime, endTime)
	if err != nil {
		t.Fatalf("Expected no error getting metrics, got %v", err)
	}
	
	// Should have some metrics (from queues and overview) even though nodes failed
	if len(metrics) == 0 {
		t.Error("Expected some metrics even when node collection fails")
	}
	
	// Verify we don't have node metrics
	hasNodeMetrics := false
	for _, metric := range metrics {
		if metric.MetricType == "memory_used" {
			hasNodeMetrics = true
			break
		}
	}
	if hasNodeMetrics {
		t.Error("Expected no node metrics when node collection fails")
	}
}

func TestBoolToFloat(t *testing.T) {
	if boolToFloat(true) != 1.0 {
		t.Error("Expected true to convert to 1.0")
	}
	
	if boolToFloat(false) != 0.0 {
		t.Error("Expected false to convert to 0.0")
	}
}

func TestMergeTags(t *testing.T) {
	base := map[string]string{
		"cluster": "test-cluster",
		"env":     "test",
	}
	
	additional := map[string]string{
		"vhost": "/",
		"env":   "production", // This should override the base value
	}
	
	result := mergeTags(base, additional)
	
	if result["cluster"] != "test-cluster" {
		t.Errorf("Expected cluster tag to be 'test-cluster', got '%s'", result["cluster"])
	}
	
	if result["vhost"] != "/" {
		t.Errorf("Expected vhost tag to be '/', got '%s'", result["vhost"])
	}
	
	if result["env"] != "production" {
		t.Errorf("Expected env tag to be overridden to 'production', got '%s'", result["env"])
	}
}