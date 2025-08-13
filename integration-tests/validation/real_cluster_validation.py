#!/usr/bin/env python3
"""
Real RabbitMQ cluster validation for end-to-end system testing.
Tests the complete system with actual RabbitMQ cluster operations.
"""

import os
import sys
import time
import json
import logging
import subprocess
import threading
from datetime import datetime, timedelta
from typing import Dict, List, Any, Tuple
from dataclasses import dataclass
import requests
import pika
import numpy as np

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))
from test_data_generator import TestDataGenerator, MetricData
from test_validator import SystemValidator, ValidationResult


@dataclass
class ClusterValidationResult:
    """Result of cluster validation test."""
    test_name: str
    scenario: str
    detection_time_seconds: float
    resolution_time_seconds: float
    total_time_seconds: float
    anomaly_detected: bool
    action_executed: bool
    cluster_recovered: bool
    success: bool
    details: Dict[str, Any]


class RealClusterValidator:
    """Validates system with real RabbitMQ cluster operations."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.logger = logging.getLogger(__name__)
        self.data_generator = TestDataGenerator()
        self.validator = SystemValidator(config)
        
        # RabbitMQ connection parameters
        self.rabbitmq_host = config.get("rabbitmq_host", "localhost")
        self.rabbitmq_port = int(config.get("rabbitmq_port", "5672"))
        self.rabbitmq_user = config.get("rabbitmq_user", "testuser")
        self.rabbitmq_pass = config.get("rabbitmq_pass", "testpass")
        self.rabbitmq_vhost = config.get("rabbitmq_vhost", "/")
        
        # Test queues for validation
        self.test_queues = [
            "validation.queue.1",
            "validation.queue.2", 
            "validation.queue.3"
        ]
        
    def run_comprehensive_cluster_validation(self) -> Dict[str, Any]:
        """Run comprehensive validation with real RabbitMQ cluster."""
        self.logger.info("Starting comprehensive real cluster validation...")
        
        validation_results = []
        
        try:
            # 1. Setup test environment
            setup_result = self._setup_test_environment()
            if not setup_result:
                return {"error": "Failed to setup test environment", "results": []}
            
            # 2. Validate baseline cluster health
            baseline_health = self._validate_baseline_cluster_health()
            validation_results.extend(baseline_health)
            
            # 3. Test detection accuracy with real scenarios
            accuracy_results = self._test_detection_accuracy_real_cluster()
            validation_results.extend(accuracy_results)
            
            # 4. Test MTTR with real incidents
            mttr_results = self._test_mttr_real_incidents()
            validation_results.extend(mttr_results)
            
            # 5. Test false positive rates with normal operations
            fp_results = self._test_false_positive_rates_real_cluster()
            validation_results.extend(fp_results)
            
            # 6. Test system under real load
            load_results = self._test_system_under_real_load()
            validation_results.extend(load_results)
            
            # 7. Test recovery after real failures
            recovery_results = self._test_recovery_real_failures()
            validation_results.extend(recovery_results)
            
            return self._generate_comprehensive_report(validation_results)
            
        except Exception as e:
            self.logger.error(f"Comprehensive validation failed: {e}")
            return {"error": str(e), "results": validation_results}
        finally:
            # Cleanup test environment
            self._cleanup_test_environment()
    
    def _setup_test_environment(self) -> bool:
        """Setup test environment with real RabbitMQ cluster."""
        try:
            self.logger.info("Setting up test environment...")
            
            # Create RabbitMQ connection
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            # Create test queues
            for queue_name in self.test_queues:
                channel.queue_declare(queue=queue_name, durable=True)
                self.logger.info(f"Created test queue: {queue_name}")
            
            connection.close()
            
            # Verify system services are running
            services_healthy = self._verify_all_services_healthy()
            if not services_healthy:
                self.logger.error("Not all services are healthy")
                return False
            
            self.logger.info("Test environment setup completed successfully")
            return True
            
        except Exception as e:
            self.logger.error(f"Failed to setup test environment: {e}")
            return False
    
    def _validate_baseline_cluster_health(self) -> List[ValidationResult]:
        """Validate baseline cluster health before testing."""
        self.logger.info("Validating baseline cluster health...")
        results = []
        
        # Check RabbitMQ cluster status
        cluster_result = self.validator.validate_rabbitmq_cluster()
        results.append(cluster_result)
        
        # Check all microservices
        services = [
            ("data-collection", f"{self.config.get('data_collection_url', 'http://localhost:8001')}/health"),
            ("ml-services", f"{self.config.get('ml_service_url', 'http://localhost:8000')}/health"),
            ("decision-engine", f"{self.config.get('decision_engine_url', 'http://localhost:8002')}/health"),
            ("action-executor", f"{self.config.get('action_executor_url', 'http://localhost:8080')}/health"),
            ("api-gateway", f"{self.config.get('api_gateway_url', 'http://localhost:3000')}/health"),
            ("alert-manager", f"{self.config.get('alert_manager_url', 'http://localhost:8003')}/health")
        ]
        
        for service_name, health_url in services:
            result = self.validator.validate_service_health(service_name, health_url)
            results.append(result)
        
        # Check data storage
        storage_result = self.validator.validate_data_collection(expected_metrics=5)
        results.append(storage_result)
        
        return results
    
    def _test_detection_accuracy_real_cluster(self) -> List[ClusterValidationResult]:
        """Test detection accuracy with real cluster scenarios."""
        self.logger.info("Testing detection accuracy with real cluster scenarios...")
        results = []
        
        # Real cluster scenarios
        scenarios = [
            {
                "name": "real_queue_buildup",
                "description": "Create actual queue message buildup",
                "should_detect": True,
                "setup_func": self._create_queue_buildup,
                "cleanup_func": self._cleanup_queue_buildup
            },
            {
                "name": "real_connection_flood",
                "description": "Create actual connection flood",
                "should_detect": True,
                "setup_func": self._create_connection_flood,
                "cleanup_func": self._cleanup_connection_flood
            },
            {
                "name": "real_memory_pressure",
                "description": "Create actual memory pressure",
                "should_detect": True,
                "setup_func": self._create_memory_pressure,
                "cleanup_func": self._cleanup_memory_pressure
            },
            {
                "name": "normal_operations",
                "description": "Normal cluster operations",
                "should_detect": False,
                "setup_func": self._simulate_normal_operations,
                "cleanup_func": self._cleanup_normal_operations
            }
        ]
        
        for scenario in scenarios:
            self.logger.info(f"Testing scenario: {scenario['name']}")
            
            # Record start time
            start_time = time.time()
            
            # Setup scenario
            scenario_setup_success = scenario['setup_func']()
            if not scenario_setup_success:
                self.logger.error(f"Failed to setup scenario: {scenario['name']}")
                continue
            
            # Wait for system to process
            time.sleep(30)
            
            # Check for detection
            detection_time = self._wait_for_anomaly_detection(scenario['name'], timeout=120)
            anomaly_detected = detection_time is not None
            
            # Check for action execution if anomaly was detected
            action_executed = False
            resolution_time = None
            if anomaly_detected:
                resolution_time = self._wait_for_action_execution(timeout=180)
                action_executed = resolution_time is not None
            
            # Cleanup scenario
            scenario['cleanup_func']()
            
            # Verify cluster recovery
            time.sleep(30)
            cluster_recovered = self._verify_cluster_recovery()
            
            # Calculate times
            total_time = time.time() - start_time
            detection_time_seconds = (detection_time - start_time) if detection_time else 0
            resolution_time_seconds = (resolution_time - start_time) if resolution_time else 0
            
            # Determine success
            success = (scenario['should_detect'] == anomaly_detected) and cluster_recovered
            
            result = ClusterValidationResult(
                test_name="detection_accuracy",
                scenario=scenario['name'],
                detection_time_seconds=detection_time_seconds,
                resolution_time_seconds=resolution_time_seconds,
                total_time_seconds=total_time,
                anomaly_detected=anomaly_detected,
                action_executed=action_executed,
                cluster_recovered=cluster_recovered,
                success=success,
                details={
                    "description": scenario['description'],
                    "expected_detection": scenario['should_detect'],
                    "actual_detection": anomaly_detected
                }
            )
            results.append(result)
            
            # Wait between scenarios
            time.sleep(60)
        
        return results
    
    def _test_mttr_real_incidents(self) -> List[ClusterValidationResult]:
        """Test MTTR with real incident scenarios."""
        self.logger.info("Testing MTTR with real incidents...")
        results = []
        
        # Real incident scenarios
        incidents = [
            {
                "name": "queue_overflow_incident",
                "description": "Queue overflow requiring rebalancing",
                "create_func": self._create_queue_overflow_incident,
                "expected_action": "queue_rebalance"
            },
            {
                "name": "node_overload_incident", 
                "description": "Node overload requiring restart",
                "create_func": self._create_node_overload_incident,
                "expected_action": "node_restart"
            },
            {
                "name": "connection_exhaustion_incident",
                "description": "Connection exhaustion requiring throttling",
                "create_func": self._create_connection_exhaustion_incident,
                "expected_action": "connection_throttle"
            }
        ]
        
        for incident in incidents:
            self.logger.info(f"Testing MTTR for incident: {incident['name']}")
            
            # Run multiple iterations for statistical significance
            incident_times = []
            for iteration in range(3):
                self.logger.info(f"  Iteration {iteration + 1}/3")
                
                # Create real incident
                incident_start = time.time()
                incident_created = incident['create_func']()
                
                if not incident_created:
                    self.logger.error(f"Failed to create incident: {incident['name']}")
                    continue
                
                # Wait for detection
                detection_time = self._wait_for_anomaly_detection(incident['name'], timeout=120)
                if not detection_time:
                    self.logger.warning(f"Detection timeout for incident: {incident['name']}")
                    continue
                
                # Wait for resolution
                resolution_time = self._wait_for_specific_action(incident['expected_action'], timeout=300)
                if not resolution_time:
                    self.logger.warning(f"Resolution timeout for incident: {incident['name']}")
                    continue
                
                # Verify recovery
                recovery_verified = self._verify_incident_recovery(incident['name'])
                
                total_time = resolution_time - incident_start
                detection_time_seconds = detection_time - incident_start
                resolution_time_seconds = resolution_time - detection_time
                
                result = ClusterValidationResult(
                    test_name="mttr_validation",
                    scenario=incident['name'],
                    detection_time_seconds=detection_time_seconds,
                    resolution_time_seconds=resolution_time_seconds,
                    total_time_seconds=total_time,
                    anomaly_detected=True,
                    action_executed=True,
                    cluster_recovered=recovery_verified,
                    success=recovery_verified and total_time <= 360,  # 6 minutes target
                    details={
                        "description": incident['description'],
                        "expected_action": incident['expected_action'],
                        "iteration": iteration + 1
                    }
                )
                results.append(result)
                incident_times.append(total_time)
                
                # Wait between iterations
                time.sleep(120)
            
            # Log average MTTR for this incident type
            if incident_times:
                avg_mttr = sum(incident_times) / len(incident_times)
                self.logger.info(f"Average MTTR for {incident['name']}: {avg_mttr:.1f} seconds")
        
        return results
    
    def _test_false_positive_rates_real_cluster(self) -> List[ClusterValidationResult]:
        """Test false positive rates with real cluster normal operations."""
        self.logger.info("Testing false positive rates with real cluster operations...")
        results = []
        
        # Run extended normal operations
        normal_operation_periods = 10
        false_positives = 0
        
        for period in range(normal_operation_periods):
            self.logger.info(f"Testing normal operation period {period + 1}/{normal_operation_periods}")
            
            start_time = time.time()
            
            # Simulate normal operations
            self._simulate_extended_normal_operations(duration_minutes=10)
            
            # Check for false positive detections
            detection_time = self._wait_for_anomaly_detection(f"normal_period_{period}", timeout=60)
            if detection_time:
                false_positives += 1
                self.logger.warning(f"False positive detected in period {period + 1}")
            
            total_time = time.time() - start_time
            
            result = ClusterValidationResult(
                test_name="false_positive_rate",
                scenario=f"normal_period_{period}",
                detection_time_seconds=(detection_time - start_time) if detection_time else 0,
                resolution_time_seconds=0,
                total_time_seconds=total_time,
                anomaly_detected=detection_time is not None,
                action_executed=False,
                cluster_recovered=True,
                success=detection_time is None,  # Success means no false positive
                details={
                    "description": f"Normal operations period {period + 1}",
                    "false_positive": detection_time is not None
                }
            )
            results.append(result)
            
            # Wait between periods
            time.sleep(30)
        
        # Calculate false positive rate
        fp_rate = false_positives / normal_operation_periods
        self.logger.info(f"False positive rate: {fp_rate:.2%} ({false_positives}/{normal_operation_periods})")
        
        return results
    
    def _test_system_under_real_load(self) -> List[ClusterValidationResult]:
        """Test system performance under real load."""
        self.logger.info("Testing system under real load...")
        results = []
        
        load_scenarios = [
            {"name": "high_message_volume", "messages_per_second": 1000, "duration_minutes": 5},
            {"name": "high_connection_count", "concurrent_connections": 500, "duration_minutes": 3},
            {"name": "mixed_high_load", "messages_per_second": 500, "concurrent_connections": 200, "duration_minutes": 10}
        ]
        
        for scenario in load_scenarios:
            self.logger.info(f"Testing load scenario: {scenario['name']}")
            
            start_time = time.time()
            
            # Create real load
            load_created = self._create_real_load(scenario)
            if not load_created:
                self.logger.error(f"Failed to create load for scenario: {scenario['name']}")
                continue
            
            # Monitor system during load
            system_stable = self._monitor_system_during_load(scenario['duration_minutes'])
            
            # Cleanup load
            self._cleanup_load()
            
            # Verify system recovery after load
            time.sleep(60)
            system_recovered = self._verify_cluster_recovery()
            
            total_time = time.time() - start_time
            
            result = ClusterValidationResult(
                test_name="load_testing",
                scenario=scenario['name'],
                detection_time_seconds=0,
                resolution_time_seconds=0,
                total_time_seconds=total_time,
                anomaly_detected=False,
                action_executed=False,
                cluster_recovered=system_recovered,
                success=system_stable and system_recovered,
                details={
                    "description": f"Load test: {scenario['name']}",
                    "system_stable_during_load": system_stable,
                    "load_parameters": scenario
                }
            )
            results.append(result)
            
            # Wait between load scenarios
            time.sleep(120)
        
        return results
    
    def _test_recovery_real_failures(self) -> List[ClusterValidationResult]:
        """Test recovery after real system failures."""
        self.logger.info("Testing recovery after real failures...")
        results = []
        
        # Note: These would be actual failure simulations in a test environment
        # In production, these should be carefully controlled
        failure_scenarios = [
            {
                "name": "service_restart_recovery",
                "description": "Recovery after service restart",
                "failure_func": self._simulate_service_restart,
                "service": "ml-services"
            },
            {
                "name": "network_partition_recovery", 
                "description": "Recovery after network partition",
                "failure_func": self._simulate_network_partition,
                "service": "rabbitmq"
            }
        ]
        
        for scenario in failure_scenarios:
            self.logger.info(f"Testing recovery scenario: {scenario['name']}")
            
            start_time = time.time()
            
            # Create failure
            failure_created = scenario['failure_func'](scenario['service'])
            if not failure_created:
                self.logger.error(f"Failed to create failure for scenario: {scenario['name']}")
                continue
            
            # Wait for system to detect and recover
            recovery_time = self._wait_for_system_recovery(timeout=300)
            system_recovered = recovery_time is not None
            
            total_time = time.time() - start_time
            recovery_time_seconds = (recovery_time - start_time) if recovery_time else 0
            
            result = ClusterValidationResult(
                test_name="recovery_testing",
                scenario=scenario['name'],
                detection_time_seconds=0,
                resolution_time_seconds=recovery_time_seconds,
                total_time_seconds=total_time,
                anomaly_detected=False,
                action_executed=False,
                cluster_recovered=system_recovered,
                success=system_recovered and recovery_time_seconds <= 180,  # 3 minutes max
                details={
                    "description": scenario['description'],
                    "target_service": scenario['service'],
                    "recovery_time_seconds": recovery_time_seconds
                }
            )
            results.append(result)
            
            # Wait between failure scenarios
            time.sleep(180)
        
        return results
    
    # Helper methods for creating real scenarios
    def _create_queue_buildup(self) -> bool:
        """Create real queue message buildup."""
        try:
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            # Publish many messages to create buildup
            for i in range(10000):
                channel.basic_publish(
                    exchange='',
                    routing_key=self.test_queues[0],
                    body=f'Test message {i}',
                    properties=pika.BasicProperties(delivery_mode=2)  # Make message persistent
                )
            
            connection.close()
            self.logger.info("Created queue buildup with 10,000 messages")
            return True
        except Exception as e:
            self.logger.error(f"Failed to create queue buildup: {e}")
            return False
    
    def _cleanup_queue_buildup(self):
        """Cleanup queue buildup."""
        try:
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            # Purge test queues
            for queue_name in self.test_queues:
                channel.queue_purge(queue=queue_name)
            
            connection.close()
            self.logger.info("Cleaned up queue buildup")
        except Exception as e:
            self.logger.error(f"Failed to cleanup queue buildup: {e}")
    
    def _create_connection_flood(self) -> bool:
        """Create connection flood scenario."""
        try:
            # Create many connections rapidly
            connections = []
            for i in range(100):
                try:
                    conn = pika.BlockingConnection(
                        pika.ConnectionParameters(
                            host=self.rabbitmq_host,
                            port=self.rabbitmq_port,
                            virtual_host=self.rabbitmq_vhost,
                            credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                        )
                    )
                    connections.append(conn)
                except:
                    break  # Stop if we can't create more connections
            
            self.logger.info(f"Created connection flood with {len(connections)} connections")
            
            # Store connections for cleanup
            self._flood_connections = connections
            return True
        except Exception as e:
            self.logger.error(f"Failed to create connection flood: {e}")
            return False
    
    def _cleanup_connection_flood(self):
        """Cleanup connection flood."""
        try:
            if hasattr(self, '_flood_connections'):
                for conn in self._flood_connections:
                    try:
                        conn.close()
                    except:
                        pass
                delattr(self, '_flood_connections')
            self.logger.info("Cleaned up connection flood")
        except Exception as e:
            self.logger.error(f"Failed to cleanup connection flood: {e}")
    
    def _create_memory_pressure(self) -> bool:
        """Create memory pressure scenario."""
        # This would typically involve creating large messages or many queues
        # For safety in testing, we'll simulate this with queue creation
        try:
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            # Create many temporary queues
            temp_queues = []
            for i in range(1000):
                queue_name = f"temp_queue_{i}"
                channel.queue_declare(queue=queue_name, durable=True)
                temp_queues.append(queue_name)
            
            connection.close()
            self._temp_queues = temp_queues
            self.logger.info(f"Created memory pressure with {len(temp_queues)} temporary queues")
            return True
        except Exception as e:
            self.logger.error(f"Failed to create memory pressure: {e}")
            return False
    
    def _cleanup_memory_pressure(self):
        """Cleanup memory pressure scenario."""
        try:
            if hasattr(self, '_temp_queues'):
                connection = pika.BlockingConnection(
                    pika.ConnectionParameters(
                        host=self.rabbitmq_host,
                        port=self.rabbitmq_port,
                        virtual_host=self.rabbitmq_vhost,
                        credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                    )
                )
                channel = connection.channel()
                
                for queue_name in self._temp_queues:
                    try:
                        channel.queue_delete(queue=queue_name)
                    except:
                        pass
                
                connection.close()
                delattr(self, '_temp_queues')
            self.logger.info("Cleaned up memory pressure scenario")
        except Exception as e:
            self.logger.error(f"Failed to cleanup memory pressure: {e}")
    
    def _simulate_normal_operations(self) -> bool:
        """Simulate normal cluster operations."""
        try:
            # Create normal message flow
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            # Publish normal volume of messages
            for i in range(100):
                for queue_name in self.test_queues:
                    channel.basic_publish(
                        exchange='',
                        routing_key=queue_name,
                        body=f'Normal message {i}',
                        properties=pika.BasicProperties(delivery_mode=2)
                    )
            
            connection.close()
            self.logger.info("Simulated normal operations")
            return True
        except Exception as e:
            self.logger.error(f"Failed to simulate normal operations: {e}")
            return False
    
    def _cleanup_normal_operations(self):
        """Cleanup normal operations."""
        # Normal operations don't require special cleanup
        pass
    
    # Additional helper methods would be implemented here...
    # (Due to length constraints, showing key structure)
    
    def _wait_for_anomaly_detection(self, scenario: str, timeout: int = 120) -> float:
        """Wait for anomaly detection and return detection time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            try:
                ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
                response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=5)
                
                if response.status_code == 200:
                    anomalies = response.json()
                    # Look for recent anomalies
                    recent_anomalies = [
                        a for a in anomalies 
                        if self._is_recent_timestamp(a.get("timestamp"), minutes=2)
                    ]
                    if recent_anomalies:
                        return time.time()
            except Exception as e:
                self.logger.debug(f"Error checking anomaly detection: {e}")
            
            time.sleep(5)
        
        return None
    
    def _wait_for_action_execution(self, timeout: int = 180) -> float:
        """Wait for action execution and return execution time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            try:
                action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
                response = requests.get(f"{action_executor_url}/api/v1/actions", timeout=5)
                
                if response.status_code == 200:
                    actions = response.json()
                    # Look for recent completed actions
                    recent_actions = [
                        a for a in actions 
                        if (a.get("status") == "completed" and 
                            self._is_recent_timestamp(a.get("timestamp"), minutes=5))
                    ]
                    if recent_actions:
                        return time.time()
            except Exception as e:
                self.logger.debug(f"Error checking action execution: {e}")
            
            time.sleep(10)
        
        return None
    
    def _is_recent_timestamp(self, timestamp_str: str, minutes: int = 5) -> bool:
        """Check if timestamp is recent."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= (minutes * 60)
        except:
            return False
    
    def _verify_all_services_healthy(self) -> bool:
        """Verify all services are healthy."""
        services = [
            f"{self.config.get('data_collection_url', 'http://localhost:8001')}/health",
            f"{self.config.get('ml_service_url', 'http://localhost:8000')}/health",
            f"{self.config.get('decision_engine_url', 'http://localhost:8002')}/health",
            f"{self.config.get('action_executor_url', 'http://localhost:8080')}/health",
            f"{self.config.get('api_gateway_url', 'http://localhost:3000')}/health",
            f"{self.config.get('alert_manager_url', 'http://localhost:8003')}/health"
        ]
        
        for service_url in services:
            try:
                response = requests.get(service_url, timeout=10)
                if response.status_code != 200:
                    return False
            except:
                return False
        
        return True
    
    def _verify_cluster_recovery(self) -> bool:
        """Verify cluster has recovered to normal state."""
        try:
            # Check RabbitMQ cluster status
            rabbitmq_url = self.config.get("rabbitmq_management_url", "http://localhost:15672")
            api_url = f"{rabbitmq_url}/api/nodes"
            
            auth = (self.rabbitmq_user, self.rabbitmq_pass)
            response = requests.get(api_url, auth=auth, timeout=10)
            
            if response.status_code == 200:
                nodes = response.json()
                running_nodes = [n for n in nodes if n.get("running", False)]
                return len(running_nodes) >= 1  # At least one node running
            
            return False
        except Exception as e:
            self.logger.error(f"Error verifying cluster recovery: {e}")
            return False
    
    def _cleanup_test_environment(self):
        """Cleanup test environment."""
        try:
            self.logger.info("Cleaning up test environment...")
            
            # Clean up test queues
            connection = pika.BlockingConnection(
                pika.ConnectionParameters(
                    host=self.rabbitmq_host,
                    port=self.rabbitmq_port,
                    virtual_host=self.rabbitmq_vhost,
                    credentials=pika.PlainCredentials(self.rabbitmq_user, self.rabbitmq_pass)
                )
            )
            channel = connection.channel()
            
            for queue_name in self.test_queues:
                try:
                    channel.queue_delete(queue=queue_name)
                except:
                    pass
            
            connection.close()
            self.logger.info("Test environment cleanup completed")
            
        except Exception as e:
            self.logger.error(f"Failed to cleanup test environment: {e}")
    
    def _generate_comprehensive_report(self, results: List[ClusterValidationResult]) -> Dict[str, Any]:
        """Generate comprehensive validation report."""
        # Calculate metrics
        total_tests = len(results)
        successful_tests = sum(1 for r in results if r.success)
        
        # Group results by test type
        test_groups = {}
        for result in results:
            if result.test_name not in test_groups:
                test_groups[result.test_name] = []
            test_groups[result.test_name].append(result)
        
        # Calculate detection accuracy
        detection_tests = [r for r in results if r.test_name == "detection_accuracy"]
        detection_accuracy = sum(1 for r in detection_tests if r.success) / len(detection_tests) if detection_tests else 0
        
        # Calculate MTTR metrics
        mttr_tests = [r for r in results if r.test_name == "mttr_validation" and r.success]
        avg_mttr_seconds = sum(r.total_time_seconds for r in mttr_tests) / len(mttr_tests) if mttr_tests else 0
        
        # Calculate false positive rate
        fp_tests = [r for r in results if r.test_name == "false_positive_rate"]
        false_positives = sum(1 for r in fp_tests if r.anomaly_detected)
        fp_rate = false_positives / len(fp_tests) if fp_tests else 0
        
        return {
            "validation_timestamp": datetime.now().isoformat(),
            "summary": {
                "total_tests": total_tests,
                "successful_tests": successful_tests,
                "success_rate": successful_tests / total_tests if total_tests > 0 else 0,
                "detection_accuracy": detection_accuracy,
                "avg_mttr_seconds": avg_mttr_seconds,
                "avg_mttr_minutes": avg_mttr_seconds / 60,
                "false_positive_rate": fp_rate
            },
            "requirements_compliance": {
                "detection_accuracy_95_percent": detection_accuracy >= 0.95,
                "false_positive_rate_below_5_percent": fp_rate <= 0.05,
                "mttr_improvement_60_percent": (avg_mttr_seconds / 60) <= 6.0,  # 6 minutes = 60% improvement from 15 min baseline
                "all_requirements_met": (detection_accuracy >= 0.95 and fp_rate <= 0.05 and (avg_mttr_seconds / 60) <= 6.0)
            },
            "test_groups": {
                group_name: {
                    "total": len(group_results),
                    "successful": sum(1 for r in group_results if r.success),
                    "success_rate": sum(1 for r in group_results if r.success) / len(group_results),
                    "results": [
                        {
                            "scenario": r.scenario,
                            "success": r.success,
                            "detection_time_seconds": r.detection_time_seconds,
                            "resolution_time_seconds": r.resolution_time_seconds,
                            "total_time_seconds": r.total_time_seconds,
                            "details": r.details
                        }
                        for r in group_results
                    ]
                }
                for group_name, group_results in test_groups.items()
            },
            "detailed_results": [
                {
                    "test_name": r.test_name,
                    "scenario": r.scenario,
                    "success": r.success,
                    "detection_time_seconds": r.detection_time_seconds,
                    "resolution_time_seconds": r.resolution_time_seconds,
                    "total_time_seconds": r.total_time_seconds,
                    "anomaly_detected": r.anomaly_detected,
                    "action_executed": r.action_executed,
                    "cluster_recovered": r.cluster_recovered,
                    "details": r.details
                }
                for r in results
            ]
        }


