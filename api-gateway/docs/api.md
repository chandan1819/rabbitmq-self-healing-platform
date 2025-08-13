# RabbitMQ Anomaly Detection API Documentation

## Overview

The API Gateway provides a RESTful interface for the RabbitMQ Anomaly Detection and Self-Healing System. It offers endpoints for authentication, metrics retrieval, anomaly monitoring, and action management.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

### Login

**POST** `/auth/login`

Authenticate user and receive JWT token.

**Request Body:**
```json
{
  "username": "admin",
  "password": "admin123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-16T10:30:00Z",
    "user": {
      "id": "user_001",
      "username": "admin",
      "email": "admin@example.com",
      "roles": ["admin"]
    }
  },
  "message": "Login successful"
}
```

### Default Users

- **admin** / admin123 (roles: admin)
- **operator** / operator123 (roles: operator)
- **viewer** / viewer123 (roles: viewer)

## Metrics Endpoints

### Get Metrics

**GET** `/metrics`

Retrieve time-series metrics data with optional filtering.

**Query Parameters:**
- `node_id` (string): Filter by node ID
- `metric_type` (string): Filter by metric type
- `queue_name` (string): Filter by queue name
- `start_time` (string): Start time (RFC3339 format)
- `end_time` (string): End time (RFC3339 format)
- `page` (int): Page number (default: 1)
- `page_size` (int): Page size (default: 100, max: 1000)

**Example Request:**
```
GET /api/v1/metrics?node_id=rabbit@node1&metric_type=queue_depth&page=1&page_size=50
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "timestamp": "2024-01-15T10:30:00Z",
      "node_id": "rabbit@node1",
      "metric_type": "queue_depth",
      "queue_name": "orders.processing",
      "value": 1250,
      "tags": {
        "cluster": "production",
        "environment": "prod",
        "region": "us-east-1"
      }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 50,
    "total": 150,
    "total_pages": 3
  }
}
```

### Get Cluster Health

**GET** `/cluster/health`

Retrieve current cluster health status and metrics.

**Response:**
```json
{
  "success": true,
  "data": {
    "timestamp": "2024-01-15T10:30:00Z",
    "overall_status": "healthy",
    "node_statuses": {
      "rabbit@node1": "healthy",
      "rabbit@node2": "healthy",
      "rabbit@node3": "warning"
    },
    "active_anomalies": 2,
    "recent_actions": 5,
    "metrics": {
      "total_queues": 45,
      "total_connections": 128,
      "total_messages": 15420,
      "memory_usage": 67.5,
      "disk_usage": 23.8
    }
  }
}
```

## Anomalies Endpoints

### Get Anomalies

**GET** `/anomalies`

Retrieve detected anomalies with optional filtering.

