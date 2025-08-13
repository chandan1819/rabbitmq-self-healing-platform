#!/usr/bin/env python3
"""
MTTR (Mean Time To Recovery) validation script.
Tests system performance against MTTR improvement targets.
"""

import os
import sys
import time
import json
import logging
import statistics
import threading
from datetime import datetime, timedelta
from typing import Dict, List, Any, Tuple
from dataclasses import dataclass
import requests
import numpy as np

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))
from test_data_generator import TestDataGenerator
from test_validator import SystemValidator


@dataclass
class MTTRTestResult:
    """Result of an MTTR test."""
    incident_name: str
    incident_type: str
    detection_time_seconds: float
    resolution_time_seconds: float
    total_recovery_time_seconds: float
    recovery_successful: bool
    automated_resolution: bool
    manual_intervention_required: bool
    improvement_over_baseline_percent: float
    meets_target: bool
    details: Dict[str, Any]


class MTTRValidator:
    """Validates MTTR performance and improvement targets."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.logger = logging.getLogger(__name__)
        self.data_generator = TestDataGenerator()
        self.validator = SystemValidator(config)
        
        # MTTR targets from requirements
        self.baseline_mttr_minutes = 15.0  # Manual intervention baseline
        self.target_improvement_percent = 60.0  # 60% improvement target
        self.target_mttr_minutes = self.baseline_mttr_minutes * (1 - self.target_improvement_percent / 100)
        
        # Detection and resolution timeouts
        self.detection_timeout = 120  # 2 minutes max for detection
        self.resolution_timeout = 360  # 6 minutes max for resolution
        
    def run_comprehensive_mttr_validation(self) -> Dict[str, Any]:
        """Run comprehensive MTTR validation."""
        self.logger.info("Starting comprehensive MTTR validation...")
        
        # 1. Test MTTR for different incident types
        incident_results = self._test_incident_mttr()
        
        # 2. Test MTTR under different system loads
        load_results = self._test_mttr_under_load()
        
        # 3. Test MTTR with concurrent incidents
        concurrent_results = self._test_concurrent_incident_mttr()
        
        # 4. Test MTTR improvement over time
        improvement_results = self._test_mttr_improvement_trends()
        
        # 5. Generate comprehensive report
        return self._generate_mttr_report(
            incident_results, load_results, concurrent_results, improvement_results
        )
    
    def _test_incident_mttr(self) -> List[MTTRTestResult]:
        """Test MTTR for different types of incidents."""
        self.logger.info("Testing MTTR for different incident types...")
        results = []
        
        # Define incident scenarios
        incident_scenarios = [
            {
                "name": "queue_overflow_critical",
                "type": "queue_depth_spike",
                "severity": "critical",
                "expected_action": "queue_rebalance",
                "description": "Critical queue overflow requiring immediate rebalancing"
            },
            {
                "name": "memory_exhaustion_critical",
                "type": "memory_pressure",
                "severity": "critical", 
                "expected_action": "node_restart",
                "description": "Critical memory exhaustion requiring node restart"
            },
            {
                "name": "connection_storm_high",
                "type": "connection_storm",
                "severity": "high",
                "expected_action": "connection_throttle",
                "description": "High-severity connection storm requiring throttling"
            },
            {
                "name": "disk_space_critical",
                "type": "disk_space_low",
                "severity": "critical",
                "expected_action": "log_cleanup",
                "description": "Critical disk space requiring immediate cleanup"
            },
            {
                "name": "network_latency_high",
                "type": "network_latency_spike",
                "severity": "high",
                "expected_action": "network_optimization",
                "description": "High network latency requiring optimization"
            }
        ]
        
        for scenario in incident_scenarios:
            self.logger.info(f"Testing MTTR for incident: {scenario['name']}")
            
            # Run multiple iterations for statistical significance
            scenario_results = []
            for iteration in range(5):  # 5 iterations per scenario
                self.logger.info(f"  Iteration {iteration + 1}/5")
                
                result = self._execute_mttr_test(scenario, iteration + 1)
                if result:
                    scenario_results.append(result)
                    results.append(result)
                
                # Wait between iterations
                time.sleep(60)
            
            # Log scenario summary
            if scenario_results:
                avg_total_time = statistics.mean([r.total_recovery_time_seconds for r in scenario_results])
                success_rate = sum(1 for r in scenario_results if r.recovery_successful) / len(scenario_results)
                
                self.logger.info(
                    f"Scenario {scenario['name']}: Avg MTTR={avg_total_time/60:.1f}min, "
                    f"Success Rate={success_rate:.1%}"
                )
        
        return results
    
    def _test_mttr_under_load(self) -> List[MTTRTestResult]:
        """Test MTTR performance under different system loads."""
        self.logger.info("Testing MTTR under different system loads...")
        results = []
        
        load_scenarios = [
            {
                "name": "mttr_normal_load",
                "load_level": "normal",
                "metrics_per_second": 50,
                "incident_type": "queue_depth_spike",
                "description": "MTTR test under normal system load"
            },
            {
                "name": "mttr_high_load",
                "load_level": "high",
                "metrics_per_second": 200,
                "incident_type": "memory_pressure",
                "description": "MTTR test under high system load"
            },
            {
                "name": "mttr_peak_load",
                "load_level": "peak",
                "metrics_per_second": 500,
                "incident_type": "connection_storm",
                "description": "MTTR test under peak system load"
            }
        ]
        
        for scenario in load_scenarios:
            self.logger.info(f"Testing MTTR under load: {scenario['name']}")
            
            # Start background load
            load_thread = self._start_background_load(
                scenario['metrics_per_second'], 
                duration_minutes=15
            )
            
            try:
                # Wait for load to stabilize
                time.sleep(60)
                
                # Execute MTTR test under load
                incident_scenario = {
                    "name": scenario['name'],
                    "type": scenario['incident_type'],
                    "severity": "high",
                    "expected_action": self._get_expected_action(scenario['incident_type']),
                    "description": scenario['description']
                }
                
                result = self._execute_mttr_test(incident_scenario, 1)
                if result:
                    # Add load context to result
                    result.details['load_context'] = {
                        "load_level": scenario['load_level'],
                        "metrics_per_second": scenario['metrics_per_second']
                    }
                    results.append(result)
                
            finally:
                # Stop background load
                if load_thread:
                    load_thread.join(timeout=30)
            
            # Wait between load scenarios
            time.sleep(120)
        
        return results
    
    def _test_concurrent_incident_mttr(self) -> List[MTTRTestResult]:
        """Test MTTR with concurrent incidents."""
        self.logger.info("Testing MTTR with concurrent incidents...")
        results = []
        
        concurrent_scenarios = [
            {
                "name": "dual_incident_test",
                "incidents": [
                    {"type": "queue_depth_spike", "delay": 0},
                    {"type": "memory_pressure", "delay": 30}
                ],
                "description": "Two concurrent incidents with 30s delay"
            },
            {
                "name": "triple_incident_test",
                "incidents": [
                    {"type": "queue_depth_spike", "delay": 0},
                    {"type": "connection_storm", "delay": 20},
                    {"type": "disk_space_low", "delay": 40}
                ],
                "description": "Three concurrent incidents with staggered timing"
            }
        ]
        
        for scenario in concurrent_scenarios:
            self.logger.info(f"Testing concurrent incidents: {scenario['name']}")
            
            # Execute concurrent incident test
            concurrent_results = self._execute_concurrent_mttr_test(scenario)
            results.extend(concurrent_results)
            
            # Wait between concurrent scenarios
            time.sleep(180)
        
        return results
    
    def _test_mttr_improvement_trends(self) -> List[Dict[str, Any]]:
        """Test MTTR improvement trends over time."""
        self.logger.info("Testing MTTR improvement trends...")
        results = []
        
        # Simulate historical MTTR data points
        trend_scenarios = [
            {
                "name": "weekly_improvement_trend",
                "description": "MTTR improvement over weekly periods",
                "test_periods": 4,  # 4 weeks
                "incidents_per_period": 3
            },
            {
                "name": "learning_curve_analysis",
                "description": "System learning curve analysis",
                "test_periods": 6,  # 6 test periods
                "incidents_per_period": 2
            }
        ]
        
        for scenario in trend_scenarios:
            self.logger.info(f"Testing improvement trend: {scenario['name']}")
            
            period_results = []
            
            for period in range(scenario['test_periods']):
                self.logger.info(f"  Testing period {period + 1}/{scenario['test_periods']}")
                
                period_mttr_times = []
                
                for incident in range(scenario['incidents_per_period']):
                    # Create test incident
                    test_incident = {
                        "name": f"trend_test_p{period + 1}_i{incident + 1}",
                        "type": "queue_depth_spike",
                        "severity": "high",
                        "expected_action": "queue_rebalance",
                        "description": f"Trend test period {period + 1}, incident {incident + 1}"
                    }
                    
                    result = self._execute_mttr_test(test_incident, incident + 1)
                    if result and result.recovery_successful:
                        period_mttr_times.append(result.total_recovery_time_seconds)
                    
                    time.sleep(30)
                
                # Calculate period average
                if period_mttr_times:
                    period_avg_mttr = statistics.mean(period_mttr_times)
                    period_results.append({
                        "period": period + 1,
                        "avg_mttr_seconds": period_avg_mttr,
                        "avg_mttr_minutes": period_avg_mttr / 60,
                        "incident_count": len(period_mttr_times),
                        "individual_times": period_mttr_times
                    })
                
                # Wait between periods
                time.sleep(120)
            
            # Calculate improvement trend
            if len(period_results) >= 2:
                first_period_mttr = period_results[0]['avg_mttr_minutes']
                last_period_mttr = period_results[-1]['avg_mttr_minutes']
                improvement_percent = ((first_period_mttr - last_period_mttr) / first_period_mttr) * 100
                
                results.append({
                    "scenario": scenario['name'],
                    "description": scenario['description'],
                    "period_results": period_results,
                    "improvement_percent": improvement_percent,
                    "trend_direction": "improving" if improvement_percent > 0 else "degrading",
                    "first_period_mttr_minutes": first_period_mttr,
                    "last_period_mttr_minutes": last_period_mttr
                })
        
        return results
    
    def _execute_mttr_test(self, scenario: Dict[str, Any], iteration: int) -> MTTRTestResult:
        """Execute a single MTTR test."""
        self.logger.info(f"Executing MTTR test: {scenario['name']} (iteration {iteration})")
        
        # Record test start time
        test_start_time = time.time()
        
        # Generate and inject incident data
        incident_data = self.data_generator.generate_anomaly_scenario(scenario['type'])
        self._inject_incident_data(incident_data)
        
        # Wait for detection
        detection_time = self._wait_for_incident_detection(scenario['name'])
        if not detection_time:
            self.logger.warning(f"Detection timeout for incident: {scenario['name']}")
            return None
        
        detection_elapsed = detection_time - test_start_time
        
        # Wait for resolution
        resolution_time = self._wait_for_incident_resolution(scenario['expected_action'])
        if not resolution_time:
            self.logger.warning(f"Resolution timeout for incident: {scenario['name']}")
            # Create partial result for detection-only
            return MTTRTestResult(
                incident_name=scenario['name'],
                incident_type=scenario['type'],
                detection_time_seconds=detection_elapsed,
                resolution_time_seconds=0,
                total_recovery_time_seconds=detection_elapsed,
                recovery_successful=False,
                automated_resolution=False,
                manual_intervention_required=True,
                improvement_over_baseline_percent=0,
                meets_target=False,
                details={
                    "description": scenario['description'],
                    "iteration": iteration,
                    "failure_reason": "resolution_timeout"
                }
            )
        
        resolution_elapsed = resolution_time - detection_time
        total_elapsed = resolution_time - test_start_time
        
        # Verify recovery
        recovery_verified = self._verify_incident_recovery(scenario['name'])
        
        # Calculate improvement over baseline
        total_minutes = total_elapsed / 60
        improvement_percent = ((self.baseline_mttr_minutes - total_minutes) / self.baseline_mttr_minutes) * 100
        meets_target = improvement_percent >= self.target_improvement_percent
        
        return MTTRTestResult(
            incident_name=scenario['name'],
            incident_type=scenario['type'],
            detection_time_seconds=detection_elapsed,
            resolution_time_seconds=resolution_elapsed,
            total_recovery_time_seconds=total_elapsed,
            recovery_successful=recovery_verified,
            automated_resolution=True,
            manual_intervention_required=False,
            improvement_over_baseline_percent=improvement_percent,
            meets_target=meets_target,
            details={
                "description": scenario['description'],
                "iteration": iteration,
                "expected_action": scenario['expected_action'],
                "baseline_mttr_minutes": self.baseline_mttr_minutes,
                "target_improvement_percent": self.target_improvement_percent
            }
        )
    
    def _execute_concurrent_mttr_test(self, scenario: Dict[str, Any]) -> List[MTTRTestResult]:
        """Execute concurrent incident MTTR test."""
        self.logger.info(f"Executing concurrent MTTR test: {scenario['name']}")
        results = []
        
        test_start_time = time.time()
        incident_threads = []
        
        # Start incidents with specified delays
        for i, incident_config in enumerate(scenario['incidents']):
            thread = threading.Thread(
                target=self._delayed_incident_injection,
                args=(incident_config, test_start_time, i)
            )
            incident_threads.append(thread)
            thread.start()
        
        # Monitor for detections and resolutions
        detected_incidents = []
        resolved_incidents = []
        
        # Wait for all incidents to be processed
        max_wait_time = 600  # 10 minutes max
        end_time = test_start_time + max_wait_time
        
        while time.time() < end_time and len(resolved_incidents) < len(scenario['incidents']):
            # Check for new detections
            current_anomalies = self._get_current_anomalies()
            for anomaly in current_anomalies:
                if anomaly['id'] not in [d['id'] for d in detected_incidents]:
                    detected_incidents.append({
                        'id': anomaly['id'],
                        'type': anomaly.get('anomaly_type', 'unknown'),
                        'detection_time': time.time()
                    })
            
            # Check for new resolutions
            current_actions = self._get_current_actions()
            for action in current_actions:
                if (action['status'] == 'completed' and 
                    action['id'] not in [r['action_id'] for r in resolved_incidents]):
                    resolved_incidents.append({
                        'action_id': action['id'],
                        'action_type': action.get('action_type', 'unknown'),
                        'resolution_time': time.time()
                    })
            
            time.sleep(10)
        
        # Wait for all threads to complete
        for thread in incident_threads:
            thread.join(timeout=30)
        
        # Create results for each incident
        for i, incident_config in enumerate(scenario['incidents']):
            # Find corresponding detection and resolution
            detection_time = None
            resolution_time = None
            
            # Match by incident type (simplified matching)
            for detection in detected_incidents:
                if incident_config['type'] in detection['type']:
                    detection_time = detection['detection_time']
                    break
            
            expected_action = self._get_expected_action(incident_config['type'])
            for resolution in resolved_incidents:
                if expected_action in resolution['action_type']:
                    resolution_time = resolution['resolution_time']
                    break
            
            # Calculate times
            detection_elapsed = (detection_time - test_start_time) if detection_time else 0
            resolution_elapsed = (resolution_time - detection_time) if (resolution_time and detection_time) else 0
            total_elapsed = (resolution_time - test_start_time) if resolution_time else detection_elapsed
            
            # Calculate improvement
            total_minutes = total_elapsed / 60 if total_elapsed > 0 else 0
            improvement_percent = ((self.baseline_mttr_minutes - total_minutes) / self.baseline_mttr_minutes) * 100 if total_minutes > 0 else 0
            
            result = MTTRTestResult(
                incident_name=f"{scenario['name']}_incident_{i+1}",
                incident_type=incident_config['type'],
                detection_time_seconds=detection_elapsed,
                resolution_time_seconds=resolution_elapsed,
                total_recovery_time_seconds=total_elapsed,
                recovery_successful=resolution_time is not None,
                automated_resolution=resolution_time is not None,
                manual_intervention_required=resolution_time is None,
                improvement_over_baseline_percent=improvement_percent,
                meets_target=improvement_percent >= self.target_improvement_percent,
                details={
                    "description": f"Concurrent incident {i+1}: {incident_config['type']}",
                    "delay_seconds": incident_config['delay'],
                    "concurrent_scenario": scenario['name'],
                    "total_concurrent_incidents": len(scenario['incidents'])
                }
            )
            results.append(result)
        
        return results
    
    def _delayed_incident_injection(self, incident_config: Dict[str, Any], start_time: float, incident_index: int):
        """Inject incident after specified delay."""
        delay = incident_config.get('delay', 0)
        time.sleep(delay)
        
        # Generate and inject incident data
        incident_data = self.data_generator.generate_anomaly_scenario(incident_config['type'])
        self._inject_incident_data(incident_data)
        
        self.logger.info(f"Injected concurrent incident {incident_index + 1}: {incident_config['type']} (delay: {delay}s)")
    
    def _start_background_load(self, metrics_per_second: int, duration_minutes: int) -> threading.Thread:
        """Start background load generation."""
        def generate_load():
            end_time = time.time() + (duration_minutes * 60)
            while time.time() < end_time:
                # Generate batch of normal metrics
                normal_data = self.data_generator.generate_normal_metrics(duration_minutes=1)
                self._inject_incident_data(normal_data)
                time.sleep(60 / metrics_per_second)  # Control rate
        
        thread = threading.Thread(target=generate_load)
        thread.start()
        return thread
    
    def _inject_incident_data(self, data: List[Any]):
        """Inject incident data into the system."""
        test_file = f"/tmp/mttr_test_data_{int(time.time())}.json"
        with open(test_file, 'w') as f:
            json.dump([item.__dict__ if hasattr(item, '__dict__') else item for item in data], f)
    
    def _wait_for_incident_detection(self, incident_name: str) -> float:
        """Wait for incident detection and return detection time."""
        start_time = time.time()
        
        while time.time() - start_time < self.detection_timeout:
            try:
                ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
                response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=10)
                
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
                self.logger.debug(f"Error checking incident detection: {e}")
            
            time.sleep(5)
        
        return None
    
    def _wait_for_incident_resolution(self, expected_action: str) -> float:
        """Wait for incident resolution and return resolution time."""
        start_time = time.time()
        
        while time.time() - start_time < self.resolution_timeout:
            try:
                action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
                response = requests.get(f"{action_executor_url}/api/v1/actions", timeout=10)
                
                if response.status_code == 200:
                    actions = response.json()
                    # Look for recent completed actions
                    recent_actions = [
                        a for a in actions 
                        if (a.get("action_type") == expected_action and 
                            a.get("status") == "completed" and
                            self._is_recent_timestamp(a.get("timestamp"), minutes=10))
                    ]
                    if recent_actions:
                        return time.time()
            except Exception as e:
                self.logger.debug(f"Error checking incident resolution: {e}")
            
            time.sleep(10)
        
        return None
    
    def _verify_incident_recovery(self, incident_name: str) -> bool:
        """Verify that the incident has been fully recovered."""
        # Check system health after resolution
        try:
            # Verify all services are healthy
            services = [
                f"{self.config.get('ml_service_url', 'http://localhost:8000')}/health",
                f"{self.config.get('action_executor_url', 'http://localhost:8080')}/health",
                f"{self.config.get('api_gateway_url', 'http://localhost:3000')}/health"
            ]
            
            for service_url in services:
                response = requests.get(service_url, timeout=10)
                if response.status_code != 200:
                    return False
            
            # Check that no active anomalies remain
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            response = requests.get(f"{ml_service_url}/api/v1/anomalies/active", timeout=10)
            
            if response.status_code == 200:
                active_anomalies = response.json()
                return len(active_anomalies) == 0
            
            return True
        except Exception as e:
            self.logger.error(f"Error verifying incident recovery: {e}")
            return False
    
    def _get_current_anomalies(self) -> List[Dict[str, Any]]:
        """Get current anomalies from the system."""
        try:
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=10)
            
            if response.status_code == 200:
                return response.json()
        except Exception as e:
            self.logger.debug(f"Error getting current anomalies: {e}")
        
        return []
    
    def _get_current_actions(self) -> List[Dict[str, Any]]:
        """Get current actions from the system."""
        try:
            action_executor_url = self.config.get("action_executor_url", "http://localhost:8080")
            response = requests.get(f"{action_executor_url}/api/v1/actions", timeout=10)
            
            if response.status_code == 200:
                return response.json()
        except Exception as e:
            self.logger.debug(f"Error getting current actions: {e}")
        
        return []
    
    def _get_expected_action(self, incident_type: str) -> str:
        """Get expected action for incident type."""
        action_mapping = {
            "queue_depth_spike": "queue_rebalance",
            "memory_pressure": "node_restart",
            "connection_storm": "connection_throttle",
            "disk_space_low": "log_cleanup",
            "network_latency_spike": "network_optimization"
        }
        return action_mapping.get(incident_type, "unknown_action")
    
    def _is_recent_timestamp(self, timestamp_str: str, minutes: int = 5) -> bool:
        """Check if timestamp is recent."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= (minutes * 60)
        except:
            return False
    
    def _generate_mttr_report(self, incident_results: List[MTTRTestResult],
                            load_results: List[MTTRTestResult],
                            concurrent_results: List[MTTRTestResult],
                            improvement_results: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Generate comprehensive MTTR validation report."""
        
        # Combine all results
        all_results = incident_results + load_results + concurrent_results
        successful_results = [r for r in all_results if r.recovery_successful]
        
        # Calculate overall metrics
        if successful_results:
            avg_total_time = statistics.mean([r.total_recovery_time_seconds for r in successful_results])
            avg_detection_time = statistics.mean([r.detection_time_seconds for r in successful_results])
            avg_resolution_time = statistics.mean([r.resolution_time_seconds for r in successful_results])
            avg_improvement = statistics.mean([r.improvement_over_baseline_percent for r in successful_results])
            
            # Calculate percentiles
            total_times = [r.total_recovery_time_seconds for r in successful_results]
            p50_total_time = np.percentile(total_times, 50)
            p95_total_time = np.percentile(total_times, 95)
            p99_total_time = np.percentile(total_times, 99)
        else:
            avg_total_time = avg_detection_time = avg_resolution_time = avg_improvement = 0
            p50_total_time = p95_total_time = p99_total_time = 0
        
        # Calculate success rates
        total_tests = len(all_results)
        successful_tests = len(successful_results)
        success_rate = successful_tests / total_tests if total_tests > 0 else 0
        
        # Calculate target compliance
        target_compliant = sum(1 for r in successful_results if r.meets_target)
        target_compliance_rate = target_compliant / len(successful_results) if successful_results else 0
        
        return {
            "validation_timestamp": datetime.now().isoformat(),
            "summary": {
                "total_tests": total_tests,
                "successful_tests": successful_tests,
                "success_rate": success_rate,
                "avg_total_recovery_time_seconds": avg_total_time,
                "avg_total_recovery_time_minutes": avg_total_time / 60,
                "avg_detection_time_seconds": avg_detection_time,
                "avg_resolution_time_seconds": avg_resolution_time,
                "avg_improvement_over_baseline_percent": avg_improvement,
                "target_compliance_rate": target_compliance_rate,
                "p50_recovery_time_minutes": p50_total_time / 60,
                "p95_recovery_time_minutes": p95_total_time / 60,
                "p99_recovery_time_minutes": p99_total_time / 60
            },
            "targets": {
                "baseline_mttr_minutes": self.baseline_mttr_minutes,
                "target_mttr_minutes": self.target_mttr_minutes,
                "target_improvement_percent": self.target_improvement_percent,
                "detection_timeout_seconds": self.detection_timeout,
                "resolution_timeout_seconds": self.resolution_timeout
            },
            "requirements_compliance": {
                "mttr_improvement_60_percent": avg_improvement >= self.target_improvement_percent,
                "avg_mttr_under_target": (avg_total_time / 60) <= self.target_mttr_minutes,
                "success_rate_above_90_percent": success_rate >= 0.9,
                "target_compliance_above_80_percent": target_compliance_rate >= 0.8,
                "all_requirements_met": (
                    avg_improvement >= self.target_improvement_percent and
                    (avg_total_time / 60) <= self.target_mttr_minutes and
                    success_rate >= 0.9 and
                    target_compliance_rate >= 0.8
                )
            },
            "test_categories": {
                "incident_tests": {
                    "total": len(incident_results),
                    "successful": sum(1 for r in incident_results if r.recovery_successful),
                    "avg_mttr_minutes": statistics.mean([r.total_recovery_time_seconds / 60 for r in incident_results if r.recovery_successful]) if [r for r in incident_results if r.recovery_successful] else 0,
                    "results": [
                        {
                            "incident_name": r.incident_name,
                            "incident_type": r.incident_type,
                            "total_time_minutes": r.total_recovery_time_seconds / 60,
                            "improvement_percent": r.improvement_over_baseline_percent,
                            "meets_target": r.meets_target,
                            "recovery_successful": r.recovery_successful
                        }
                        for r in incident_results
                    ]
                },
                "load_tests": {
                    "total": len(load_results),
                    "successful": sum(1 for r in load_results if r.recovery_successful),
                    "avg_mttr_minutes": statistics.mean([r.total_recovery_time_seconds / 60 for r in load_results if r.recovery_successful]) if [r for r in load_results if r.recovery_successful] else 0,
                    "results": [
                        {
                            "incident_name": r.incident_name,
                            "load_context": r.details.get('load_context', {}),
                            "total_time_minutes": r.total_recovery_time_seconds / 60,
                            "improvement_percent": r.improvement_over_baseline_percent,
                            "meets_target": r.meets_target,
                            "recovery_successful": r.recovery_successful
                        }
                        for r in load_results
                    ]
                },
                "concurrent_tests": {
                    "total": len(concurrent_results),
                    "successful": sum(1 for r in concurrent_results if r.recovery_successful),
                    "avg_mttr_minutes": statistics.mean([r.total_recovery_time_seconds / 60 for r in concurrent_results if r.recovery_successful]) if [r for r in concurrent_results if r.recovery_successful] else 0,
                    "results": [
                        {
                            "incident_name": r.incident_name,
                            "concurrent_scenario": r.details.get('concurrent_scenario', ''),
                            "total_time_minutes": r.total_recovery_time_seconds / 60,
                            "improvement_percent": r.improvement_over_baseline_percent,
                            "meets_target": r.meets_target,
                            "recovery_successful": r.recovery_successful
                        }
                        for r in concurrent_results
                    ]
                }
            },
            "improvement_trends": improvement_results,
            "detailed_results": [
                {
                    "incident_name": r.incident_name,
                    "incident_type": r.incident_type,
                    "detection_time_seconds": r.detection_time_seconds,
                    "resolution_time_seconds": r.resolution_time_seconds,
                    "total_recovery_time_seconds": r.total_recovery_time_seconds,
                    "total_recovery_time_minutes": r.total_recovery_time_seconds / 60,
                    "recovery_successful": r.recovery_successful,
                    "automated_resolution": r.automated_resolution,
                    "manual_intervention_required": r.manual_intervention_required,
                    "improvement_over_baseline_percent": r.improvement_over_baseline_percent,
                    "meets_target": r.meets_target,
                    "details": r.details
                }
                for r in all_results
            ]
        }


def main():
    """Main execution for MTTR validation."""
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
            "ml_service_url": "http://localhost:8000",
            "action_executor_url": "http://localhost:8080",
            "api_gateway_url": "http://localhost:3000"
        }
    
    # Run MTTR validation
    validator = MTTRValidator(config)
    report = validator.run_comprehensive_mttr_validation()
    
    # Save report
    report_file = f"mttr_validation_report_{int(time.time())}.json"
    with open(report_file, 'w') as f:
        json.dump(report, f, indent=2)
    
    # Print summary
    print(f"\n{'='*70}")
    print("MTTR VALIDATION REPORT")
    print(f"{'='*70}")
    
    summary = report["summary"]
    targets = report["targets"]
    compliance = report["requirements_compliance"]
    
    print(f"Total Tests: {summary['total_tests']}")
    print(f"Successful Tests: {summary['successful_tests']}")
    print(f"Success Rate: {summary['success_rate']:.2%}")
    print(f"Average MTTR: {summary['avg_total_recovery_time_minutes']:.1f} minutes")
    print(f"Target MTTR: {targets['target_mttr_minutes']:.1f} minutes")
    print(f"Baseline MTTR: {targets['baseline_mttr_minutes']:.1f} minutes")
    print(f"Average Improvement: {summary['avg_improvement_over_baseline_percent']:.1f}%")
    print(f"Target Improvement: {targets['target_improvement_percent']:.1f}%")
    print(f"Target Compliance Rate: {summary['target_compliance_rate']:.2%}")
    
    print(f"\nPercentile Analysis:")
    print(f"  P50 Recovery Time: {summary['p50_recovery_time_minutes']:.1f} minutes")
    print(f"  P95 Recovery Time: {summary['p95_recovery_time_minutes']:.1f} minutes")
    print(f"  P99 Recovery Time: {summary['p99_recovery_time_minutes']:.1f} minutes")
    
    print(f"\nRequirements Compliance:")
    print(f"  MTTR Improvement ≥60%: {'✓' if compliance['mttr_improvement_60_percent'] else '✗'}")
    print(f"  Avg MTTR Under Target: {'✓' if compliance['avg_mttr_under_target'] else '✗'}")
    print(f"  Success Rate ≥90%: {'✓' if compliance['success_rate_above_90_percent'] else '✗'}")
    print(f"  Target Compliance ≥80%: {'✓' if compliance['target_compliance_above_80_percent'] else '✗'}")
    print(f"  All Requirements Met: {'✓' if compliance['all_requirements_met'] else '✗'}")
    
    print(f"\nDetailed report saved to: {report_file}")
    print(f"{'='*70}")


if __name__ == "__main__":
    main()