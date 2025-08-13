package rabbitmq

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewManagementClient(t *testing.T) {
	client := NewManagementClient("http://localhost:15672", "guest", "guest")
	
	if client.baseURL != "http://localhost:15672" {
		t.Errorf("Expected baseURL to be 'http://localhost:15672', got '%s'", client.baseURL)
	}
	
	if client.username != "guest" {
		t.Errorf("Expected username to be 'guest', got '%s'", client.username)
	}
	
	if client.password != "guest" {
		t.Errorf("Expected password to be 'guest', got '%s'", client.password)
	}
	
	if client.httpClient == nil {
		t.Error("Expected httpClient to be initialized")
	}
}

func TestGetNodes(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/nodes" {
			t.Errorf("Expected path '/api/nodes', got '%s'", r.URL.Path)
		}
		
		if r.Method != "GET" {
			t.Errorf("Expected method 'GET', got '%s'", r.Method)
		}
		
		// Check basic auth
		username, password, ok := r.BasicAuth()
		if !ok || username != "guest" || password != "guest" {
			t.Error("Expected basic auth with username 'guest' and password 'guest'")
		}
		
		// Mock response
		nodes := []NodeStats{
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
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nodes)
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	nodes, err := client.GetNodes()
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if len(nodes) != 1 {
		t.Fatalf("Expected 1 node, got %d", len(nodes))
	}
	
	node := nodes[0]
	if node.Name != "rabbit@node1" {
		t.Errorf("Expected node name 'rabbit@node1', got '%s'", node.Name)
	}
	
	if node.MemUsed != 1024000 {
		t.Errorf("Expected MemUsed to be 1024000, got %d", node.MemUsed)
	}
	
	if !node.Running {
		t.Error("Expected node to be running")
	}
}

func TestGetQueues(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/queues" {
			t.Errorf("Expected path '/api/queues', got '%s'", r.URL.Path)
		}
		
		// Mock response
		queues := []QueueStats{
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
				MessageStats: MessageStats{
					Publish: 1000,
					PublishDetails: Details{Rate: 10.5},
					Deliver: 900,
					DeliverDetails: Details{Rate: 9.2},
					Ack:     850,
					AckDetails: Details{Rate: 8.8},
				},
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(queues)
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	queues, err := client.GetQueues()
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if len(queues) != 1 {
		t.Fatalf("Expected 1 queue, got %d", len(queues))
	}
	
	queue := queues[0]
	if queue.Name != "test.queue" {
		t.Errorf("Expected queue name 'test.queue', got '%s'", queue.Name)
	}
	
	if queue.Messages != 100 {
		t.Errorf("Expected Messages to be 100, got %d", queue.Messages)
	}
	
	if queue.MessageStats.PublishDetails.Rate != 10.5 {
		t.Errorf("Expected publish rate to be 10.5, got %f", queue.MessageStats.PublishDetails.Rate)
	}
}

func TestGetOverview(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/overview" {
			t.Errorf("Expected path '/api/overview', got '%s'", r.URL.Path)
		}
		
		// Mock response
		overview := OverviewStats{
			ManagementVersion: "3.8.9",
			RabbitmqVersion:   "3.8.9",
			ErlangVersion:     "23.0.3",
			ClusterName:       "rabbit@localhost",
			Node:              "rabbit@node1",
			MessageStats: MessageStats{
				Publish: 5000,
				PublishDetails: Details{Rate: 50.0},
				Deliver: 4800,
				DeliverDetails: Details{Rate: 48.0},
			},
			QueueTotals: QueueTotals{
				Messages:            500,
				MessagesReady:       400,
				MessagesUnacked:     100,
			},
			ObjectTotals: ObjectTotals{
				Consumers:   10,
				Queues:      5,
				Exchanges:   7,
				Connections: 3,
				Channels:    8,
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(overview)
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	overview, err := client.GetOverview()
	
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	
	if overview.RabbitmqVersion != "3.8.9" {
		t.Errorf("Expected RabbitMQ version '3.8.9', got '%s'", overview.RabbitmqVersion)
	}
	
	if overview.QueueTotals.Messages != 500 {
		t.Errorf("Expected total messages to be 500, got %d", overview.QueueTotals.Messages)
	}
	
	if overview.ObjectTotals.Queues != 5 {
		t.Errorf("Expected total queues to be 5, got %d", overview.ObjectTotals.Queues)
	}
}

func TestHealthCheck(t *testing.T) {
	// Test successful health check
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	err := client.HealthCheck()
	
	if err != nil {
		t.Errorf("Expected no error for successful health check, got %v", err)
	}
}

func TestHealthCheckFailure(t *testing.T) {
	// Test failed health check
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	err := client.HealthCheck()
	
	if err == nil {
		t.Error("Expected error for failed health check")
	}
}

func TestAPIRequestFailure(t *testing.T) {
	// Test API request failure
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	_, err := client.GetNodes()
	
	if err == nil {
		t.Error("Expected error for unauthorized request")
	}
}

func TestInvalidJSON(t *testing.T) {
	// Test invalid JSON response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("invalid json"))
	}))
	defer server.Close()
	
	client := NewManagementClient(server.URL, "guest", "guest")
	_, err := client.GetNodes()
	
	if err == nil {
		t.Error("Expected error for invalid JSON response")
	}
}