**Query Parameters:**
- `severity` (string): Filter by severity (low, medium, high, critical)
- `anomaly_type` (string): Filter by anomaly type
- `node_id` (string): Filter by affected node ID
- `start_time` (string): Start time (RFC3339 format)
- `end_time` (string): End time (RFC3339 format)
- `page` (int): Page number (default: 1)
- `page_size` (int): Page size (default: 50, max: 500)

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "anom_20240115_103045_001",
      "timestamp": "2024-01-15T10:30:45Z",
      "anomaly_type": "queue_depth_spike",
      "severity": "high",
      "confidence_score": 0.92,
      "affected_components": ["rabbit@node1", "orders.processing"],
      "metrics": {
        "current_value": 5000,
        "expected_range": [800, 1500],
        "deviation_score": 3.2
      },
      "context": {
        "related_events": ["connection_spike", "memory_pressure"],
        "time_window": "5m"
      }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 50,
    "total": 25,
    "total_pages": 1
  }
}
```

### Get Anomaly by ID

**GET** `/anomalies/{id}`

Retrieve detailed information about a specific anomaly.

### Get Anomaly Statistics

**GET** `/anomalies/stats`

Retrieve statistics about anomalies over time.

**Query Parameters:**
- `period` (string): Time period (1h, 24h, 7d, 30d) - default: 24h

**Response:**
```json
{
  "success": true,
  "data": {
    "total_anomalies": 45,
    "by_severity": {
      "low": 15,
      "medium": 18,
      "high": 10,
      "critical": 2
    },
    "by_type": {
      "queue_depth_spike": 12,
      "memory_pressure": 8,
      "connection_surge": 15,
      "message_rate_drop": 10
    },
    "resolution_rate": 0.87,
    "avg_detection_time": "2.3m",
    "period": "24h"
  }
}
```

## Actions Endpoints

### Get Actions

**GET** `/actions`

Retrieve executed actions with optional filtering.

**Query Parameters:**
- `action_type` (string): Filter by action type
- `status` (string): Filter by status (pending, running, completed, failed)
- `node_id` (string): Filter by target node ID
- `start_time` (string): Start time (RFC3339 format)
- `end_time` (string): End time (RFC3339 format)
- `page` (int): Page number (default: 1)
- `page_size` (int): Page size (default: 50, max: 500)

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "action_id": "act_20240115_103100_001",
      "timestamp": "2024-01-15T10:31:00Z",
      "action_type": "queue_rebalance",
      "trigger_anomaly_id": "anom_20240115_103045_001",
      "target_components": ["orders.processing"],
      "parameters": {
        "source_node": "rabbit@node1",
        "target_nodes": ["rabbit@node2", "rabbit@node3"],
        "rebalance_percentage": 60
      },
      "status": "completed",
      "execution_time_ms": 2340,
      "outcome": {
        "success": true,
        "metrics_improvement": {
          "queue_depth_reduction": 70,
          "response_time_improvement": 15
        }
      }
    }
  ],
  "pagination": {
    "page": 1,
    "page_size": 50,
    "total": 12,
    "total_pages": 1
  }
}
```

### Trigger Action

**POST** `/actions/trigger`

Manually trigger a remediation action. Requires `operator` or `admin` role.

**Request Body:**
```json
{
  "action_type": "queue_rebalance",
  "trigger_anomaly_id": "anom_20240115_103045_001",
  "target_components": ["orders.processing"],
  "parameters": {
    "source_node": "rabbit@node1",
    "target_nodes": ["rabbit@node2", "rabbit@node3"],
    "rebalance_percentage": 60
  },
  "reason": "Manual intervention due to persistent queue imbalance"
}
```

**Valid Action Types:**
- `node_restart`: Restart a RabbitMQ node
- `queue_rebalance`: Rebalance queues across nodes
- `partition_heal`: Heal network partitions
- `scale_resources`: Scale node resources

**Response:**
```json
{
  "success": true,
  "data": {
    "action_id": "act_20240115_103100_002",
    "timestamp": "2024-01-15T10:31:00Z",
    "action_type": "queue_rebalance",
    "status": "pending"
  },
  "message": "Action queued for execution"
}
```

### Get Action Statistics

**GET** `/actions/stats`

Retrieve statistics about executed actions.

**Query Parameters:**
- `period` (string): Time period (1h, 24h, 7d, 30d) - default: 24h

## Error Responses

All endpoints return errors in a consistent format:

```json
{
  "success": false,
  "error": "Error message describing what went wrong"
}
```

### Common HTTP Status Codes

- **200 OK**: Request successful
- **202 Accepted**: Action queued for execution
- **400 Bad Request**: Invalid request parameters
- **401 Unauthorized**: Authentication required or invalid token
- **403 Forbidden**: Insufficient permissions
- **404 Not Found**: Resource not found
- **500 Internal Server Error**: Server error

## Rate Limiting

The API implements rate limiting to prevent abuse:
- 100 requests per minute per IP address
- 1000 requests per hour per authenticated user

## CORS

The API supports Cross-Origin Resource Sharing (CORS) for web applications:
- Allowed origins: All (`*`)
- Allowed methods: GET, POST, PUT, DELETE, OPTIONS
- Allowed headers: Origin, Content-Type, Authorization

## Health Check

**GET** `/health`

Check API gateway health status (no authentication required).

**Response:**
```json
{
  "status": "healthy",
  "service": "api-gateway",
  "version": "1.0.0"
}
```