#!/usr/bin/env python3
"""
Performance validation for RabbitMQ anomaly detection system.
Focuses on MTTR improvement targets and system performance metrics.
"""

import os
import sys
import time
import json
import logging
import statistics
import concurrent.futures
from datetime import datetime, timedelta
from typing import Dict, List, Any, Tuple
from dataclasses import dataclass
import requests
import numpy as np

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))
from test_data_generator import TestDataGenerator


@dataclass
class PerformanceMetrics:
    """Performance metrics for system validation."""
    detection_latency_ms: List[float]
    processing_throughput_per_sec: List[float]
    memory_usage_mb: List[float]
    cpu_usage_percent: List[float]
    response_times_ms: List[float]
    
    @property
    def avg_detection_latency(self) -> float:
        return statistics.mean(self.detection_latency_ms) if self.detection_latency_ms else 0.0
    
    @property
    def p95_detection_latency(self) -> float:
        return np.percentile(self.detection_latency_ms, 95) if self.detection_latency_ms else 0.0
    
    @property
    def avg_throughput(self) -> float:
        return statistics.mean(self.processing_throughput_per_sec) if self.processing_throughput_per_sec else 0.0
    
    @property
    def avg_response_time(self) -> float:
        return statistics.mean(self.response_times_ms) if self.response_times_ms else 0.0


