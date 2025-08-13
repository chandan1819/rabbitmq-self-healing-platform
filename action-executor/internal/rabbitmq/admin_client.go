package rabbitmq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"

	"action-executor/internal/executor"
	"github.com/rabbitmq-anomaly-detection/common/circuitbreaker"
)

// AdminClient provides RabbitMQ management API operations
type AdminClient struct {
	baseURL        string
	username       string
	password       string
	httpClient     *http.Client
	circuitBreaker *circuitbreaker.CircuitBreaker
}

// NewAdminClient creates a new RabbitMQ admin client
func NewAdminClient(baseURL, username, password string) *AdminClient {
	cb := circuitbreaker.NewCircuitBreaker(circuitbreaker.Config{
		Name:        "rabbitmq-admin-api",
		MaxFailures: 3,
		Timeout:     30 * time.Second,
		MaxRequests: 2,
	})

	return &AdminClient{
		baseURL:        baseURL,
		username:       username,
		password:       password,
		circuitBreaker: cb,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetClusterInfo retrieves cluster information
func (c *AdminClient) GetClusterInfo() (*executor.ClusterInfo, error) {
	// Get cluster name
	clusterName, err := c.getClusterName()
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster name: %w", err)
	}

	// Get nodes information
	nodes, err := c.getNodes()
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}

	// Get cluster status
	runningNodes, partitions, alarms, err := c.getClusterStatus()
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster status: %w", err)
	}

	return &executor.ClusterInfo{
		Name:         clusterName,
		Nodes:        nodes,
		RunningNodes: runningNodes,
		Partitions:   partitions,
		AlarmNodes:   alarms,
	}, nil
}

// GetNodeInfo retrieves information about a specific node
func (c *AdminClient) GetNodeInfo(nodeName string) (*executor.NodeInfo, error) {
	resp, err := c.makeRequest("GET", fmt.Sprintf("/api/nodes/%s", url.PathEscape(nodeName)), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get node info: HTTP %d", resp.StatusCode)
	}

	var nodeData map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&nodeData); err != nil {
		return nil, fmt.Errorf("failed to decode node response: %w", err)
	}

	return &executor.NodeInfo{
		Name:        getString(nodeData, "name"),
		Type:        getString(nodeData, "type"),
		Running:     getBool(nodeData, "running"),
		MemoryUsed:  getInt64(nodeData, "mem_used"),
		MemoryLimit: getInt64(nodeData, "mem_limit"),
		DiskFree:    getInt64(nodeData, "disk_free"),
		Partitions:  getStringSlice(nodeData, "partitions"),
		Metadata:    getStringMap(nodeData, "metadata"),
	}, nil
}

// GetQueues retrieves information about queues
func (c *AdminClient) GetQueues() ([]executor.QueueInfo, error) {
	resp, err := c.makeRequest("GET", "/api/queues", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get queues: HTTP %d", resp.StatusCode)
	}

	var queuesData []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&queuesData); err != nil {
		return nil, fmt.Errorf("failed to decode queues response: %w", err)
	}

	queues := make([]executor.QueueInfo, len(queuesData))
	for i, queueData := range queuesData {
		queues[i] = executor.QueueInfo{
			Name:       getString(queueData, "name"),
			VHost:      getString(queueData, "vhost"),
			Node:       getString(queueData, "node"),
			Messages:   getInt64(queueData, "messages"),
			Consumers:  getInt(queueData, "consumers"),
			State:      getString(queueData, "state"),
			Durable:    getBool(queueData, "durable"),
			AutoDelete: getBool(queueData, "auto_delete"),
			Arguments:  getMap(queueData, "arguments"),
		}
	}

	return queues, nil
}

// RestartNode performs a graceful restart of a RabbitMQ node
func (c *AdminClient) RestartNode(nodeName string, drainTimeout time.Duration) error {
	return c.circuitBreaker.Execute(
		context.Background(),
		func() error {
			// First, stop the application on the node
			stopPayload := map[string]interface{}{
				"node": nodeName,
			}

			resp, err := c.makeRequest("POST", "/api/nodes/"+url.PathEscape(nodeName)+"/stop", stopPayload)
			if err != nil {
				return fmt.Errorf("failed to stop node: %w", err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
				return fmt.Errorf("failed to stop node: HTTP %d", resp.StatusCode)
			}

			// Wait for the node to drain connections
			time.Sleep(drainTimeout)

			// Start the node
			startPayload := map[string]interface{}{
				"node": nodeName,
			}

			resp, err = c.makeRequest("POST", "/api/nodes/"+url.PathEscape(nodeName)+"/start", startPayload)
			if err != nil {
				return fmt.Errorf("failed to start node: %w", err)
			}
			resp.Body.Close()

			if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
				return fmt.Errorf("failed to start node: HTTP %d", resp.StatusCode)
			}

			return nil
		},
	)
}

// RebalanceQueues moves queues from source node to target nodes
func (c *AdminClient) RebalanceQueues(sourceNode string, targetNodes []string, queuePattern string) error {
	return c.circuitBreaker.Execute(
		context.Background(),
		func() error {
			// Get queues on the source node
			queues, err := c.getQueuesOnNode(sourceNode, queuePattern)
			if err != nil {
				return fmt.Errorf("failed to get queues on node %s: %w", sourceNode, err)
			}

			// Distribute queues across target nodes
			targetIndex := 0
			for _, queue := range queues {
				targetNode := targetNodes[targetIndex%len(targetNodes)]
				
				if err := c.moveQueue(queue.Name, queue.VHost, targetNode); err != nil {
					return fmt.Errorf("failed to move queue %s to node %s: %w", queue.Name, targetNode, err)
				}
				
				targetIndex++
			}

			return nil
		},
	)
}

