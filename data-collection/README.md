# Data Collection Service

The Data Collection Service is responsible for collecting metrics from RabbitMQ clusters using the Management API. It implements the metrics collection foundation for the RabbitMQ Anomaly Detection system.

## Features

- **Real-time Metrics Collection**: Collects node, queue, and cluster-level metrics from RabbitMQ Management API
- **Log File Monitoring**: Monitors RabbitMQ log files with inotify integration and intelligent parsing
- **Data Streaming**: Streams collected metrics and logs to Kafka for downstream processing
- **Configurable Collection Intervals**: Supports customizable collection frequencies (default: 15 seconds)
- **In-memory Buffering**: Maintains configurable buffers for recent metrics and logs
- **Health Monitoring**: Provides health check endpoints for monitoring service status
- **RESTful API**: Exposes HTTP endpoints for data retrieval and service control

## Architecture

The service consists of several key components:

- **RabbitMQ Management Client**: Handles communication with RabbitMQ Management API
- **Metrics Collector**: Implements the collection logic and data processing
- **HTTP Server**: Provides REST API endpoints for external access
- **Configuration Management**: Handles environment-based configuration

## Configuration

The service can be configured using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `RABBITMQ_MANAGEMENT_URL` | `http://localhost:15672` | RabbitMQ Management API URL |
| `RABBITMQ_USERNAME` | `guest` | RabbitMQ username |
| `RABBITMQ_PASSWORD` | `guest` | RabbitMQ password |
| `COLLECTION_INTERVAL` | `15s` | Metrics collection interval |
| `BUFFER_SIZE` | `1000` | Maximum number of metrics to buffer |
| `CLUSTER_NAME` | `rabbitmq-cluster` | Cluster name for tagging |
| `ENVIRONMENT` | `development` | Environment name for tagging |
| `REGION` | `us-east-1` | Region name for tagging |
| `LOG_PATHS` | `/var/log/rabbitmq` | Comma-separated list of log paths to monitor |
| `LOG_BUFFER_SIZE` | `1000` | Maximum number of log entries to buffer |
| `KAFKA_BROKERS` | `localhost:9092` | Comma-separated list of Kafka brokers |
| `KAFKA_METRICS_TOPIC` | `rabbitmq.metrics` | Kafka topic for metrics |
| `KAFKA_LOGS_TOPIC` | `rabbitmq.logs` | Kafka topic for logs |
| `KAFKA_CLIENT_ID` | `rabbitmq-data-collection` | Kafka client ID |
| `KAFKA_BATCH_SIZE` | `100` | Kafka producer batch size |
| `KAFKA_BATCH_TIMEOUT` | `1s` | Kafka producer batch timeout |
| `KAFKA_RETRY_ATTEMPTS` | `3` | Number of retry attempts for Kafka operations |
| `STREAM_INTERVAL` | `30s` | Interval for streaming data to Kafka |
| `STREAM_BATCH_SIZE` | `50` | Batch size for streaming operations |

## API Endpoints

### Health Check
```
GET /health
```
Returns the health status of the service and metrics collector.

### Get Metrics
```
GET /metrics?node_id=<node>&start_time=<unix_timestamp>&end_time=<unix_timestamp>
```
Retrieves collected metrics within the specified time range.

Parameters:
- `node_id` (optional): Filter metrics by node ID
- `start_time` (optional): Start time as Unix timestamp (default: 1 hour ago)
- `end_time` (optional): End time as Unix timestamp (default: now)

### Get Logs
```
GET /logs?node_id=<node>&start_time=<unix_timestamp>&end_time=<unix_timestamp>
```
Retrieves collected logs within the specified time range.

Parameters:
- `node_id` (optional): Filter logs by node ID
- `start_time` (optional): Start time as Unix timestamp (default: 1 hour ago)
- `end_time` (optional): End time as Unix timestamp (default: now)

### Start Collection
```
POST /start
```
Manually start metrics collection (collection starts automatically on service startup).

### Stop Collection
```
POST /stop
```
Stop metrics collection.

## Collected Metrics

### Node Metrics
- Memory usage and limits
- Disk space and alarms
- File descriptor usage
- Socket usage
- Process queue length
- Uptime

### Queue Metrics
- Message counts (total, ready, unacknowledged)
- Consumer counts and utilization
- Memory usage
- Message rates (publish, deliver, ack)

### Cluster Metrics
- Total messages across all queues
- Total consumers, queues, exchanges
- Total connections and channels
- Cluster-wide message rates

## Running the Service

### Using Docker
```bash
docker build -t data-collection .
docker run -p 8080:8080 \
  -e RABBITMQ_MANAGEMENT_URL=http://rabbitmq:15672 \
  -e RABBITMQ_USERNAME=admin \
  -e RABBITMQ_PASSWORD=password \
  data-collection
```

### Using Go
```bash
go run main.go
```

## Testing

### Unit Tests
```bash
go test ./internal/rabbitmq -v
go test ./internal/collector -v
```

### Integration Tests
Integration tests require a running RabbitMQ instance:

```bash
# Start RabbitMQ with management plugin
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:3-management

# Run integration tests
go test ./internal/collector -tags=integration -v
```

## Monitoring

The service provides several monitoring capabilities:

1. **Health Endpoint**: Monitor service and RabbitMQ connectivity
2. **Metrics Buffer**: Track collection performance and data availability
3. **Error Logging**: Detailed logging of collection errors and API failures
4. **Graceful Shutdown**: Proper cleanup on service termination

## Error Handling

The service implements robust error handling:

- **API Failures**: Continues collection even if some API calls fail
- **Network Issues**: Implements retry logic with exponential backoff
- **Data Validation**: Validates collected data before buffering
- **Resource Management**: Prevents memory leaks with bounded buffers

## Development

### Project Structure
```
data-collection/
├── main.go                           # Service entry point
├── internal/
│   ├── rabbitmq/
│   │   ├── client.go                 # RabbitMQ Management API client
│   │   └── client_test.go            # Client unit tests
│   └── collector/
│       ├── metrics.go                # Metrics collector implementation
│       ├── metrics_test.go           # Collector unit tests
│       └── integration_test.go       # Integration tests
├── Dockerfile                        # Container build configuration
└── README.md                         # This file
```

### Adding New Metrics

To add new metrics:

1. Update the RabbitMQ client to fetch additional data from the Management API
2. Modify the collector to process and format the new metrics
3. Add corresponding unit tests
4. Update this documentation

## Requirements Compliance

This implementation satisfies the following requirements:

- **Requirement 1.1**: Continuously collects metrics from all RabbitMQ cluster nodes
- **Requirement 1.3**: Stores metrics in time-series format for analysis
- **Requirement 1.5**: Maintains collection continuity with less than 1% data loss through robust error handling and buffering