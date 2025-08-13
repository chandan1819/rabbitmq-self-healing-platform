# RabbitMQ Anomaly Detection System - API Documentation

## Overview

The RabbitMQ Anomaly Detection System provides a comprehensive REST API for monitoring cluster health, managing anomalies, and controlling automated actions. This documentation covers all available endpoints, authentication, and usage examples.

## Base URL

```
https://api.rabbitmq-anomaly-detection.local
```

## Authentication

All API endpoints require authentication using JWT tokens. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Obtaining a Token

```bash
curl -X POST /api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "your-password"}'
```

## API Endpoints

### Health and Status

#### GET /api/v1/health
Returns the overall system health status.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z",
  "services": {
    "data-collection": "healthy",
    "ml-services": "healthy",
    "decision-engine": "healthy",
    "action-executor": "healthy"
  },
  "version": "1.0.0"
}
```

### Metrics Endpoints

#### GET /api/v1/metrics
Retrieve current cluster metrics.

**Query Parameters:**
- `node_id` (optional): Filter by specific RabbitMQ node
- `metric_type` (optional): Filter by metric type
- `start_time` (optional): Start time for time range (ISO 8601)
- `end_time` (optional): End time for time range (ISO 8601)
- `limit` (optional): Maximum number of results (default: 100)

**Response:**
```json
{
  "metrics": [
    {
      "timestamp": "2024-01-15T10:30:00Z",
      "node_id": "rabbit@node1",
      "metric_type": "queue_depth",
      "queue_name": "orders.processing",
      "value": 1250,
      "tags": {
        "cluster": "production",
        "environment": "prod"
      }
    }
  ],
  "total_count": 1,
  "has_more": false
}
```

#### GET /api/v1/metrics/summary
Get aggregated metrics summary for the cluster.

**Response:**
```json
{
  "cluster_summary": {
    "total_nodes": 3,
    "healthy_nodes": 3,
    "total_queues": 25,
    "total_messages": 15420,
    "memory_usage_mb": 2048,
    "disk_usage_gb": 12.5
  },
  "node_summaries": [
    {
      "node_id": "rabbit@node1",
      "status": "running",
      "queue_count": 8,
      "message_count": 5140,
      "memory_usage_mb": 682,
      "cpu_usage_percent": 15.2
    }
  ]
}
```

### Anomaly Endpoints

#### GET /api/v1/anomalies
Retrieve detected anomalies.

**Query Parameters:**
- `severity` (optional): Filter by severity (low, medium, high, critical)
- `status` (optional): Filter by status (active, resolved, acknowledged)
- `start_time` (optional): Start time for time range
- `end_time` (optional): End time for time range
- `limit` (optional): Maximum number of results

**Response:**
```json
{
  "anomalies": [
    {
      "id": "anom_20240115_103045_001",
      "timestamp": "2024-01-15T10:30:45Z",
      "anomaly_type": "queue_depth_spike",
      "severity": "high",
      "status": "active",
      "confidence_score": 0.92,
      "affected_components": ["rabbit@node1", "orders.processing"],
      "description": "Queue depth exceeded normal range by 300%",
      "metrics": {
        "current_value": 5000,
        "expected_range": [800, 1500],
        "deviation_score": 3.2
      }
    }
  ],
  "total_count": 1,
  "has_more": false
}
```

#### GET /api/v1/anomalies/{anomaly_id}
Get detailed information about a specific anomaly.

#### POST /api/v1/anomalies/{anomaly_id}/acknowledge
Acknowledge an anomaly to prevent further alerting.

**Request Body:**
```json
{
  "acknowledged_by": "admin@company.com",
  "notes": "Investigating root cause"
}
```

### Action Endpoints

#### GET /api/v1/actions
Retrieve executed actions history.

**Query Parameters:**
- `action_type` (optional): Filter by action type
- `status` (optional): Filter by status (pending, running, completed, failed)
- `start_time` (optional): Start time for time range
- `end_time` (optional): End time for time range

**Response:**
```json
{
  "actions": [
    {
      "action_id": "act_20240115_103100_001",
      "timestamp": "2024-01-15T10:31:00Z",
      "action_type": "queue_rebalance",
      "status": "completed",
      "trigger_anomaly_id": "anom_20240115_103045_001",
      "target_components": ["orders.processing"],
      "execution_time_ms": 2340,
      "outcome": {
        "success": true,
        "metrics_improvement": {
          "queue_depth_reduction": 70,
          "response_time_improvement": 15
        }
      }
    }
  ]
}
```

#### POST /api/v1/actions/execute
Manually trigger an action.

**Request Body:**
```json
{
  "action_type": "node_restart",
  "target_components": ["rabbit@node2"],
  "parameters": {
    "graceful_shutdown": true,
    "drain_timeout_seconds": 300
  },
  "reason": "Manual maintenance"
}
```

#### GET /api/v1/actions/{action_id}
Get detailed information about a specific action.

#### POST /api/v1/actions/{action_id}/cancel
Cancel a pending or running action.

### Prediction Endpoints

#### GET /api/v1/predictions
Get failure predictions for the cluster.

**Response:**
```json
{
  "predictions": [
    {
      "prediction_id": "pred_20240115_103000_001",
      "timestamp": "2024-01-15T10:30:00Z",
      "prediction_type": "node_failure",
      "target_component": "rabbit@node3",
      "confidence_score": 0.78,
      "time_to_failure_hours": 2.5,
      "risk_factors": [
        "increasing_memory_usage",
        "disk_space_low",
        "connection_errors_rising"
      ],
      "recommended_actions": [
        "schedule_maintenance_restart",
        "increase_disk_space",
        "monitor_connection_pool"
      ]
    }
  ]
}
```

### Configuration Endpoints

#### GET /api/v1/config/rules
Get current decision engine rules.

#### PUT /api/v1/config/rules
Update decision engine rules.

#### GET /api/v1/config/thresholds
Get anomaly detection thresholds.

#### PUT /api/v1/config/thresholds
Update anomaly detection thresholds.

## Error Handling

All API endpoints return consistent error responses:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid parameter value",
    "details": {
      "field": "start_time",
      "reason": "Invalid ISO 8601 format"
    },
    "request_id": "req_20240115_103045_001"
  }
}
```