// HealPartition attempts to heal network partitions
func (c *AdminClient) HealPartition(timeout time.Duration) error {
	// Get current cluster status
	_, partitions, _, err := c.getClusterStatus()
	if err != nil {
		return fmt.Errorf("failed to get cluster status: %w", err)
	}

	if len(partitions) == 0 {
		return nil // No partitions to heal
	}

	// Attempt to heal partitions by restarting affected nodes
	for _, partition := range partitions {
		healPayload := map[string]interface{}{
			"node": partition,
		}

		resp, err := c.makeRequest("POST", "/api/partitions/heal", healPayload)
		if err != nil {
			return fmt.Errorf("failed to heal partition for node %s: %w", partition, err)
		}
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			return fmt.Errorf("failed to heal partition for node %s: HTTP %d", partition, resp.StatusCode)
		}
	}

	return nil
}

// ScaleResources adjusts resource limits for a node
func (c *AdminClient) ScaleResources(nodeName string, resourceType string, newLimit int64) error {
	scalePayload := map[string]interface{}{
		"node":          nodeName,
		"resource_type": resourceType,
		"new_limit":     newLimit,
	}

	resp, err := c.makeRequest("POST", "/api/nodes/"+url.PathEscape(nodeName)+"/scale", scalePayload)
	if err != nil {
		return fmt.Errorf("failed to scale resources: %w", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to scale resources: HTTP %d", resp.StatusCode)
	}

	return nil
}

// Helper methods

func (c *AdminClient) makeRequest(method, path string, payload interface{}) (*http.Response, error) {
	var body []byte
	var err error

	if payload != nil {
		body, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal payload: %w", err)
		}
	}

	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Content-Type", "application/json")

	return c.httpClient.Do(req)
}

func (c *AdminClient) getClusterName() (string, error) {
	resp, err := c.makeRequest("GET", "/api/cluster-name", nil)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return getString(result, "name"), nil
}

func (c *AdminClient) getNodes() ([]executor.NodeInfo, error) {
	resp, err := c.makeRequest("GET", "/api/nodes", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var nodesData []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&nodesData); err != nil {
		return nil, err
	}

	nodes := make([]executor.NodeInfo, len(nodesData))
	for i, nodeData := range nodesData {
		nodes[i] = executor.NodeInfo{
			Name:        getString(nodeData, "name"),
			Type:        getString(nodeData, "type"),
			Running:     getBool(nodeData, "running"),
			MemoryUsed:  getInt64(nodeData, "mem_used"),
			MemoryLimit: getInt64(nodeData, "mem_limit"),
			DiskFree:    getInt64(nodeData, "disk_free"),
			Partitions:  getStringSlice(nodeData, "partitions"),
		}
	}

	return nodes, nil
}

func (c *AdminClient) getClusterStatus() ([]string, []string, []string, error) {
	resp, err := c.makeRequest("GET", "/api/cluster-status", nil)
	if err != nil {
		return nil, nil, nil, err
	}
	defer resp.Body.Close()

	var status map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, nil, nil, err
	}

	return getStringSlice(status, "running_nodes"),
		getStringSlice(status, "partitions"),
		getStringSlice(status, "alarms"),
		nil
}

func (c *AdminClient) getQueuesOnNode(nodeName, pattern string) ([]executor.QueueInfo, error) {
	queues, err := c.GetQueues()
	if err != nil {
		return nil, err
	}

	var nodeQueues []executor.QueueInfo
	for _, queue := range queues {
		if queue.Node == nodeName {
			// Apply pattern matching if specified
			if pattern == "" || matchesPattern(queue.Name, pattern) {
				nodeQueues = append(nodeQueues, queue)
			}
		}
	}

	return nodeQueues, nil
}

func (c *AdminClient) moveQueue(queueName, vhost, targetNode string) error {
	movePayload := map[string]interface{}{
		"queue":       queueName,
		"vhost":       vhost,
		"target_node": targetNode,
	}

	resp, err := c.makeRequest("POST", "/api/queues/move", movePayload)
	if err != nil {
		return err
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	return nil
}

// Utility functions for extracting values from maps
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func getInt(m map[string]interface{}, key string) int {
	if v, ok := m[key]; ok {
		if i, ok := v.(float64); ok {
			return int(i)
		}
	}
	return 0
}

func getInt64(m map[string]interface{}, key string) int64 {
	if v, ok := m[key]; ok {
		if i, ok := v.(float64); ok {
			return int64(i)
		}
	}
	return 0
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key]; ok {
		if slice, ok := v.([]interface{}); ok {
			result := make([]string, len(slice))
			for i, item := range slice {
				if s, ok := item.(string); ok {
					result[i] = s
				}
			}
			return result
		}
	}
	return []string{}
}

func getStringMap(m map[string]interface{}, key string) map[string]string {
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]interface{}); ok {
			result := make(map[string]string)
			for k, v := range subMap {
				if s, ok := v.(string); ok {
					result[k] = s
				}
			}
			return result
		}
	}
	return make(map[string]string)
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key]; ok {
		if subMap, ok := v.(map[string]interface{}); ok {
			return subMap
		}
	}
	return make(map[string]interface{})
}

func matchesPattern(name, pattern string) bool {
	// Simple pattern matching - in production, you might want to use regex
	if pattern == "*" {
		return true
	}
	return name == pattern
}