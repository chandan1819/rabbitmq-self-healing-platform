package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/circuitbreaker"
)

// ManagementClient represents a client for RabbitMQ Management API
type ManagementClient struct {
	baseURL        string
	username       string
	password       string
	httpClient     *http.Client
	circuitBreaker *circuitbreaker.CircuitBreaker
}

// NewManagementClient creates a new RabbitMQ Management API client
func NewManagementClient(baseURL, username, password string) *ManagementClient {
	cb := circuitbreaker.NewCircuitBreaker(circuitbreaker.Config{
		Name:        "rabbitmq-management-api",
		MaxFailures: 5,
		Timeout:     60 * time.Second,
		MaxRequests: 3,
	})

	return &ManagementClient{
		baseURL:        baseURL,
		username:       username,
		password:       password,
		circuitBreaker: cb,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// NodeStats represents node statistics from RabbitMQ Management API
type NodeStats struct {
	Name            string  `json:"name"`
	Type            string  `json:"type"`
	Running         bool    `json:"running"`
	MemUsed         int64   `json:"mem_used"`
	MemLimit        int64   `json:"mem_limit"`
	MemAlarm        bool    `json:"mem_alarm"`
	DiskFree        int64   `json:"disk_free"`
	DiskFreeLimit   int64   `json:"disk_free_limit"`
	DiskFreeAlarm   bool    `json:"disk_free_alarm"`
	ProcUsed        int     `json:"proc_used"`
	ProcTotal       int     `json:"proc_total"`
	FdUsed          int     `json:"fd_used"`
	FdTotal         int     `json:"fd_total"`
	SocketsUsed     int     `json:"sockets_used"`
	SocketsTotal    int     `json:"sockets_total"`
	RunQueue        int     `json:"run_queue"`
	Processors      int     `json:"processors"`
	NetTicktime     int     `json:"net_ticktime"`
	Uptime          int64   `json:"uptime"`
}

// QueueStats represents queue statistics from RabbitMQ Management API
type QueueStats struct {
	Name                string                 `json:"name"`
	Vhost               string                 `json:"vhost"`
	Durable             bool                   `json:"durable"`
	AutoDelete          bool                   `json:"auto_delete"`
	Arguments           map[string]interface{} `json:"arguments"`
	Node                string                 `json:"node"`
	Status              string                 `json:"status"`
	Messages            int64                  `json:"messages"`
	MessagesReady       int64                  `json:"messages_ready"`
	MessagesUnacked     int64                  `json:"messages_unacknowledged"`
	MessageStats        MessageStats           `json:"message_stats"`
	Consumers           int                    `json:"consumers"`
	ConsumerUtilisation float64                `json:"consumer_utilisation"`
	Memory              int64                  `json:"memory"`
	BackingQueueStatus  BackingQueueStatus     `json:"backing_queue_status"`
}

// MessageStats represents message statistics
type MessageStats struct {
	Publish        int64   `json:"publish"`
	PublishDetails Details `json:"publish_details"`
	Deliver        int64   `json:"deliver"`
	DeliverDetails Details `json:"deliver_details"`
	Ack            int64   `json:"ack"`
	AckDetails     Details `json:"ack_details"`
}

// Details represents rate details
type Details struct {
	Rate float64 `json:"rate"`
}

// BackingQueueStatus represents backing queue status
type BackingQueueStatus struct {
	Q1  int64 `json:"q1"`
	Q2  int64 `json:"q2"`
	Q3  int64 `json:"q3"`
	Q4  int64 `json:"q4"`
	Len int64 `json:"len"`
}

// OverviewStats represents overview statistics from RabbitMQ Management API
type OverviewStats struct {
	ManagementVersion   string                 `json:"management_version"`
	RabbitmqVersion     string                 `json:"rabbitmq_version"`
	ErlangVersion       string                 `json:"erlang_version"`
	ClusterName         string                 `json:"cluster_name"`
	Contexts            []Context              `json:"contexts"`
	MessageStats        MessageStats           `json:"message_stats"`
	QueueTotals         QueueTotals            `json:"queue_totals"`
	ObjectTotals        ObjectTotals           `json:"object_totals"`
	StatisticsDBEventQueue int                `json:"statistics_db_event_queue"`
	Node                string                 `json:"node"`
	Listeners           []Listener             `json:"listeners"`
	StatisticsDBNode    string                 `json:"statistics_db_node"`
}

// Context represents a context
type Context struct {
	Node        string `json:"node"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Port        string `json:"port"`
}

// QueueTotals represents queue totals
type QueueTotals struct {
	Messages            int64 `json:"messages"`
	MessagesReady       int64 `json:"messages_ready"`
	MessagesUnacked     int64 `json:"messages_unacknowledged"`
}

// ObjectTotals represents object totals
type ObjectTotals struct {
	Consumers   int `json:"consumers"`
	Queues      int `json:"queues"`
	Exchanges   int `json:"exchanges"`
	Connections int `json:"connections"`
	Channels    int `json:"channels"`
}

// Listener represents a listener
type Listener struct {
	Node      string `json:"node"`
	Protocol  string `json:"protocol"`
	IPAddress string `json:"ip_address"`
	Port      int    `json:"port"`
}

// GetNodes retrieves node statistics from RabbitMQ Management API
func (c *ManagementClient) GetNodes() ([]NodeStats, error) {
	var nodes []NodeStats
	
	err := c.circuitBreaker.ExecuteWithFallback(
		context.Background(),
		func() error {
			url := fmt.Sprintf("%s/api/nodes", c.baseURL)
			
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				return fmt.Errorf("failed to create request: %w", err)
			}
			
			req.SetBasicAuth(c.username, c.password)
			req.Header.Set("Content-Type", "application/json")
			
			resp, err := c.httpClient.Do(req)
			if err != nil {
				return fmt.Errorf("failed to execute request: %w", err)
			}
			defer resp.Body.Close()
			
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("API request failed with status: %d", resp.StatusCode)
			}
			
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}
			
			if err := json.Unmarshal(body, &nodes); err != nil {
				return fmt.Errorf("failed to unmarshal response: %w", err)
			}
			
			return nil
		},
		func() error {
			// Fallback: return empty nodes with warning
			nodes = []NodeStats{}
			return fmt.Errorf("circuit breaker open: using fallback empty nodes data")
		},
	)
	
	return nodes, err
}

// GetQueues retrieves queue statistics from RabbitMQ Management API
func (c *ManagementClient) GetQueues() ([]QueueStats, error) {
	var queues []QueueStats
	
	err := c.circuitBreaker.ExecuteWithFallback(
		context.Background(),
		func() error {
			url := fmt.Sprintf("%s/api/queues", c.baseURL)
			
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				return fmt.Errorf("failed to create request: %w", err)
			}
			
			req.SetBasicAuth(c.username, c.password)
			req.Header.Set("Content-Type", "application/json")
			
			resp, err := c.httpClient.Do(req)
			if err != nil {
				return fmt.Errorf("failed to execute request: %w", err)
			}
			defer resp.Body.Close()
			
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("API request failed with status: %d", resp.StatusCode)
			}
			
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}
			
			if err := json.Unmarshal(body, &queues); err != nil {
				return fmt.Errorf("failed to unmarshal response: %w", err)
			}
			
			return nil
		},
		func() error {
			// Fallback: return empty queues with warning
			queues = []QueueStats{}
			return fmt.Errorf("circuit breaker open: using fallback empty queues data")
		},
	)
	
	return queues, err
}

// GetOverview retrieves overview statistics from RabbitMQ Management API
func (c *ManagementClient) GetOverview() (*OverviewStats, error) {
	var overview OverviewStats
	
	err := c.circuitBreaker.ExecuteWithFallback(
		context.Background(),
		func() error {
			url := fmt.Sprintf("%s/api/overview", c.baseURL)
			
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				return fmt.Errorf("failed to create request: %w", err)
			}
			
			req.SetBasicAuth(c.username, c.password)
			req.Header.Set("Content-Type", "application/json")
			
			resp, err := c.httpClient.Do(req)
			if err != nil {
				return fmt.Errorf("failed to execute request: %w", err)
			}
			defer resp.Body.Close()
			
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("API request failed with status: %d", resp.StatusCode)
			}
			
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}
			
			if err := json.Unmarshal(body, &overview); err != nil {
				return fmt.Errorf("failed to unmarshal response: %w", err)
			}
			
			return nil
		},
		func() error {
			// Fallback: return minimal overview data
			overview = OverviewStats{
				ClusterName: "unknown",
				Node:        "unknown",
			}
			return fmt.Errorf("circuit breaker open: using fallback overview data")
		},
	)
	
	return &overview, err
}

// HealthCheck performs a health check on the RabbitMQ Management API
func (c *ManagementClient) HealthCheck() error {
	return c.circuitBreaker.Execute(
		context.Background(),
		func() error {
			url := fmt.Sprintf("%s/api/overview", c.baseURL)
			
			req, err := http.NewRequest("GET", url, nil)
			if err != nil {
				return fmt.Errorf("failed to create request: %w", err)
			}
			
			req.SetBasicAuth(c.username, c.password)
			req.Header.Set("Content-Type", "application/json")
			
			resp, err := c.httpClient.Do(req)
			if err != nil {
				return fmt.Errorf("failed to execute request: %w", err)
			}
			defer resp.Body.Close()
			
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("health check failed with status: %d", resp.StatusCode)
			}
			
			return nil
		},
	)
}

// GetCircuitBreakerState returns the current circuit breaker state
func (c *ManagementClient) GetCircuitBreakerState() circuitbreaker.State {
	return c.circuitBreaker.GetState()
}

// ResetCircuitBreaker resets the circuit breaker
func (c *ManagementClient) ResetCircuitBreaker() {
	c.circuitBreaker.Reset()
}