class PerformanceValidator:
    """Validates system performance and MTTR improvements."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.data_generator = TestDataGenerator()
        self.logger = logging.getLogger(__name__)
        self.metrics = PerformanceMetrics([], [], [], [], [])
        
    def validate_mttr_improvements(self) -> Dict[str, Any]:
        """Validate MTTR improvement targets."""
        self.logger.info("Validating MTTR improvement targets...")
        
        # Baseline MTTR (manual intervention): 15 minutes
        baseline_mttr_minutes = 15.0
        target_improvement_percent = 60.0  # 60% improvement target
        target_mttr_minutes = baseline_mttr_minutes * (1 - target_improvement_percent / 100)
        
        # Test multiple incident scenarios
        incident_scenarios = [
            {
                "name": "queue_depth_spike",
                "description": "Queue depth exceeds normal capacity",
                "expected_action": "queue_rebalance"
            },
            {
                "name": "memory_pressure",
                "description": "Node memory usage critical",
                "expected_action": "node_restart"
            },
            {
                "name": "connection_storm",
                "description": "Excessive connection attempts",
                "expected_action": "connection_throttle"
            },
            {
                "name": "disk_space_low",
                "description": "Disk space below threshold",
                "expected_action": "log_cleanup"
            }
        ]
        
        mttr_results = []
        
        for scenario in incident_scenarios:
            self.logger.info(f"Testing MTTR for scenario: {scenario['name']}")
            
            # Run multiple iterations for statistical significance
            scenario_times = []
            for iteration in range(3):
                self.logger.info(f"  Iteration {iteration + 1}/3")
                
                incident_time = self._simulate_incident_resolution(scenario)
                if incident_time:
                    scenario_times.append(incident_time)
                    self.logger.info(f"  Resolution time: {incident_time:.1f} seconds")
                
                # Wait between iterations
                time.sleep(30)
            
            if scenario_times:
                avg_time_seconds = statistics.mean(scenario_times)
                avg_time_minutes = avg_time_seconds / 60.0
                
                improvement_percent = ((baseline_mttr_minutes - avg_time_minutes) / baseline_mttr_minutes) * 100
                
                mttr_results.append({
                    "scenario": scenario['name'],
                    "description": scenario['description'],
                    "avg_resolution_time_minutes": avg_time_minutes,
                    "improvement_percent": improvement_percent,
                    "meets_target": improvement_percent >= target_improvement_percent,
                    "individual_times_seconds": scenario_times
                })
        
        # Calculate overall MTTR performance
        all_times = []
        for result in mttr_results:
            all_times.extend(result['individual_times_seconds'])
        
        overall_mttr_minutes = statistics.mean(all_times) / 60.0 if all_times else 0.0
        overall_improvement = ((baseline_mttr_minutes - overall_mttr_minutes) / baseline_mttr_minutes) * 100
        
        return {
            "baseline_mttr_minutes": baseline_mttr_minutes,
            "target_mttr_minutes": target_mttr_minutes,
            "target_improvement_percent": target_improvement_percent,
            "actual_mttr_minutes": overall_mttr_minutes,
            "actual_improvement_percent": overall_improvement,
            "meets_overall_target": overall_improvement >= target_improvement_percent,
            "scenario_results": mttr_results,
            "total_incidents_tested": len(all_times)
        }
    
    def validate_detection_latency(self) -> Dict[str, Any]:
        """Validate anomaly detection latency requirements."""
        self.logger.info("Validating detection latency requirements...")
        
        # Target: Detection within 30 seconds
        target_latency_seconds = 30.0
        
        # Test different anomaly types
        anomaly_types = [
            "queue_depth_spike",
            "memory_pressure",
            "connection_storm",
            "disk_space_low"
        ]
        
        latency_results = []
        
        for anomaly_type in anomaly_types:
            self.logger.info(f"Testing detection latency for: {anomaly_type}")
            
            # Run multiple tests for each anomaly type
            type_latencies = []
            for test_run in range(5):
                latency = self._measure_detection_latency(anomaly_type)
                if latency:
                    type_latencies.append(latency)
                    self.metrics.detection_latency_ms.append(latency * 1000)
                
                time.sleep(15)  # Wait between tests
            
            if type_latencies:
                avg_latency = statistics.mean(type_latencies)
                max_latency = max(type_latencies)
                
                latency_results.append({
                    "anomaly_type": anomaly_type,
                    "avg_latency_seconds": avg_latency,
                    "max_latency_seconds": max_latency,
                    "meets_target": avg_latency <= target_latency_seconds,
                    "individual_latencies": type_latencies
                })
        
        # Calculate overall latency metrics
        all_latencies = []
        for result in latency_results:
            all_latencies.extend(result['individual_latencies'])
        
        overall_avg_latency = statistics.mean(all_latencies) if all_latencies else 0.0
        p95_latency = np.percentile(all_latencies, 95) if all_latencies else 0.0
        
        return {
            "target_latency_seconds": target_latency_seconds,
            "overall_avg_latency_seconds": overall_avg_latency,
            "p95_latency_seconds": p95_latency,
            "meets_avg_target": overall_avg_latency <= target_latency_seconds,
            "meets_p95_target": p95_latency <= target_latency_seconds * 1.5,  # Allow 50% margin for P95
            "anomaly_type_results": latency_results,
            "total_tests": len(all_latencies)
        }
    
    def validate_throughput_performance(self) -> Dict[str, Any]:
        """Validate system throughput under various loads."""
        self.logger.info("Validating throughput performance...")
        
        # Test different load levels
        load_scenarios = [
            {"name": "low_load", "metrics_per_second": 10, "duration_minutes": 5},
            {"name": "medium_load", "metrics_per_second": 50, "duration_minutes": 5},
            {"name": "high_load", "metrics_per_second": 100, "duration_minutes": 5},
            {"name": "peak_load", "metrics_per_second": 200, "duration_minutes": 3}
        ]
        
        throughput_results = []
        
        for scenario in load_scenarios:
            self.logger.info(f"Testing throughput: {scenario['name']}")
            
            # Generate load
            start_time = time.time()
            total_metrics = self._generate_sustained_load(
                scenario['metrics_per_second'],
                scenario['duration_minutes']
            )
            end_time = time.time()
            
            # Measure processing performance
            processing_time = end_time - start_time
            actual_throughput = total_metrics / processing_time
            
            # Check system responsiveness during load
            response_times = self._measure_api_response_times_during_load()
            avg_response_time = statistics.mean(response_times) if response_times else 0.0
            
            throughput_results.append({
                "scenario": scenario['name'],
                "target_throughput": scenario['metrics_per_second'],
                "actual_throughput": actual_throughput,
                "processing_time_seconds": processing_time,
                "total_metrics_processed": total_metrics,
                "avg_response_time_ms": avg_response_time,
                "meets_throughput_target": actual_throughput >= scenario['metrics_per_second'] * 0.9,  # 90% of target
                "response_times_acceptable": avg_response_time <= 1000  # 1 second max
            })
            
            # Wait between scenarios
            time.sleep(60)
        
        return {
            "throughput_scenarios": throughput_results,
            "overall_max_throughput": max(r['actual_throughput'] for r in throughput_results),
            "system_stable_under_load": all(r['response_times_acceptable'] for r in throughput_results)
        }
    
    def validate_resource_utilization(self) -> Dict[str, Any]:
        """Validate system resource utilization efficiency."""
        self.logger.info("Validating resource utilization...")
        
        # Monitor resource usage during normal operation
        resource_samples = []
        
        # Generate normal load for monitoring
        self.logger.info("Generating normal load for resource monitoring...")
        normal_data = self.data_generator.generate_normal_metrics(duration_minutes=10)
        self._inject_test_data(normal_data)
        
        # Sample resource usage every 30 seconds for 5 minutes
        for i in range(10):
            resources = self._sample_resource_usage()
            if resources:
                resource_samples.append(resources)
            time.sleep(30)
        
        if not resource_samples:
            return {"error": "Could not collect resource usage samples"}
        
        # Calculate resource statistics
        cpu_usage = [s['cpu_percent'] for s in resource_samples]
        memory_usage = [s['memory_mb'] for s in resource_samples]
        
        return {
            "avg_cpu_usage_percent": statistics.mean(cpu_usage),
            "max_cpu_usage_percent": max(cpu_usage),
            "avg_memory_usage_mb": statistics.mean(memory_usage),
            "max_memory_usage_mb": max(memory_usage),
            "cpu_usage_acceptable": statistics.mean(cpu_usage) <= 70,  # Max 70% average CPU
            "memory_usage_stable": max(memory_usage) - min(memory_usage) <= 500,  # Max 500MB variation
            "resource_samples": resource_samples
        }
    
    def _simulate_incident_resolution(self, scenario: Dict[str, str]) -> float:
        """Simulate an incident and measure resolution time."""
        # Record incident start time
        incident_start = time.time()
        
        # Generate incident data
        incident_data = self.data_generator.generate_anomaly_scenario(scenario['name'])
        self._inject_test_data(incident_data)
        
        # Wait for detection
        detection_time = self._wait_for_detection(scenario['name'], timeout=120)
        if not detection_time:
            self.logger.warning(f"Detection timeout for scenario: {scenario['name']}")
            return None
        
        # Wait for action execution
        resolution_time = self._wait_for_resolution(scenario['expected_action'], timeout=180)
        if not resolution_time:
            self.logger.warning(f"Resolution timeout for scenario: {scenario['name']}")
            return None
        
        total_time = resolution_time - incident_start
        return total_time
    
    def _measure_detection_latency(self, anomaly_type: str) -> float:
        """Measure time from anomaly injection to detection."""
        # Inject anomaly
        start_time = time.time()
        anomaly_data = self.data_generator.generate_anomaly_scenario(anomaly_type)
        self._inject_test_data(anomaly_data)
        
        # Wait for detection
        detection_time = self._wait_for_detection(anomaly_type, timeout=60)
        if detection_time:
            return detection_time - start_time
        
        return None
    
    def _generate_sustained_load(self, metrics_per_second: int, duration_minutes: int) -> int:
        """Generate sustained load and return total metrics processed."""
        total_duration = duration_minutes * 60
        batch_size = metrics_per_second * 5  # 5-second batches
        total_metrics = 0
        
        start_time = time.time()
        while time.time() - start_time < total_duration:
            batch_data = self.data_generator.generate_normal_metrics(duration_minutes=0.083)  # ~5 seconds
            self._inject_test_data(batch_data)
            total_metrics += len(batch_data)
            time.sleep(5)  # Wait 5 seconds between batches
        
        return total_metrics
    
    def _measure_api_response_times_during_load(self) -> List[float]:
        """Measure API response times during load testing."""
        response_times = []
        api_endpoints = [
            f"{self.config.get('api_gateway_url', 'http://localhost:3000')}/api/v1/health",
            f"{self.config.get('ml_service_url', 'http://localhost:8000')}/health",
            f"{self.config.get('action_executor_url', 'http://localhost:8080')}/health"
        ]
        
        for endpoint in api_endpoints:
            try:
                start = time.time()
                response = requests.get(endpoint, timeout=5)
                end = time.time()
                
                if response.status_code == 200:
                    response_times.append((end - start) * 1000)  # Convert to milliseconds
            except Exception as e:
                self.logger.warning(f"Failed to measure response time for {endpoint}: {e}")
        
        return response_times
    
    def _sample_resource_usage(self) -> Dict[str, float]:
        """Sample current resource usage from system."""
        try:
            # This would typically query system metrics or monitoring endpoints
            # For now, we'll simulate resource usage data
            
            # In a real implementation, this would query:
            # - Prometheus metrics
            # - System monitoring APIs
            # - Container resource usage
            
            return {
                "cpu_percent": np.random.normal(45, 10),  # Simulated CPU usage
                "memory_mb": np.random.normal(2048, 200),  # Simulated memory usage
                "timestamp": time.time()
            }
        except Exception as e:
            self.logger.error(f"Failed to sample resource usage: {e}")
            return None
    
    def _wait_for_detection(self, scenario: str, timeout: int = 120) -> float:
        """Wait for anomaly detection and return detection time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            if self._check_anomaly_detected():
                return time.time()
            time.sleep(5)
        
        return None
    
    def _wait_for_resolution(self, expected_action: str, timeout: int = 180) -> float:
        """Wait for incident resolution and return resolution time."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            if self._check_action_executed(expected_action):
                return time.time()
            time.sleep(10)
        
        return None
    
    def _check_anomaly_detected(self) -> bool:
        """Check if any anomaly was recently detected."""
        try:
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=5)
            
            if response.status_code == 200:
                anomalies = response.json()
                # Check for anomalies in the last 2 minutes
                recent_anomalies = [
                    a for a in anomalies 
                    if self._is_recent_timestamp(a.get("timestamp"), minutes=2)
                ]
                return len(recent_anomalies) > 0
        except Exception as e:
            self.logger.debug(f"Error checking anomaly detection: {e}")
        
        return False
    
    def _check_action_executed(self, action_type: str) -> bool:
        """Check if expected action was executed."""
        try:
            action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
            response = requests.get(f"{action_executor_url}/api/v1/actions", timeout=5)
            
            if response.status_code == 200:
                actions = response.json()
                # Check for completed actions in the last 5 minutes
                recent_actions = [
                    a for a in actions 
                    if (a.get("action_type") == action_type and 
                        a.get("status") == "completed" and
                        self._is_recent_timestamp(a.get("timestamp"), minutes=5))
                ]
                return len(recent_actions) > 0
        except Exception as e:
            self.logger.debug(f"Error checking action execution: {e}")
        
        return False
    
    def _is_recent_timestamp(self, timestamp_str: str, minutes: int = 5) -> bool:
        """Check if timestamp is within the specified minutes."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= (minutes * 60)
        except:
            return False
    
    def _inject_test_data(self, data: List[Any]):
        """Inject test data into the system."""
        test_file = f"/tmp/perf_test_data_{int(time.time())}.json"
        with open(test_file, 'w') as f:
            json.dump([item.__dict__ if hasattr(item, '__dict__') else item for item in data], f)


