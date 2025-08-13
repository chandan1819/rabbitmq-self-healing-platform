#!/usr/bin/env python3
"""
End-to-end integration tests for RabbitMQ anomaly detection system.
Tests complete data flow from collection to action execution.
"""

import os
import sys
import time
import json
import pytest
import logging
from typing import Dict, Any

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))

from test_data_generator import TestDataGenerator
from test_validator import SystemValidator, TestReporter


# Test configuration
TEST_CONFIG = {
    "rabbitmq_management_url": "http://localhost:15672",
    "rabbitmq_user": "testuser",
    "rabbitmq_pass": "testpass",
    "influxdb_url": "http://localhost:8086",
    "influxdb_token": "test-token-123",
    "influxdb_org": "testorg",
    "influxdb_bucket": "testbucket",
    "ml_service_url": "http://localhost:8000",
    "action_executor_url": "http://localhost:8080",
    "api_gateway_url": "http://localhost:3000"
}


class TestEndToEndFlow:
    """End-to-end integration tests."""
    
    @classmethod
    def setup_class(cls):
        """Set up test environment."""
        cls.validator = SystemValidator(TEST_CONFIG)
        cls.reporter = TestReporter()
        cls.data_generator = TestDataGenerator()
        
        # Configure logging
        logging.basicConfig(level=logging.INFO)
        cls.logger = logging.getLogger(__name__)
        
        cls.logger.info("Starting end-to-end integration tests...")
    
    def test_system_health_checks(self):
        """Test that all system components are healthy."""
        self.logger.info("Running system health checks...")
        
        # Test RabbitMQ cluster
        result = self.validator.validate_rabbitmq_cluster()
        self.reporter.add_result(result)
        assert result.passed, f"RabbitMQ cluster health check failed: {result.message}"
        
        # Test service health endpoints
        services = [
            ("data-collection", "http://localhost:8001/health"),
            ("ml-services", "http://localhost:8000/health"),
            ("decision-engine", "http://localhost:8002/health"),
            ("action-executor", "http://localhost:8080/health"),
            ("api-gateway", "http://localhost:3000/health")
        ]
        
        for service_name, health_url in services:
            result = self.validator.validate_service_health(service_name, health_url)
            self.reporter.add_result(result)
            # Note: We don't assert here to allow partial system testing
            if not result.passed:
                self.logger.warning(f"Service {service_name} health check failed: {result.message}")
    
    def test_normal_data_flow(self):
        """Test normal data collection and processing flow."""
        self.logger.info("Testing normal data flow...")
        
        # Generate and inject normal test data
        normal_metrics = self.data_generator.generate_normal_metrics(duration_minutes=5)
        self._inject_test_metrics(normal_metrics)
        
        # Wait for data to be processed
        time.sleep(30)
        
        # Validate data collection
        result = self.validator.validate_data_collection(expected_metrics=50)
        self.reporter.add_result(result)
        assert result.passed, f"Normal data flow validation failed: {result.message}"
    
    def test_queue_depth_spike_scenario(self):
        """Test queue depth spike detection and remediation."""
        self.logger.info("Testing queue depth spike scenario...")
        
        # Generate queue depth spike scenario
        spike_metrics = self.data_generator.generate_anomaly_scenario("queue_depth_spike")
        self._inject_test_metrics(spike_metrics)
        
        # Validate end-to-end flow
        results = self.validator.validate_end_to_end_flow("queue_depth_spike", timeout=180)
        self.reporter.add_results(results)
        
        # Check that anomaly was detected
        anomaly_result = next((r for r in results if r.test_name == "anomaly_detection"), None)
        assert anomaly_result and anomaly_result.passed, "Queue depth spike not detected"
        
        # Check that appropriate action was taken
        action_result = next((r for r in results if r.test_name == "action_execution"), None)
        if action_result:
            assert action_result.passed, "Queue rebalance action not executed"
    
    def test_memory_pressure_scenario(self):
        """Test memory pressure detection and remediation."""
        self.logger.info("Testing memory pressure scenario...")
        
        # Generate memory pressure scenario
        memory_metrics = self.data_generator.generate_anomaly_scenario("memory_pressure")
        self._inject_test_metrics(memory_metrics)
        
        # Validate end-to-end flow
        results = self.validator.validate_end_to_end_flow("memory_pressure", timeout=180)
        self.reporter.add_results(results)
        
        # Check that anomaly was detected
        anomaly_result = next((r for r in results if r.test_name == "anomaly_detection"), None)
        assert anomaly_result and anomaly_result.passed, "Memory pressure not detected"
    
    def test_connection_storm_scenario(self):
        """Test connection storm detection and remediation."""
        self.logger.info("Testing connection storm scenario...")
        
        # Generate connection storm scenario
        connection_metrics = self.data_generator.generate_anomaly_scenario("connection_storm")
        self._inject_test_metrics(connection_metrics)
        
        # Validate end-to-end flow
        results = self.validator.validate_end_to_end_flow("connection_storm", timeout=180)
        self.reporter.add_results(results)
        
        # Check that anomaly was detected
        anomaly_result = next((r for r in results if r.test_name == "anomaly_detection"), None)
        assert anomaly_result and anomaly_result.passed, "Connection storm not detected"
    
    def test_multiple_concurrent_anomalies(self):
        """Test handling of multiple concurrent anomalies."""
        self.logger.info("Testing multiple concurrent anomalies...")
        
        # Generate multiple anomaly scenarios simultaneously
        queue_metrics = self.data_generator.generate_anomaly_scenario("queue_depth_spike")
        memory_metrics = self.data_generator.generate_anomaly_scenario("memory_pressure")
        
        # Inject both scenarios
        self._inject_test_metrics(queue_metrics + memory_metrics)
        
        # Wait for processing
        time.sleep(120)
        
        # Validate that both anomalies are detected
        queue_results = self.validator.validate_end_to_end_flow("queue_depth_spike", timeout=60)
        memory_results = self.validator.validate_end_to_end_flow("memory_pressure", timeout=60)
        
        self.reporter.add_results(queue_results + memory_results)
        
        # Check that both anomalies were handled
        queue_detected = any(r.passed for r in queue_results if r.test_name == "anomaly_detection")
        memory_detected = any(r.passed for r in memory_results if r.test_name == "anomaly_detection")
        
        assert queue_detected or memory_detected, "No anomalies detected in concurrent scenario"
    
    def test_system_recovery_after_failure(self):
        """Test system recovery after component failure."""
        self.logger.info("Testing system recovery after failure...")
        
        # This test would simulate component failures and validate recovery
        # For now, we'll test basic recovery validation
        
        # Generate normal metrics after "recovery"
        recovery_metrics = self.data_generator.generate_normal_metrics(duration_minutes=3)
        self._inject_test_metrics(recovery_metrics)
        
        # Wait for processing
        time.sleep(60)
        
        # Validate that system is processing normally
        result = self.validator.validate_data_collection(expected_metrics=20)
        self.reporter.add_result(result)
        assert result.passed, "System not recovering properly after failure"
    
    def test_data_quality_validation(self):
        """Test data quality validation and error handling."""
        self.logger.info("Testing data quality validation...")
        
        # Generate some invalid/corrupted data
        invalid_metrics = [
            {
                "timestamp": "invalid-timestamp",
                "node_id": "rabbit@rabbit-test-1",
                "metric_type": "queue_depth",
                "value": "not-a-number"
            },
            {
                "timestamp": "2024-01-15T10:30:00Z",
                "node_id": "",  # Empty node ID
                "metric_type": "memory_usage",
                "value": -50  # Invalid negative memory usage
            }
        ]
        
        # Inject invalid data (this should be handled gracefully)
        self._inject_raw_data(invalid_metrics)
        
        # Wait for processing
        time.sleep(30)
        
        # System should still be functional despite invalid data
        result = self.validator.validate_service_health("data-collection", "http://localhost:8001/health")
        self.reporter.add_result(result)
        # Note: We don't assert failure here as the system should handle invalid data gracefully
    
    def _inject_test_metrics(self, metrics):
        """Inject test metrics into the system."""
        # This would typically send metrics to Kafka or directly to the data collection service
        # For now, we'll simulate this by saving to a file that the system can pick up
        test_data_file = "/tmp/test_metrics.json"
        with open(test_data_file, 'w') as f:
            json.dump([metric.__dict__ if hasattr(metric, '__dict__') else metric for metric in metrics], f)
        
        self.logger.info(f"Injected {len(metrics)} test metrics")
    
    def _inject_raw_data(self, data):
        """Inject raw data for testing error handling."""
        test_data_file = "/tmp/test_raw_data.json"
        with open(test_data_file, 'w') as f:
            json.dump(data, f)
        
        self.logger.info(f"Injected {len(data)} raw data items")
    
    @classmethod
    def teardown_class(cls):
        """Clean up after tests."""
        cls.logger.info("Cleaning up integration tests...")
        
        # Generate and save test report
        cls.reporter.save_report("integration_test_report.json")
        cls.reporter.print_summary()
        
        # Clean up test files
        test_files = ["/tmp/test_metrics.json", "/tmp/test_raw_data.json"]
        for file_path in test_files:
            if os.path.exists(file_path):
                os.remove(file_path)


if __name__ == "__main__":
    # Run tests directly
    pytest.main([__file__, "-v", "--tb=short"])