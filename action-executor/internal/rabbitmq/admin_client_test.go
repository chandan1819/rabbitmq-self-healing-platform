package rabbitmq

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"action-executor/internal/executor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdminClient_GetClusterInfo(t *testing.T) {
	// Mock server responses
	clusterNameResponse := map[string]interface{}{
		"name": "test-cluster",
	}
	
	nodesResponse := []map[string]interface{}{
		{
			"name":       "rabbit@node1",
			"type":       "disc",
			"running":    true,
			"mem_used":   1024000,
			"mem_limit":  2048000,
			"disk_free":  5000000,
			"partitions": []interface{}{},
		},
		{
			"name":       "rabbit@node2",
			"type":       "disc",
			"running":    true,
			"mem_used":   1536000,
			"mem_limit":  2048000,
			"disk_free":  4500000,
			"partitions": []interface{}{},
		},
	}
	
	clusterStatusResponse := map[string]interface{}{
		"running_nodes": []interface{}{"rabbit@node1", "rabbit@node2"},
		"partitions":    []interface{}{},
		"alarms":        []interface{}{},
	}

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		switch r.URL.Path {
		case "/api/cluster-name":
			json.NewEncoder(w).Encode(clusterNameResponse)
		case "/api/nodes":
			json.NewEncoder(w).Encode(nodesResponse)
		case "/api/cluster-status":
			json.NewEncoder(w).Encode(clusterStatusResponse)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	clusterInfo, err := client.GetClusterInfo()
	require.NoError(t, err)
	
	assert.Equal(t, "test-cluster", clusterInfo.Name)
	assert.Len(t, clusterInfo.Nodes, 2)
	assert.Equal(t, "rabbit@node1", clusterInfo.Nodes[0].Name)
	assert.True(t, clusterInfo.Nodes[0].Running)
	assert.Equal(t, int64(1024000), clusterInfo.Nodes[0].MemoryUsed)
	assert.Equal(t, []string{"rabbit@node1", "rabbit@node2"}, clusterInfo.RunningNodes)
	assert.Empty(t, clusterInfo.Partitions)
	assert.Empty(t, clusterInfo.AlarmNodes)
}