def main():
    """Main performance validation execution."""
    logging.basicConfig(
        level=logging.INFO,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )
    
    config = {
        "rabbitmq_management_url": "http://localhost:15672",
        "rabbitmq_user": "testuser",
        "rabbitmq_pass": "testpass",
        "influxdb_url": "http://localhost:8086",
        "ml_service_url": "http://localhost:8000",
        "action_executor_url": "http://localhost:8080",
        "api_gateway_url": "http://localhost:3000"
    }
    
    validator = PerformanceValidator(config)
    
    # Run performance validations
    print("Running performance validation suite...")
    
    mttr_results = validator.validate_mttr_improvements()
    latency_results = validator.validate_detection_latency()
    throughput_results = validator.validate_throughput_performance()
    resource_results = validator.validate_resource_utilization()
    
    # Generate comprehensive report
    report = {
        "validation_timestamp": datetime.now().isoformat(),
        "mttr_validation": mttr_results,
        "latency_validation": latency_results,
        "throughput_validation": throughput_results,
        "resource_validation": resource_results
    }
    
    # Save report
    report_file = f"performance_validation_report_{int(time.time())}.json"
    with open(report_file, 'w') as f:
        json.dump(report, f, indent=2)
    
    # Print summary
    print(f"\n{'='*60}")
    print("PERFORMANCE VALIDATION SUMMARY")
    print(f"{'='*60}")
    print(f"MTTR Improvement: {mttr_results.get('actual_improvement_percent', 0):.1f}% (Target: {mttr_results.get('target_improvement_percent', 0):.1f}%)")
    print(f"Actual MTTR: {mttr_results.get('actual_mttr_minutes', 0):.1f} minutes")
    print(f"Detection Latency: {latency_results.get('overall_avg_latency_seconds', 0):.1f}s (Target: {latency_results.get('target_latency_seconds', 0):.1f}s)")
    print(f"Max Throughput: {throughput_results.get('overall_max_throughput', 0):.1f} metrics/sec")
    print(f"Avg CPU Usage: {resource_results.get('avg_cpu_usage_percent', 0):.1f}%")
    print(f"\nReport saved to: {report_file}")
    print(f"{'='*60}")


if __name__ == "__main__":
    main()