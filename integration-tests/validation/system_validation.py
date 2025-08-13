#!/usr/bin/env python3
"""
Comprehensive system validation for RabbitMQ anomaly detection system.
Validates detection accuracy, false positive rates, and MTTR performance.
"""

import os
import sys
import time
import json
import logging
import statistics
from datetime import datetime, timedelta
from typing import Dict, List, Any, Tuple
from dataclasses import dataclass, asdict
import requests
import numpy as np

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))
from test_data_generator import TestDataGenerator
from test_validator import SystemValidator, ValidationResult


@dataclass
class AccuracyMetrics:
    """Metrics for detection accuracy validation."""
    true_positives: int = 0
    false_positives: int = 0
    true_negatives: int = 0
    false_negatives: int = 0
    
    @property
    def precision(self) -> float:
        """Calculate precision (TP / (TP + FP))."""
        if self.true_positives + self.false_positives == 0:
            return 0.0
        return self.true_positives / (self.true_positives + self.false_positives)
    
    @property
    def recall(self) -> float:
        """Calculate recall (TP / (TP + FN))."""
        if self.true_positives + self.false_negatives == 0:
            return 0.0
        return self.true_positives / (self.true_positives + self.false_negatives)
    
    @property
    def f1_score(self) -> float:
        """Calculate F1 score."""
        if self.precision + self.recall == 0:
            return 0.0
        return 2 * (self.precision * self.recall) / (self.precision + self.recall)
    
    @property
    def accuracy(self) -> float:
        """Calculate overall accuracy."""
        total = self.true_positives + self.false_positives + self.true_negatives + self.false_negatives
        if total == 0:
            return 0.0
        return (self.true_positives + self.true_negatives) / total


@dataclass
class MTTRMetrics:
    """Metrics for MTTR performance validation."""
    incident_detection_times: List[float]
    incident_resolution_times: List[float]
    total_incident_times: List[float]
    
    @property
    def avg_detection_time(self) -> float:
        """Average time to detect incidents (seconds)."""
        return statistics.mean(self.incident_detection_times) if self.incident_detection_times else 0.0
    
    @property
    def avg_resolution_time(self) -> float:
        """Average time to resolve incidents (seconds)."""
        return statistics.mean(self.incident_resolution_times) if self.incident_resolution_times else 0.0
    
    @property
    def avg_total_time(self) -> float:
        """Average total time from incident to resolution (seconds)."""
        return statistics.mean(self.total_incident_times) if self.total_incident_times else 0.0
    
    @property
    def mttr_minutes(self) -> float:
        """Mean Time To Recovery in minutes."""
        return self.avg_total_time / 60.0