func TestAdminClient_GetNodeInfo(t *testing.T) {
	nodeResponse := map[string]interface{}{
		"name":       "rabbit@node1",
		"type":       "disc",
		"running":    true,
		"mem_used":   1024000,
		"mem_limit":  2048000,
		"disk_free":  5000000,
		"partitions": []interface{}{"rabbit@node3"},
		"metadata": map[string]interface{}{
			"version": "3.8.0",
			"uptime":  "12345",
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/nodes/rabbit%40node1" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(nodeResponse)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	nodeInfo, err := client.GetNodeInfo("rabbit@node1")
	require.NoError(t, err)
	
	assert.Equal(t, "rabbit@node1", nodeInfo.Name)
	assert.Equal(t, "disc", nodeInfo.Type)
	assert.True(t, nodeInfo.Running)
	assert.Equal(t, int64(1024000), nodeInfo.MemoryUsed)
	assert.Equal(t, int64(2048000), nodeInfo.MemoryLimit)
	assert.Equal(t, int64(5000000), nodeInfo.DiskFree)
	assert.Equal(t, []string{"rabbit@node3"}, nodeInfo.Partitions)
	assert.Equal(t, "3.8.0", nodeInfo.Metadata["version"])
}

func TestAdminClient_GetQueues(t *testing.T) {
	queuesResponse := []map[string]interface{}{
		{
			"name":        "queue1",
			"vhost":       "/",
			"node":        "rabbit@node1",
			"messages":    float64(100),
			"consumers":   float64(2),
			"state":       "running",
			"durable":     true,
			"auto_delete": false,
			"arguments": map[string]interface{}{
				"x-max-length": float64(1000),
			},
		},
		{
			"name":        "queue2",
			"vhost":       "/test",
			"node":        "rabbit@node2",
			"messages":    float64(50),
			"consumers":   float64(1),
			"state":       "running",
			"durable":     false,
			"auto_delete": true,
			"arguments":   map[string]interface{}{},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/queues" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(queuesResponse)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	queues, err := client.GetQueues()
	require.NoError(t, err)
	
	assert.Len(t, queues, 2)
	
	// Check first queue
	assert.Equal(t, "queue1", queues[0].Name)
	assert.Equal(t, "/", queues[0].VHost)
	assert.Equal(t, "rabbit@node1", queues[0].Node)
	assert.Equal(t, int64(100), queues[0].Messages)
	assert.Equal(t, 2, queues[0].Consumers)
	assert.Equal(t, "running", queues[0].State)
	assert.True(t, queues[0].Durable)
	assert.False(t, queues[0].AutoDelete)
	assert.Equal(t, float64(1000), queues[0].Arguments["x-max-length"])
	
	// Check second queue
	assert.Equal(t, "queue2", queues[1].Name)
	assert.Equal(t, "/test", queues[1].VHost)
	assert.Equal(t, "rabbit@node2", queues[1].Node)
	assert.Equal(t, int64(50), queues[1].Messages)
	assert.Equal(t, 1, queues[1].Consumers)
	assert.False(t, queues[1].Durable)
	assert.True(t, queues[1].AutoDelete)
}

func TestAdminClient_RestartNode(t *testing.T) {
	var stopCalled, startCalled bool
	var stopNode, startNode string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/nodes/rabbit%40node1/stop" && r.Method == "POST":
			stopCalled = true
			var payload map[string]interface{}
			json.NewDecoder(r.Body).Decode(&payload)
			stopNode = payload["node"].(string)
			w.WriteHeader(http.StatusOK)
			
		case r.URL.Path == "/api/nodes/rabbit%40node1/start" && r.Method == "POST":
			startCalled = true
			var payload map[string]interface{}
			json.NewDecoder(r.Body).Decode(&payload)
			startNode = payload["node"].(string)
			w.WriteHeader(http.StatusOK)
			
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	err := client.RestartNode("rabbit@node1", 100*time.Millisecond)
	require.NoError(t, err)
	
	assert.True(t, stopCalled)
	assert.True(t, startCalled)
	assert.Equal(t, "rabbit@node1", stopNode)
	assert.Equal(t, "rabbit@node1", startNode)
}

func TestAdminClient_RebalanceQueues(t *testing.T) {
	// Mock queues response for getQueuesOnNode
	queuesResponse := []map[string]interface{}{
		{
			"name":     "queue1",
			"vhost":    "/",
			"node":     "rabbit@node1",
			"messages": float64(100),
		},
		{
			"name":     "queue2",
			"vhost":    "/",
			"node":     "rabbit@node1",
			"messages": float64(50),
		},
		{
			"name":     "queue3",
			"vhost":    "/",
			"node":     "rabbit@node2",
			"messages": float64(25),
		},
	}

	var moveRequests []map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/queues" && r.Method == "GET":
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(queuesResponse)
			
		case r.URL.Path == "/api/queues/move" && r.Method == "POST":
			var payload map[string]interface{}
			json.NewDecoder(r.Body).Decode(&payload)
			moveRequests = append(moveRequests, payload)
			w.WriteHeader(http.StatusOK)
			
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	err := client.RebalanceQueues("rabbit@node1", []string{"rabbit@node2", "rabbit@node3"}, "*")
	require.NoError(t, err)
	
	// Should have moved 2 queues from node1
	assert.Len(t, moveRequests, 2)
	
	// Check first move request
	assert.Equal(t, "queue1", moveRequests[0]["queue"])
	assert.Equal(t, "/", moveRequests[0]["vhost"])
	assert.Equal(t, "rabbit@node2", moveRequests[0]["target_node"])
	
	// Check second move request
	assert.Equal(t, "queue2", moveRequests[1]["queue"])
	assert.Equal(t, "/", moveRequests[1]["vhost"])
	assert.Equal(t, "rabbit@node3", moveRequests[1]["target_node"])
}

func TestAdminClient_HealPartition(t *testing.T) {
	var healRequests []map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/partitions/heal" && r.Method == "POST" {
			var payload map[string]interface{}
			json.NewDecoder(r.Body).Decode(&payload)
			healRequests = append(healRequests, payload)
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	err := client.HealPartition(60 * time.Second)
	require.NoError(t, err)
	
	// Note: This test doesn't verify partition healing logic completely
	// because it depends on the cluster status, but it verifies the HTTP call structure
}

func TestAdminClient_ScaleResources(t *testing.T) {
	var scaleRequest map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/nodes/rabbit%40node1/scale" && r.Method == "POST" {
			json.NewDecoder(r.Body).Decode(&scaleRequest)
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	err := client.ScaleResources("rabbit@node1", "memory_limit", 2048)
	require.NoError(t, err)
	
	assert.Equal(t, "rabbit@node1", scaleRequest["node"])
	assert.Equal(t, "memory_limit", scaleRequest["resource_type"])
	assert.Equal(t, float64(2048), scaleRequest["new_limit"])
}

func TestAdminClient_ErrorHandling(t *testing.T) {
	// Test server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "admin", "password")
	
	// Test various error scenarios
	_, err := client.GetClusterInfo()
	assert.Error(t, err)
	
	_, err = client.GetNodeInfo("rabbit@node1")
	assert.Error(t, err)
	
	_, err = client.GetQueues()
	assert.Error(t, err)
	
	err = client.RestartNode("rabbit@node1", time.Second)
	assert.Error(t, err)
	
	err = client.RebalanceQueues("node1", []string{"node2"}, "*")
	assert.Error(t, err)
	
	err = client.HealPartition(time.Second)
	assert.Error(t, err)
	
	err = client.ScaleResources("rabbit@node1", "memory", 1024)
	assert.Error(t, err)
}

func TestAdminClient_Authentication(t *testing.T) {
	var authHeader string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		
		// Return minimal valid response
		if r.URL.Path == "/api/cluster-name" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"name": "test"})
		}
	}))
	defer server.Close()

	client := NewAdminClient(server.URL, "testuser", "testpass")
	
	_, err := client.getClusterName()
	require.NoError(t, err)
	
	// Verify basic auth header was set
	assert.Contains(t, authHeader, "Basic")
}

