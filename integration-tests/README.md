# Integration Testing Framework

This directory contains the comprehensive integration testing framework for the RabbitMQ Anomaly Detection and Self-Healing System.

## Overview

The integration testing framework provides:

- **End-to-end testing** with Docker Compose test environment
- **Test data generation** utilities for various scenarios
- **System validation** and behavior verification
- **Comprehensive reporting** of test results

## Structure

```
integration-tests/
├── docker-compose.test.yml     # Test environment configuration
├── run_integration_tests.py    # Main test runner
├── requirements.txt            # Python dependencies
├── utils/                      # Test utilities
│   ├── test_data_generator.py  # Generates test data
│   └── test_validator.py       # Validates system behavior
├── tests/                      # Test suites
│   ├── test_end_to_end.py      # End-to-end integration tests
│   └── test_data_flow.py       # Data flow tests
└── test-data/                  # Test configuration and data
    └── rabbitmq-config/        # RabbitMQ test configuration
```

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Python 3.8+
- Required Python packages (install with `pip install -r requirements.txt`)

### Running Tests

1. **Run all integration tests:**
   ```bash
   python3 run_integration_tests.py
   ```

2. **Run specific test suite:**
   ```bash
   python3 run_integration_tests.py --test-suite test_end_to_end.py
   ```

3. **Setup environment only (for debugging):**
   ```bash
   python3 run_integration_tests.py --setup-only
   ```

4. **Cleanup environment:**
   ```bash
   python3 run_integration_tests.py --cleanup-only
   ```

### Test Environment

The test environment includes:

- **RabbitMQ Cluster**: 2-node test cluster
- **InfluxDB**: Time-series database for metrics
- **Kafka**: Message streaming platform
- **Microservices**: All system components in test mode

## Test Scenarios

### End-to-End Tests (`test_end_to_end.py`)

1. **System Health Checks**: Validates all services are running
2. **Normal Data Flow**: Tests standard operation
3. **Queue Depth Spike**: Tests anomaly detection and remediation
4. **Memory Pressure**: Tests memory-related anomaly handling
5. **Connection Storm**: Tests connection-related anomaly handling
6. **Multiple Concurrent Anomalies**: Tests handling of simultaneous issues
7. **System Recovery**: Tests recovery after failures
8. **Data Quality Validation**: Tests handling of invalid data

### Data Flow Tests (`test_data_flow.py`)

1. **Metrics Collection**: Tests RabbitMQ metrics collection
2. **Log Collection**: Tests log parsing and processing
3. **Data Streaming**: Tests Kafka integration
4. **Data Storage**: Tests InfluxDB integration
5. **Data Quality**: Tests validation and error handling
6. **Stream Processing**: Tests data transformations
7. **Data Aggregation**: Tests windowing and aggregation
8. **Data Retention**: Tests retention policies

## Test Data Generation

The `test_data_generator.py` utility creates realistic test data:

### Normal Metrics
- Queue depths with normal distribution
- Message rates with realistic patterns
- Memory and connection metrics
- Node-level operational metrics

### Anomaly Scenarios
- **Queue Depth Spike**: Sudden increase in queue sizes
- **Memory Pressure**: Gradual memory consumption increase
- **Connection Storm**: Rapid connection count increase

### Log Entries
- Normal operational logs
- Error and warning scenarios
- Component-specific log patterns

## Validation Framework

The `test_validator.py` provides comprehensive validation:

### Service Health Validation
- HTTP health check endpoints
- Service availability verification
- Dependency connectivity checks

### Data Flow Validation
- Metrics collection verification
- Data processing pipeline checks
- Storage and retrieval validation

### End-to-End Validation
- Complete workflow verification
- Anomaly detection validation
- Action execution verification

## Configuration

### Test Configuration

Create a `test_config.json` file to customize test behavior:

```json
{
  "services": ["rabbitmq-test-1", "rabbitmq-test-2", "influxdb-test"],
  "health_check_timeout": 300,
  "test_timeout": 1800,
  "generate_test_data": true,
  "cleanup_on_failure": true
}
```

### Environment Variables

- `RABBITMQ_URL`: RabbitMQ connection URL
- `INFLUXDB_URL`: InfluxDB connection URL
- `KAFKA_BROKERS`: Kafka broker addresses
- `LOG_LEVEL`: Logging level (DEBUG, INFO, WARN, ERROR)

## Reporting

### Test Reports

The framework generates multiple report formats:

1. **JUnit XML**: `test_results.xml` for CI/CD integration
2. **JSON Reports**: Detailed test results in JSON format
3. **Comprehensive Report**: `comprehensive_test_report.json` with all results

### Report Contents

- Test execution summary
- Individual test results
- Performance metrics
- Error details and stack traces
- System configuration information

## Troubleshooting

### Common Issues

1. **Docker Compose Startup Failures**
   - Check Docker daemon is running
   - Verify port availability (5672, 15672, 8086, 9092)
   - Check system resources (memory, disk space)

2. **Service Health Check Timeouts**
   - Increase `health_check_timeout` in configuration
   - Check service logs: `docker-compose -f docker-compose.test.yml logs [service]`
   - Verify network connectivity between containers

3. **Test Data Generation Failures**
   - Check Python dependencies are installed
   - Verify write permissions in test-data directory
   - Check available disk space

4. **Test Execution Failures**
   - Review test logs for specific error messages
   - Check service availability during test execution
   - Verify test data was generated correctly

### Debugging

1. **Keep environment running after tests:**
   ```bash
   python3 run_integration_tests.py --no-cleanup
   ```

2. **Check service logs:**
   ```bash
   docker-compose -f docker-compose.test.yml logs -f [service-name]
   ```

3. **Access service endpoints directly:**
   - RabbitMQ Management: http://localhost:15672
   - InfluxDB: http://localhost:8086
   - Kafka: localhost:9092

4. **Run individual test files:**
   ```bash
   python3 -m pytest tests/test_end_to_end.py -v
   ```

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Integration Tests
on: [push, pull_request]

jobs:
  integration-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - name: Set up Python
        uses: actions/setup-python@v4
        with:
          python-version: '3.9'
      - name: Install dependencies
        run: |
          cd integration-tests
          pip install -r requirements.txt
      - name: Run integration tests
        run: |
          cd integration-tests
          python3 run_integration_tests.py
      - name: Upload test results
        uses: actions/upload-artifact@v3
        if: always()
        with:
          name: test-results
          path: integration-tests/test_results.xml
```

## Contributing

When adding new integration tests:

1. Follow the existing test structure and naming conventions
2. Add appropriate test data generation for new scenarios
3. Include validation logic for new functionality
4. Update this README with new test descriptions
5. Ensure tests are idempotent and can run in any order

## Requirements Coverage

This integration testing framework addresses the following requirements:

- **Requirement 2.4**: Detection accuracy validation with test scenarios
- **Requirement 6.3**: System performance and reliability measurement
- **Requirement 5.3**: Real-time processing latency validation
- **Requirement 6.1**: MTTR improvement measurement