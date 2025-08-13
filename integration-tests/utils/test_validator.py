#!/usr/bin/env python3
"""
Test validation utilities for integration testing.
Validates system behavior and data flow in integration tests.
"""

import json
import time
import requests
from typing import Dict, List, Any, Optional
from dataclasses import dataclass
import logging


@dataclass
class ValidationResult:
    """Result of a validation check."""
    test_name: str
    passed: bool
    message: str
    details: Optional[Dict[str, Any]] = None


class SystemValidator:
    """Validates system behavior during integration tests."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.logger = logging.getLogger(__name__)
        
    def validate_service_health(self, service_name: str, health_url: str, 
                              timeout: int = 30) -> ValidationResult:
        """Validate that a service is healthy."""
        try:
            response = requests.get(health_url, timeout=10)
            if response.status_code == 200:
                return ValidationResult(
                    test_name=f"{service_name}_health",
                    passed=True,
                    message=f"{service_name} is healthy",
                    details={"status_code": response.status_code}
                )
            else:
                return ValidationResult(
                    test_name=f"{service_name}_health",
                    passed=False,
                    message=f"{service_name} health check failed",
                    details={"status_code": response.status_code}
                )
        except Exception as e:
            return ValidationResult(
                test_name=f"{service_name}_health",
                passed=False,
                message=f"{service_name} health check error: {str(e)}"
            )
    
    def validate_data_collection(self, expected_metrics: int, 
                               timeout: int = 60) -> ValidationResult:
        """Validate that data collection is working."""
        try:
            # Check InfluxDB for collected metrics
            influxdb_url = self.config.get("influxdb_url", "http://localhost:8086")
            query_url = f"{influxdb_url}/api/v2/query"
            
            headers = {
                "Authorization": f"Token {self.config.get('influxdb_token')}",
                "Content-Type": "application/vnd.flux"
            }
            
            query = f'''
            from(bucket: "{self.config.get('influxdb_bucket')}")
              |> range(start: -5m)
              |> filter(fn: (r) => r._measurement == "rabbitmq_metrics")
              |> count()
            '''
            
            response = requests.post(query_url, headers=headers, data=query, timeout=10)
            
            if response.status_code == 200:
                # Parse response to get count
                lines = response.text.strip().split('\n')
                if len(lines) > 1:
                    data_line = lines[-1]
                    count = int(data_line.split(',')[-1])
                    
                    if count >= expected_metrics:
                        return ValidationResult(
                            test_name="data_collection",
                            passed=True,
                            message=f"Data collection working: {count} metrics collected",
                            details={"metrics_count": count}
                        )
                    else:
                        return ValidationResult(
                            test_name="data_collection",
                            passed=False,
                            message=f"Insufficient metrics collected: {count} < {expected_metrics}",
                            details={"metrics_count": count, "expected": expected_metrics}
                        )
            
            return ValidationResult(
                test_name="data_collection",
                passed=False,
                message="Failed to query metrics from InfluxDB",
                details={"status_code": response.status_code}
            )
            
        except Exception as e:
            return ValidationResult(
                test_name="data_collection",
                passed=False,
                message=f"Data collection validation error: {str(e)}"
            )
    
    def validate_anomaly_detection(self, test_scenario: str, 
                                 timeout: int = 120) -> ValidationResult:
        """Validate that anomaly detection is working."""
        try:
            # Check ML service for anomaly detection results
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            anomalies_url = f"{ml_service_url}/api/v1/anomalies"
            
            start_time = time.time()
            while time.time() - start_time < timeout:
                response = requests.get(anomalies_url, timeout=10)
                
                if response.status_code == 200:
                    anomalies = response.json()
                    
                    # Look for anomalies matching the test scenario
                    matching_anomalies = [
                        a for a in anomalies 
                        if test_scenario in a.get("anomaly_type", "")
                    ]
                    
                    if matching_anomalies:
                        return ValidationResult(
                            test_name="anomaly_detection",
                            passed=True,
                            message=f"Anomaly detection working: found {len(matching_anomalies)} anomalies",
                            details={"anomalies": matching_anomalies}
                        )
                
                time.sleep(5)  # Wait before retrying
            
            return ValidationResult(
                test_name="anomaly_detection",
                passed=False,
                message=f"No anomalies detected for scenario: {test_scenario}",
                details={"timeout": timeout}
            )
            
        except Exception as e:
            return ValidationResult(
                test_name="anomaly_detection",
                passed=False,
                message=f"Anomaly detection validation error: {str(e)}"
            )
    
    def validate_action_execution(self, expected_action_type: str, 
                                timeout: int = 60) -> ValidationResult:
        """Validate that actions are executed correctly."""
        try:
            # Check action executor service for executed actions
            action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
            actions_url = f"{action_executor_url}/api/v1/actions"
            
            start_time = time.time()
            while time.time() - start_time < timeout:
                response = requests.get(actions_url, timeout=10)
                
                if response.status_code == 200:
                    actions = response.json()
                    
                    # Look for executed actions of the expected type
                    matching_actions = [
                        a for a in actions 
                        if a.get("action_type") == expected_action_type 
                        and a.get("status") == "completed"
                    ]
                    
                    if matching_actions:
                        return ValidationResult(
                            test_name="action_execution",
                            passed=True,
                            message=f"Action execution working: {len(matching_actions)} actions completed",
                            details={"actions": matching_actions}
                        )
                
                time.sleep(5)  # Wait before retrying
            
            return ValidationResult(
                test_name="action_execution",
                passed=False,
                message=f"No completed actions found for type: {expected_action_type}",
                details={"timeout": timeout}
            )
            
        except Exception as e:
            return ValidationResult(
                test_name="action_execution",
                passed=False,
                message=f"Action execution validation error: {str(e)}"
            )
    
    def validate_end_to_end_flow(self, scenario: str, timeout: int = 180) -> List[ValidationResult]:
        """Validate complete end-to-end data flow."""
        results = []
        
        # Step 1: Validate data collection
        self.logger.info("Validating data collection...")
        results.append(self.validate_data_collection(expected_metrics=10, timeout=60))
        
        # Step 2: Validate anomaly detection
        self.logger.info("Validating anomaly detection...")
        results.append(self.validate_anomaly_detection(scenario, timeout=120))
        
        # Step 3: Validate action execution (if anomaly was detected)
        if results[-1].passed:
            self.logger.info("Validating action execution...")
            expected_action = self._get_expected_action_for_scenario(scenario)
            results.append(self.validate_action_execution(expected_action, timeout=60))
        
        return results
    
    def _get_expected_action_for_scenario(self, scenario: str) -> str:
        """Get expected action type for a given scenario."""
        action_mapping = {
            "queue_depth_spike": "queue_rebalance",
            "memory_pressure": "node_restart",
            "connection_storm": "connection_throttle"
        }
        return action_mapping.get(scenario, "unknown")
    
    def validate_rabbitmq_cluster(self) -> ValidationResult:
        """Validate RabbitMQ cluster is properly configured."""
        try:
            rabbitmq_url = self.config.get("rabbitmq_management_url", "http://localhost:15672")
            api_url = f"{rabbitmq_url}/api/nodes"
            
            auth = (
                self.config.get("rabbitmq_user", "testuser"),
                self.config.get("rabbitmq_pass", "testpass")
            )
            
            response = requests.get(api_url, auth=auth, timeout=10)
            
            if response.status_code == 200:
                nodes = response.json()
                running_nodes = [n for n in nodes if n.get("running", False)]
                
                if len(running_nodes) >= 2:
                    return ValidationResult(
                        test_name="rabbitmq_cluster",
                        passed=True,
                        message=f"RabbitMQ cluster healthy: {len(running_nodes)} nodes running",
                        details={"nodes": [n["name"] for n in running_nodes]}
                    )
                else:
                    return ValidationResult(
                        test_name="rabbitmq_cluster",
                        passed=False,
                        message=f"Insufficient running nodes: {len(running_nodes)}",
                        details={"running_nodes": len(running_nodes)}
                    )
            else:
                return ValidationResult(
                    test_name="rabbitmq_cluster",
                    passed=False,
                    message="Failed to connect to RabbitMQ management API",
                    details={"status_code": response.status_code}
                )
                
        except Exception as e:
            return ValidationResult(
                test_name="rabbitmq_cluster",
                passed=False,
                message=f"RabbitMQ cluster validation error: {str(e)}"
            )


class TestReporter:
    """Generates test reports from validation results."""
    
    def __init__(self):
        self.results = []
    
    def add_result(self, result: ValidationResult):
        """Add a validation result."""
        self.results.append(result)
    
    def add_results(self, results: List[ValidationResult]):
        """Add multiple validation results."""
        self.results.extend(results)
    
    def generate_report(self) -> Dict[str, Any]:
        """Generate a comprehensive test report."""
        passed_tests = [r for r in self.results if r.passed]
        failed_tests = [r for r in self.results if not r.passed]
        
        return {
            "summary": {
                "total_tests": len(self.results),
                "passed": len(passed_tests),
                "failed": len(failed_tests),
                "success_rate": len(passed_tests) / len(self.results) if self.results else 0
            },
            "passed_tests": [
                {"name": r.test_name, "message": r.message, "details": r.details}
                for r in passed_tests
            ],
            "failed_tests": [
                {"name": r.test_name, "message": r.message, "details": r.details}
                for r in failed_tests
            ]
        }
    
    def save_report(self, filename: str):
        """Save report to JSON file."""
        report = self.generate_report()
        with open(filename, 'w') as f:
            json.dump(report, f, indent=2)
    
    def print_summary(self):
        """Print test summary to console."""
        report = self.generate_report()
        summary = report["summary"]
        
        print(f"\n{'='*50}")
        print("INTEGRATION TEST SUMMARY")
        print(f"{'='*50}")
        print(f"Total Tests: {summary['total_tests']}")
        print(f"Passed: {summary['passed']}")
        print(f"Failed: {summary['failed']}")
        print(f"Success Rate: {summary['success_rate']:.2%}")
        
        if report["failed_tests"]:
            print(f"\nFAILED TESTS:")
            for test in report["failed_tests"]:
                print(f"  - {test['name']}: {test['message']}")
        
        print(f"{'='*50}\n")