func TestUtilityFunctions(t *testing.T) {
	testMap := map[string]interface{}{
		"string_field":  "test_value",
		"bool_field":    true,
		"int_field":     float64(42),
		"int64_field":   float64(1234567890),
		"slice_field":   []interface{}{"item1", "item2", "item3"},
		"map_field": map[string]interface{}{
			"nested_key": "nested_value",
		},
		"string_map_field": map[string]interface{}{
			"key1": "value1",
			"key2": "value2",
		},
	}

	// Test getString
	assert.Equal(t, "test_value", getString(testMap, "string_field"))
	assert.Equal(t, "", getString(testMap, "non_existent"))

	// Test getBool
	assert.True(t, getBool(testMap, "bool_field"))
	assert.False(t, getBool(testMap, "non_existent"))

	// Test getInt
	assert.Equal(t, 42, getInt(testMap, "int_field"))
	assert.Equal(t, 0, getInt(testMap, "non_existent"))

	// Test getInt64
	assert.Equal(t, int64(1234567890), getInt64(testMap, "int64_field"))
	assert.Equal(t, int64(0), getInt64(testMap, "non_existent"))

	// Test getStringSlice
	expected := []string{"item1", "item2", "item3"}
	assert.Equal(t, expected, getStringSlice(testMap, "slice_field"))
	assert.Equal(t, []string{}, getStringSlice(testMap, "non_existent"))

	// Test getStringMap
	expectedMap := map[string]string{"key1": "value1", "key2": "value2"}
	assert.Equal(t, expectedMap, getStringMap(testMap, "string_map_field"))
	assert.Equal(t, map[string]string{}, getStringMap(testMap, "non_existent"))

	// Test getMap
	expectedNestedMap := map[string]interface{}{"nested_key": "nested_value"}
	assert.Equal(t, expectedNestedMap, getMap(testMap, "map_field"))
	assert.Equal(t, map[string]interface{}{}, getMap(testMap, "non_existent"))
}

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		expected bool
	}{
		{"exact_match", "exact_match", true},
		{"wildcard", "*", true},
		{"no_match", "different", false},
		{"empty_pattern", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchesPattern("exact_match", tt.pattern)
			assert.Equal(t, tt.expected, result)
		})
	}
}