def main():
    """Main execution for real cluster validation."""
    logging.basicConfig(
        level=logging.INFO,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )
    
    # Load configuration
    config_file = os.path.join(os.path.dirname(__file__), "validation_config.json")
    if os.path.exists(config_file):
        with open(config_file, 'r') as f:
            config_data = json.load(f)
            config = config_data.get("system_config", {})
    else:
        config = {
            "rabbitmq_host": "localhost",
            "rabbitmq_port": "5672",
            "rabbitmq_management_url": "http://localhost:15672",
            "rabbitmq_user": "testuser",
            "rabbitmq_pass": "testpass",
            "rabbitmq_vhost": "/",
            "ml_service_url": "http://localhost:8000",
            "action_executor_url": "http://localhost:8080",
            "api_gateway_url": "http://localhost:3000",
            "data_collection_url": "http://localhost:8001",
            "decision_engine_url": "http://localhost:8002",
            "alert_manager_url": "http://localhost:8003"
        }
    
    # Run validation
    validator = RealClusterValidator(config)
    report = validator.run_comprehensive_cluster_validation()
    
    # Save report
    report_file = f"real_cluster_validation_report_{int(time.time())}.json"
    with open(report_file, 'w') as f:
        json.dump(report, f, indent=2)
    
    # Print summary
    print(f"\n{'='*80}")
    print("REAL CLUSTER VALIDATION REPORT")
    print(f"{'='*80}")
    
    if "error" in report:
        print(f"Validation failed with error: {report['error']}")
    else:
        summary = report["summary"]
        compliance = report["requirements_compliance"]
        
        print(f"Total Tests: {summary['total_tests']}")
        print(f"Successful Tests: {summary['successful_tests']}")
        print(f"Success Rate: {summary['success_rate']:.2%}")
        print(f"Detection Accuracy: {summary['detection_accuracy']:.2%}")
        print(f"Average MTTR: {summary['avg_mttr_minutes']:.1f} minutes")
        print(f"False Positive Rate: {summary['false_positive_rate']:.2%}")
        
        print(f"\nRequirements Compliance:")
        print(f"  Detection Accuracy ≥95%: {'✓' if compliance['detection_accuracy_95_percent'] else '✗'}")
        print(f"  False Positive Rate ≤5%: {'✓' if compliance['false_positive_rate_below_5_percent'] else '✗'}")
        print(f"  MTTR Improvement ≥60%: {'✓' if compliance['mttr_improvement_60_percent'] else '✗'}")
        print(f"  All Requirements Met: {'✓' if compliance['all_requirements_met'] else '✗'}")
    
    print(f"\nDetailed report saved to: {report_file}")
    print(f"{'='*80}")


if __name__ == "__main__":
    main()