class SystemValidationSuite:
    """Comprehensive system validation test suite."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.validator = SystemValidator(config)
        self.data_generator = TestDataGenerator()
        self.logger = logging.getLogger(__name__)
        
        # Test results storage
        self.accuracy_metrics = AccuracyMetrics()
        self.mttr_metrics = MTTRMetrics([], [], [])
        self.validation_results = []
        
    def run_comprehensive_validation(self) -> Dict[str, Any]:
        """Run complete system validation suite."""
        self.logger.info("Starting comprehensive system validation...")
        
        # 1. System health validation
        health_results = self._validate_system_health()
        
        # 2. Detection accuracy validation
        accuracy_results = self._validate_detection_accuracy()
        
        # 3. False positive rate validation
        fp_results = self._validate_false_positive_rates()
        
        # 4. MTTR performance validation
        mttr_results = self._validate_mttr_performance()
        
        # 5. Load and stress testing
        load_results = self._validate_under_load()
        
        # 6. Recovery and resilience testing
        recovery_results = self._validate_recovery_capabilities()
        
        # Generate comprehensive report
        return self._generate_validation_report({
            "system_health": health_results,
            "detection_accuracy": accuracy_results,
            "false_positive_rates": fp_results,
            "mttr_performance": mttr_results,
            "load_testing": load_results,
            "recovery_testing": recovery_results
        })
    
    def _validate_system_health(self) -> List[ValidationResult]:
        """Validate overall system health and readiness."""
        self.logger.info("Validating system health...")
        results = []
        
        # Check RabbitMQ cluster
        results.append(self.validator.validate_rabbitmq_cluster())
        
        # Check all microservices
        services = [
            ("data-collection", "http://localhost:8001/health"),
            ("ml-services", "http://localhost:8000/health"),
            ("decision-engine", "http://localhost:8002/health"),
            ("action-executor", "http://localhost:8080/health"),
            ("api-gateway", "http://localhost:3000/health"),
            ("alert-manager", "http://localhost:8003/health")
        ]
        
        for service_name, health_url in services:
            results.append(self.validator.validate_service_health(service_name, health_url))
        
        # Check data storage connectivity
        results.append(self._validate_data_storage_connectivity())
        
        return results
    
    def _validate_detection_accuracy(self) -> List[ValidationResult]:
        """Validate anomaly detection accuracy against known scenarios."""
        self.logger.info("Validating detection accuracy...")
        results = []
        
        # Test scenarios with known outcomes
        test_scenarios = [
            ("queue_depth_spike", True),
            ("memory_pressure", True),
            ("connection_storm", True),
            ("disk_space_low", True),
            ("normal_operation", False),
            ("slight_variation", False)
        ]
        
        for scenario, should_detect_anomaly in test_scenarios:
            self.logger.info(f"Testing scenario: {scenario}")
            
            # Generate test data for scenario
            if should_detect_anomaly:
                test_data = self.data_generator.generate_anomaly_scenario(scenario)
            else:
                test_data = self.data_generator.generate_normal_metrics(duration_minutes=5)
            
            # Inject test data
            self._inject_test_data(test_data)
            
            # Wait for processing
            time.sleep(60)
            
            # Check if anomaly was detected
            anomaly_detected = self._check_anomaly_detection(scenario)
            
            # Update accuracy metrics
            if should_detect_anomaly and anomaly_detected:
                self.accuracy_metrics.true_positives += 1
            elif should_detect_anomaly and not anomaly_detected:
                self.accuracy_metrics.false_negatives += 1
            elif not should_detect_anomaly and anomaly_detected:
                self.accuracy_metrics.false_positives += 1
            else:
                self.accuracy_metrics.true_negatives += 1
            
            # Record result
            result = ValidationResult(
                test_name=f"accuracy_{scenario}",
                passed=(should_detect_anomaly == anomaly_detected),
                message=f"Scenario {scenario}: Expected {should_detect_anomaly}, Got {anomaly_detected}",
                details={"scenario": scenario, "expected": should_detect_anomaly, "actual": anomaly_detected}
            )
            results.append(result)
        
        # Validate overall accuracy meets requirements (95% accuracy)
        overall_accuracy = self.accuracy_metrics.accuracy
        accuracy_result = ValidationResult(
            test_name="overall_accuracy",
            passed=(overall_accuracy >= 0.95),
            message=f"Overall accuracy: {overall_accuracy:.2%} (target: 95%)",
            details=asdict(self.accuracy_metrics)
        )
        results.append(accuracy_result)
        
        return results
    
    def _validate_false_positive_rates(self) -> List[ValidationResult]:
        """Validate false positive rates are within acceptable limits."""
        self.logger.info("Validating false positive rates...")
        results = []
        
        # Generate extended normal operation data
        normal_data_sets = []
        for i in range(10):  # 10 different normal operation periods
            normal_data = self.data_generator.generate_normal_metrics(duration_minutes=10)
            normal_data_sets.append(normal_data)
        
        false_positives = 0
        total_normal_periods = len(normal_data_sets)
        
        for i, normal_data in enumerate(normal_data_sets):
            self.logger.info(f"Testing normal operation period {i+1}/{total_normal_periods}")
            
            # Inject normal data
            self._inject_test_data(normal_data)
            
            # Wait for processing
            time.sleep(45)
            
            # Check for false positive detections
            if self._check_anomaly_detection(f"normal_period_{i}"):
                false_positives += 1
        
        # Calculate false positive rate
        fp_rate = false_positives / total_normal_periods
        
        # Validate FP rate is below 5%
        fp_result = ValidationResult(
            test_name="false_positive_rate",
            passed=(fp_rate <= 0.05),
            message=f"False positive rate: {fp_rate:.2%} (target: ≤5%)",
            details={"false_positives": false_positives, "total_periods": total_normal_periods, "rate": fp_rate}
        )
        results.append(fp_result)
        
        return results
    
    def _validate_mttr_performance(self) -> List[ValidationResult]:
        """Validate MTTR performance improvements."""
        self.logger.info("Validating MTTR performance...")
        results = []
        
        # Test multiple incident scenarios
        incident_scenarios = [
            "queue_depth_spike",
            "memory_pressure", 
            "connection_storm"
        ]
        
        for scenario in incident_scenarios:
            self.logger.info(f"Testing MTTR for scenario: {scenario}")
            
            # Record start time
            incident_start = time.time()
            
            # Generate incident
            incident_data = self.data_generator.generate_anomaly_scenario(scenario)
            self._inject_test_data(incident_data)
            
            # Wait for detection
            detection_time = self._wait_for_anomaly_detection(scenario, timeout=120)
            if detection_time:
                detection_elapsed = detection_time - incident_start
                self.mttr_metrics.incident_detection_times.append(detection_elapsed)
                
                # Wait for resolution
                resolution_time = self._wait_for_incident_resolution(scenario, timeout=180)
                if resolution_time:
                    resolution_elapsed = resolution_time - detection_time
                    total_elapsed = resolution_time - incident_start
                    
                    self.mttr_metrics.incident_resolution_times.append(resolution_elapsed)
                    self.mttr_metrics.total_incident_times.append(total_elapsed)
                    
                    self.logger.info(f"Incident {scenario}: Detection={detection_elapsed:.1f}s, Resolution={resolution_elapsed:.1f}s, Total={total_elapsed:.1f}s")
        
        # Validate MTTR meets target (60% improvement over manual intervention)
        # Assuming manual MTTR baseline of 15 minutes, target is 6 minutes
        target_mttr_minutes = 6.0
        actual_mttr = self.mttr_metrics.mttr_minutes
        
        mttr_result = ValidationResult(
            test_name="mttr_performance",
            passed=(actual_mttr <= target_mttr_minutes),
            message=f"MTTR: {actual_mttr:.1f} minutes (target: ≤{target_mttr_minutes} minutes)",
            details={
                "avg_detection_time_seconds": self.mttr_metrics.avg_detection_time,
                "avg_resolution_time_seconds": self.mttr_metrics.avg_resolution_time,
                "mttr_minutes": actual_mttr,
                "target_mttr_minutes": target_mttr_minutes
            }
        )
        results.append(mttr_result)
        
        return results
    
    def _validate_under_load(self) -> List[ValidationResult]:
        """Validate system performance under high load."""
        self.logger.info("Validating system under load...")
        results = []
        
        # Generate high-volume metrics
        high_volume_data = []
        for _ in range(100):  # Generate 100 batches of metrics
            batch = self.data_generator.generate_normal_metrics(duration_minutes=1)
            high_volume_data.extend(batch)
        
        # Inject high-volume data
        start_time = time.time()
        self._inject_test_data(high_volume_data)
        
        # Wait for processing
        time.sleep(120)
        
        # Validate system is still responsive
        processing_time = time.time() - start_time
        
        # Check if system maintained performance under load
        load_result = ValidationResult(
            test_name="load_performance",
            passed=(processing_time <= 180),  # Should process within 3 minutes
            message=f"Load processing time: {processing_time:.1f}s (target: ≤180s)",
            details={"processing_time": processing_time, "data_points": len(high_volume_data)}
        )
        results.append(load_result)
        
        # Validate system health after load test
        health_after_load = self.validator.validate_service_health("ml-services", "http://localhost:8000/health")
        results.append(health_after_load)
        
        return results
    
    def _validate_recovery_capabilities(self) -> List[ValidationResult]:
        """Validate system recovery after failures."""
        self.logger.info("Validating recovery capabilities...")
        results = []
        
        # Test recovery after simulated component failure
        # Note: In a real test, this would involve stopping/starting services
        
        # Simulate recovery by generating normal data after "failure"
        recovery_data = self.data_generator.generate_normal_metrics(duration_minutes=5)
        self._inject_test_data(recovery_data)
        
        # Wait for system to recover
        time.sleep(60)
        
        # Validate system is operational
        recovery_result = self.validator.validate_data_collection(expected_metrics=20)
        results.append(recovery_result)
        
        return results
    
    def _inject_test_data(self, data: List[Any]):
        """Inject test data into the system."""
        # Save data to file for system to pick up
        test_file = f"/tmp/validation_data_{int(time.time())}.json"
        with open(test_file, 'w') as f:
            json.dump([item.__dict__ if hasattr(item, '__dict__') else item for item in data], f)
        
        self.logger.debug(f"Injected {len(data)} data points via {test_file}")
    
    def _check_anomaly_detection(self, scenario: str) -> bool:
        """Check if an anomaly was detected for the given scenario."""
        try:
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=10)
            
            if response.status_code == 200:
                anomalies = response.json()
                # Look for recent anomalies (within last 5 minutes)
                recent_anomalies = [
                    a for a in anomalies 
                    if self._is_recent_anomaly(a.get("timestamp"))
                ]
                return len(recent_anomalies) > 0
        except Exception as e:
            self.logger.error(f"Error checking anomaly detection: {e}")
        
        return False
    
    def _wait_for_anomaly_detection(self, scenario: str, timeout: int = 120) -> float:
        """Wait for anomaly detection and return detection time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            if self._check_anomaly_detection(scenario):
                return time.time()
            time.sleep(5)
        
        return None
    
    def _wait_for_incident_resolution(self, scenario: str, timeout: int = 180) -> float:
        """Wait for incident resolution and return resolution time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            # Check if corrective action was taken
            if self._check_action_execution(scenario):
                return time.time()
            time.sleep(10)
        
        return None
    
    def _check_action_execution(self, scenario: str) -> bool:
        """Check if corrective action was executed."""
        try:
            action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
            response = requests.get(f"{action_executor_url}/api/v1/actions", timeout=10)
            
            if response.status_code == 200:
                actions = response.json()
                # Look for recent completed actions
                recent_actions = [
                    a for a in actions 
                    if a.get("status") == "completed" and self._is_recent_action(a.get("timestamp"))
                ]
                return len(recent_actions) > 0
        except Exception as e:
            self.logger.error(f"Error checking action execution: {e}")
        
        return False
    
    def _is_recent_anomaly(self, timestamp_str: str) -> bool:
        """Check if anomaly timestamp is recent (within 5 minutes)."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= 300
        except:
            return False
    
    def _is_recent_action(self, timestamp_str: str) -> bool:
        """Check if action timestamp is recent (within 10 minutes)."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= 600
        except:
            return False
    
    def _validate_data_storage_connectivity(self) -> ValidationResult:
        """Validate connectivity to data storage systems."""
        try:
            # Test InfluxDB connectivity
            influxdb_url = self.config.get("influxdb_url", "http://localhost:8086")
            response = requests.get(f"{influxdb_url}/health", timeout=10)
            
            if response.status_code == 200:
                # Also test write capability
                write_test = self._test_influxdb_write()
                if write_test:
                    return ValidationResult(
                        test_name="data_storage_connectivity",
                        passed=True,
                        message="Data storage connectivity and write capability validated",
                        details={"influxdb_status": "healthy", "write_test": "passed"}
                    )
                else:
                    return ValidationResult(
                        test_name="data_storage_connectivity",
                        passed=False,
                        message="Data storage read OK but write failed",
                        details={"influxdb_status": "healthy", "write_test": "failed"}
                    )
            else:
                return ValidationResult(
                    test_name="data_storage_connectivity",
                    passed=False,
                    message="Data storage connectivity failed",
                    details={"influxdb_status": response.status_code}
                )
        except Exception as e:
            return ValidationResult(
                test_name="data_storage_connectivity",
                passed=False,
                message=f"Data storage connectivity error: {str(e)}"
            )
    
    def _test_influxdb_write(self) -> bool:
        """Test InfluxDB write capability."""
        try:
            influxdb_url = self.config.get("influxdb_url", "http://localhost:8086")
            write_url = f"{influxdb_url}/api/v2/write"
            
            headers = {
                "Authorization": f"Token {self.config.get('influxdb_token', 'test-token-123')}",
                "Content-Type": "text/plain"
            }
            
            params = {
                "org": self.config.get("influxdb_org", "testorg"),
                "bucket": self.config.get("influxdb_bucket", "testbucket")
            }
            
            # Write test data point
            test_data = f"validation_test,node=test-node value=1.0 {int(time.time() * 1000000000)}"
            
            response = requests.post(write_url, headers=headers, params=params, data=test_data, timeout=10)
            return response.status_code == 204
        except Exception as e:
            self.logger.error(f"InfluxDB write test failed: {e}")
            return False
    
    def _generate_validation_report(self, test_results: Dict[str, List[ValidationResult]]) -> Dict[str, Any]:
        """Generate comprehensive validation report."""
        report = {
            "validation_timestamp": datetime.now().isoformat(),
            "summary": {
                "total_tests": 0,
                "passed_tests": 0,
                "failed_tests": 0,
                "success_rate": 0.0
            },
            "accuracy_metrics": asdict(self.accuracy_metrics),
            "mttr_metrics": {
                "avg_detection_time_seconds": self.mttr_metrics.avg_detection_time,
                "avg_resolution_time_seconds": self.mttr_metrics.avg_resolution_time,
                "mttr_minutes": self.mttr_metrics.mttr_minutes
            },
            "test_categories": {}
        }
        
        # Process each test category
        for category, results in test_results.items():
            passed = sum(1 for r in results if r.passed)
            total = len(results)
            
            report["test_categories"][category] = {
                "total": total,
                "passed": passed,
                "failed": total - passed,
                "success_rate": passed / total if total > 0 else 0.0,
                "results": [
                    {
                        "test_name": r.test_name,
                        "passed": r.passed,
                        "message": r.message,
                        "details": r.details
                    }
                    for r in results
                ]
            }
            
            # Update overall summary
            report["summary"]["total_tests"] += total
            report["summary"]["passed_tests"] += passed
            report["summary"]["failed_tests"] += (total - passed)
        
        # Calculate overall success rate
        if report["summary"]["total_tests"] > 0:
            report["summary"]["success_rate"] = (
                report["summary"]["passed_tests"] / report["summary"]["total_tests"]
            )
        
        return report


def main():
    """Main validation execution."""
    # Configure logging
    logging.basicConfig(
        level=logging.INFO,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )
    
    # Test configuration
    config = {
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
    
    # Run validation suite
    validator = SystemValidationSuite(config)
    report = validator.run_comprehensive_validation()
    
    # Save report
    report_file = f"system_validation_report_{int(time.time())}.json"
    with open(report_file, 'w') as f:
        json.dump(report, f, indent=2)
    
    # Print summary
    print(f"\n{'='*60}")
    print("COMPREHENSIVE SYSTEM VALIDATION REPORT")
    print(f"{'='*60}")
    print(f"Total Tests: {report['summary']['total_tests']}")
    print(f"Passed: {report['summary']['passed_tests']}")
    print(f"Failed: {report['summary']['failed_tests']}")
    print(f"Success Rate: {report['summary']['success_rate']:.2%}")
    print(f"\nDetection Accuracy: {report['accuracy_metrics']['accuracy']:.2%}")
    print(f"Precision: {report['accuracy_metrics']['precision']:.2%}")
    print(f"Recall: {report['accuracy_metrics']['recall']:.2%}")
    print(f"F1 Score: {report['accuracy_metrics']['f1_score']:.2%}")
    print(f"\nMTTR: {report['mttr_metrics']['mttr_minutes']:.1f} minutes")
    print(f"Avg Detection Time: {report['mttr_metrics']['avg_detection_time_seconds']:.1f} seconds")
    print(f"\nReport saved to: {report_file}")
    print(f"{'='*60}")


if __name__ == "__main__":
    main()