### Common Error Codes

- `AUTHENTICATION_REQUIRED` (401): Missing or invalid authentication token
- `AUTHORIZATION_DENIED` (403): Insufficient permissions
- `RESOURCE_NOT_FOUND` (404): Requested resource does not exist
- `VALIDATION_ERROR` (400): Invalid request parameters
- `RATE_LIMIT_EXCEEDED` (429): Too many requests
- `INTERNAL_ERROR` (500): Server error

## Rate Limiting

API requests are rate-limited to prevent abuse:
- 1000 requests per hour per authenticated user
- 100 requests per minute per IP address

Rate limit headers are included in responses:
```
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1642248600
```

## Webhooks

The system supports webhooks for real-time notifications:

### Webhook Events

- `anomaly.detected`: New anomaly detected
- `anomaly.resolved`: Anomaly resolved
- `action.started`: Automated action started
- `action.completed`: Automated action completed
- `prediction.generated`: New failure prediction

### Webhook Configuration

```bash
curl -X POST /api/v1/webhooks \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://your-app.com/webhooks/anomaly-detection",
    "events": ["anomaly.detected", "action.completed"],
    "secret": "your-webhook-secret"
  }'
```

## SDKs and Libraries

### Python SDK

```python
from rabbitmq_anomaly_client import AnomalyDetectionClient

client = AnomalyDetectionClient(
    base_url="https://api.rabbitmq-anomaly-detection.local",
    token="your-jwt-token"
)

# Get current anomalies
anomalies = client.get_anomalies(severity="high")

# Execute manual action
action = client.execute_action(
    action_type="queue_rebalance",
    target_components=["orders.processing"]
)
```

### Go SDK

```go
import "github.com/company/rabbitmq-anomaly-client-go"

client := anomaly.NewClient("https://api.rabbitmq-anomaly-detection.local", "your-jwt-token")

anomalies, err := client.GetAnomalies(&anomaly.GetAnomaliesOptions{
    Severity: "high",
})
```

## Examples

### Monitoring Integration

```bash
# Get cluster health for monitoring
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/health

# Get active critical anomalies
curl -H "Authorization: Bearer $TOKEN" \
  "https://api.rabbitmq-anomaly-detection.local/api/v1/anomalies?severity=critical&status=active"
```

### Automation Scripts

```python
#!/usr/bin/env python3
import requests
import time

def check_cluster_health():
    response = requests.get(
        "https://api.rabbitmq-anomaly-detection.local/api/v1/health",
        headers={"Authorization": f"Bearer {token}"}
    )
    
    if response.status_code == 200:
        health = response.json()
        if health["status"] != "healthy":
            send_alert(f"Cluster health degraded: {health}")
    
if __name__ == "__main__":
    while True:
        check_cluster_health()
        time.sleep(60)
```