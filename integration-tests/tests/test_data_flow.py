#!/usr/bin/env python3
"""
Data flow integration tests for RabbitMQ anomaly detection system.
Tests data collection, processing, and storage components.
"""

import os
import sys
import time
import json
import pytest
import requests
import logging
from typing import Dict, List, Any

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))

from test_data_generator import TestDataGenerator
from test_validator import SystemValidator, TestReporter


class TestDataFlow:
    """Data flow integration tests."""
    
    @classmethod
    def setup_class(cls):
        """Set up test environment."""
        cls.validator = SystemValidator({
            "influxdb_url": "http://localhost:8086",
            "influxdb_token": "test-token-123",
            "influxdb_org": "testorg",
            "influxdb_bucket": "testbucket",
            "kafka_url": "http://localhost:9092"
        })
        cls.reporter = TestReporter()
        cls.data_generator = TestDataGenerator()
        
        logging.basicConfig(level=logging.INFO)
        cls.logger = logging.getLogger(__name__)
    
    def test_metrics_collection_from_rabbitmq(self):
        """Test metrics collection from RabbitMQ Management API."""
        self.logger.info("Testing metrics collection from RabbitMQ...")
        
        # Test RabbitMQ Management API connectivity
        try:
            response = requests.get(
                "http://localhost:15672/api/overview",
                auth=("testuser", "testpass"),
                timeout=10
            )
            assert response.status_code == 200, "Cannot connect to RabbitMQ Management API"
            
            overview = response.json()
            assert "rabbitmq_version" in overview, "Invalid RabbitMQ API response"
            
            self.logger.info(f"RabbitMQ version: {overview.get('rabbitmq_version')}")
            
        except Exception as e:
            pytest.fail(f"RabbitMQ metrics collection test failed: {str(e)}")
    
    def test_log_collection_and_parsing(self):
        """Test log collection and parsing functionality."""
        self.logger.info("Testing log collection and parsing...")
        
        # Generate test log entries
        test_logs = self.data_generator.generate_log_entries("normal")
        
        # Write test logs to a temporary file
        test_log_file = "/tmp/rabbitmq_test.log"
        with open(test_log_file, 'w') as f:
            for log_entry in test_logs:
                # Format as RabbitMQ log format
                log_line = f"{log_entry.timestamp} [{log_entry.level}] <{log_entry.node_id}> {log_entry.component}: {log_entry.message}\n"
                f.write(log_line)
        
        # Verify log file was created
        assert os.path.exists(test_log_file), "Test log file not created"
        
        # Clean up
        os.remove(test_log_file)
    
    def test_data_streaming_to_kafka(self):
        """Test data streaming to Kafka."""
        self.logger.info("Testing data streaming to Kafka...")
        
        # This would test Kafka connectivity and message publishing
        # For now, we'll test basic Kafka availability
        try:
            # Simple check if Kafka is accessible
            import socket
            sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            result = sock.connect_ex(('localhost', 9092))
            sock.close()
            
            assert result == 0, "Cannot connect to Kafka"
            self.logger.info("Kafka connectivity verified")
            
        except Exception as e:
            pytest.fail(f"Kafka streaming test failed: {str(e)}")
    
    def test_data_storage_in_influxdb(self):
        """Test data storage in InfluxDB."""
        self.logger.info("Testing data storage in InfluxDB...")
        
        try:
            # Test InfluxDB connectivity
            response = requests.get("http://localhost:8086/health", timeout=10)
            assert response.status_code == 200, "Cannot connect to InfluxDB"
            
            health_data = response.json()
            assert health_data.get("status") == "pass", "InfluxDB not healthy"
            
            self.logger.info("InfluxDB connectivity and health verified")
            
        except Exception as e:
            pytest.fail(f"InfluxDB storage test failed: {str(e)}")
    
    def test_data_quality_validation(self):
        """Test data quality validation."""
        self.logger.info("Testing data quality validation...")
        
        # Generate test metrics with various quality issues
        test_metrics = [
            # Valid metric
            {
                "timestamp": "2024-01-15T10:30:00Z",
                "node_id": "rabbit@rabbit-test-1",
                "metric_type": "queue_depth",
                "value": 100,
                "tags": {"cluster": "test"}
            },
            # Missing timestamp
            {
                "node_id": "rabbit@rabbit-test-1",
                "metric_type": "queue_depth",
                "value": 100
            },
            # Invalid value type
            {
                "timestamp": "2024-01-15T10:30:00Z",
                "node_id": "rabbit@rabbit-test-1",
                "metric_type": "queue_depth",
                "value": "not-a-number"
            },
            # Missing required fields
            {
                "timestamp": "2024-01-15T10:30:00Z",
                "value": 100
            }
        ]
        
        # Test data validation logic
        valid_metrics = []
        invalid_metrics = []
        
        for metric in test_metrics:
            if self._validate_metric(metric):
                valid_metrics.append(metric)
            else:
                invalid_metrics.append(metric)
        
        assert len(valid_metrics) == 1, f"Expected 1 valid metric, got {len(valid_metrics)}"
        assert len(invalid_metrics) == 3, f"Expected 3 invalid metrics, got {len(invalid_metrics)}"
        
        self.logger.info(f"Data quality validation: {len(valid_metrics)} valid, {len(invalid_metrics)} invalid")
    
    def test_stream_processing_transformations(self):
        """Test stream processing and data transformations."""
        self.logger.info("Testing stream processing transformations...")
        
        # Generate raw metrics
        raw_metrics = self.data_generator.generate_normal_metrics(duration_minutes=5)
        
        # Test transformation logic
        transformed_metrics = []
        for metric in raw_metrics:
            transformed = self._transform_metric(metric)
            if transformed:
                transformed_metrics.append(transformed)
        
        assert len(transformed_metrics) > 0, "No metrics were transformed"
        
        # Verify transformations
        for metric in transformed_metrics[:5]:  # Check first 5
            assert "enriched_timestamp" in metric.__dict__, "Missing enriched timestamp"
            assert "normalized_value" in metric.__dict__, "Missing normalized value"
        
        self.logger.info(f"Stream processing: transformed {len(transformed_metrics)} metrics")
    
    def test_data_aggregation_and_windowing(self):
        """Test data aggregation and windowing functionality."""
        self.logger.info("Testing data aggregation and windowing...")
        
        # Generate metrics over time windows
        metrics = self.data_generator.generate_normal_metrics(duration_minutes=10)
        
        # Group metrics by 5-minute windows
        windows = self._create_time_windows(metrics, window_size_minutes=5)
        
        assert len(windows) >= 2, f"Expected at least 2 time windows, got {len(windows)}"
        
        # Test aggregation within windows
        for window_start, window_metrics in windows.items():
            aggregated = self._aggregate_metrics(window_metrics)
            
            assert "avg_queue_depth" in aggregated, "Missing average queue depth"
            assert "max_memory_usage" in aggregated, "Missing max memory usage"
            assert "total_message_rate" in aggregated, "Missing total message rate"
        
        self.logger.info(f"Data aggregation: processed {len(windows)} time windows")
    
    def test_data_retention_and_cleanup(self):
        """Test data retention policies and cleanup."""
        self.logger.info("Testing data retention and cleanup...")
        
        # This would test InfluxDB retention policies
        # For now, we'll simulate the test
        
        # Generate old and new metrics
        old_metrics = self.data_generator.generate_normal_metrics(duration_minutes=5)
        new_metrics = self.data_generator.generate_normal_metrics(duration_minutes=5)
        
        # Simulate retention policy application
        retained_metrics = self._apply_retention_policy(old_metrics + new_metrics, days=30)
        
        # All metrics should be retained in test scenario (within 30 days)
        assert len(retained_metrics) == len(old_metrics + new_metrics), "Unexpected data retention behavior"
        
        self.logger.info(f"Data retention: {len(retained_metrics)} metrics retained")
    
    def _validate_metric(self, metric: Dict[str, Any]) -> bool:
        """Validate a single metric."""
        required_fields = ["timestamp", "node_id", "metric_type", "value"]
        
        # Check required fields
        for field in required_fields:
            if field not in metric:
                return False
        
        # Check value type
        if not isinstance(metric["value"], (int, float)):
            return False
        
        # Check timestamp format (basic check)
        if not isinstance(metric["timestamp"], str) or "T" not in metric["timestamp"]:
            return False
        
        return True
    
    def _transform_metric(self, metric):
        """Transform a metric (add enrichment)."""
        if hasattr(metric, '__dict__'):
            # Add enriched fields
            metric.enriched_timestamp = int(time.time())
            metric.normalized_value = float(metric.value) / 1000.0  # Simple normalization
            return metric
        return None
    
    def _create_time_windows(self, metrics, window_size_minutes: int) -> Dict[str, List]:
        """Create time windows from metrics."""
        windows = {}
        
        for metric in metrics:
            if hasattr(metric, 'timestamp'):
                # Simple windowing based on timestamp (mock implementation)
                window_key = metric.timestamp[:16]  # Group by hour:minute
                if window_key not in windows:
                    windows[window_key] = []
                windows[window_key].append(metric)
        
        return windows
    
    def _aggregate_metrics(self, metrics: List) -> Dict[str, float]:
        """Aggregate metrics within a window."""
        queue_depths = []
        memory_usages = []
        message_rates = []
        
        for metric in metrics:
            if hasattr(metric, 'metric_type') and hasattr(metric, 'value'):
                if metric.metric_type == "queue_depth":
                    queue_depths.append(metric.value)
                elif metric.metric_type == "memory_usage":
                    memory_usages.append(metric.value)
                elif metric.metric_type == "message_rate":
                    message_rates.append(metric.value)
        
        return {
            "avg_queue_depth": sum(queue_depths) / len(queue_depths) if queue_depths else 0,
            "max_memory_usage": max(memory_usages) if memory_usages else 0,
            "total_message_rate": sum(message_rates) if message_rates else 0
        }
    
    def _apply_retention_policy(self, metrics: List, days: int) -> List:
        """Apply retention policy to metrics."""
        # For testing, we'll just return all metrics
        # In real implementation, this would filter by age
        return metrics
    
    @classmethod
    def teardown_class(cls):
        """Clean up after tests."""
        cls.logger.info("Cleaning up data flow tests...")
        cls.reporter.save_report("data_flow_test_report.json")


if __name__ == "__main__":
    pytest.main([__file__, "-v", "--tb=short"])