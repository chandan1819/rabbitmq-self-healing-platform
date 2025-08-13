#!/usr/bin/env python3
"""
Detection accuracy and false positive rate validation script.
Comprehensive testing of ML model performance against requirements.
"""

import os
import sys
import time
import json
import logging
import statistics
from datetime import datetime, timedelta
from typing import Dict, List, Any, Tuple
from dataclasses import dataclass
import requests
import numpy as np

# Add utils to path
sys.path.append(os.path.join(os.path.dirname(__file__), '..', 'utils'))
from test_data_generator import TestDataGenerator, MetricData
from test_validator import SystemValidator, ValidationResult


@dataclass
class AccuracyTestResult:
    """Result of an accuracy test."""
    scenario_name: str
    expected_detection: bool
    actual_detection: bool
    detection_time_seconds: float
    confidence_score: float
    anomaly_details: Dict[str, Any]
    correct_prediction: bool


@dataclass
class FalsePositiveTestResult:
    """Result of a false positive test."""
    test_period: int
    duration_minutes: int
    false_positive_detected: bool
    detection_time_seconds: float
    anomaly_details: Dict[str, Any]


class AccuracyValidator:
    """Validates detection accuracy and false positive rates."""
    
    def __init__(self, config: Dict[str, str]):
        self.config = config
        self.logger = logging.getLogger(__name__)
        self.data_generator = TestDataGenerator()
        
        # Target metrics from requirements
        self.target_accuracy = 0.95  # 95% accuracy requirement
        self.target_fp_rate = 0.05   # 5% false positive rate requirement
        
    def run_comprehensive_accuracy_validation(self) -> Dict[str, Any]:
        """Run comprehensive accuracy and false positive validation."""
        self.logger.info("Starting comprehensive accuracy validation...")
        
        # 1. Test detection accuracy with known anomaly scenarios
        accuracy_results = self._test_detection_accuracy()
        
        # 2. Test false positive rates with normal operations
        fp_results = self._test_false_positive_rates()
        
        # 3. Test edge cases and boundary conditions
        edge_case_results = self._test_edge_cases()
        
        # 4. Test model confidence and uncertainty
        confidence_results = self._test_model_confidence()
        
        # 5. Generate comprehensive report
        return self._generate_accuracy_report(
            accuracy_results, fp_results, edge_case_results, confidence_results
        )
    
    def _test_detection_accuracy(self) -> List[AccuracyTestResult]:
        """Test detection accuracy with various anomaly scenarios."""
        self.logger.info("Testing detection accuracy...")
        results = []
        
        # Define comprehensive test scenarios
        test_scenarios = [
            # High severity anomalies (should always be detected)
            {
                "name": "severe_queue_depth_spike",
                "type": "queue_depth_spike",
                "severity": "critical",
                "expected_detection": True,
                "description": "Queue depth exceeds normal by 500%"
            },
            {
                "name": "critical_memory_pressure",
                "type": "memory_pressure", 
                "severity": "critical",
                "expected_detection": True,
                "description": "Memory usage above 90%"
            },
            {
                "name": "massive_connection_storm",
                "type": "connection_storm",
                "severity": "critical", 
                "expected_detection": True,
                "description": "Connection rate 10x normal"
            },
            
            # Medium severity anomalies (should be detected)
            {
                "name": "moderate_queue_buildup",
                "type": "queue_depth_spike",
                "severity": "medium",
                "expected_detection": True,
                "description": "Queue depth 200% of normal"
            },
            {
                "name": "elevated_memory_usage",
                "type": "memory_pressure",
                "severity": "medium", 
                "expected_detection": True,
                "description": "Memory usage 80-85%"
            },
            {
                "name": "high_connection_rate",
                "type": "connection_storm",
                "severity": "medium",
                "expected_detection": True,
                "description": "Connection rate 3x normal"
            },
            
            # Low severity anomalies (may or may not be detected)
            {
                "name": "minor_queue_increase",
                "type": "queue_depth_spike",
                "severity": "low",
                "expected_detection": True,
                "description": "Queue depth 150% of normal"
            },
            {
                "name": "slight_memory_increase",
                "type": "memory_pressure",
                "severity": "low",
                "expected_detection": True,
                "description": "Memory usage 70-75%"
            },
            
            # Normal operations (should not be detected)
            {
                "name": "normal_operations_1",
                "type": "normal",
                "severity": "none",
                "expected_detection": False,
                "description": "Normal cluster operations"
            },
            {
                "name": "normal_operations_2", 
                "type": "normal",
                "severity": "none",
                "expected_detection": False,
                "description": "Normal cluster operations with slight variation"
            },
            {
                "name": "normal_operations_3",
                "type": "normal", 
                "severity": "none",
                "expected_detection": False,
                "description": "Normal cluster operations during quiet period"
            }
        ]
        
        for scenario in test_scenarios:
            self.logger.info(f"Testing scenario: {scenario['name']}")
            
            # Generate test data for scenario
            test_data = self._generate_scenario_data(scenario)
            
            # Inject test data into system
            self._inject_test_data(test_data)
            
            # Wait for processing and detection
            detection_result = self._wait_and_check_detection(
                scenario['name'], 
                timeout=120
            )
            
            # Create test result
            result = AccuracyTestResult(
                scenario_name=scenario['name'],
                expected_detection=scenario['expected_detection'],
                actual_detection=detection_result['detected'],
                detection_time_seconds=detection_result['detection_time'],
                confidence_score=detection_result['confidence'],
                anomaly_details=detection_result['details'],
                correct_prediction=(scenario['expected_detection'] == detection_result['detected'])
            )
            results.append(result)
            
            self.logger.info(
                f"Scenario {scenario['name']}: Expected={scenario['expected_detection']}, "
                f"Actual={detection_result['detected']}, Correct={result.correct_prediction}"
            )
            
            # Wait between scenarios to avoid interference
            time.sleep(30)
        
        return results
    
    def _test_false_positive_rates(self) -> List[FalsePositiveTestResult]:
        """Test false positive rates with extended normal operations."""
        self.logger.info("Testing false positive rates...")
        results = []
        
        # Run multiple periods of normal operations
        test_periods = 20  # Test 20 different normal operation periods
        period_duration = 15  # 15 minutes each
        
        for period in range(test_periods):
            self.logger.info(f"Testing normal operation period {period + 1}/{test_periods}")
            
            # Generate normal operation data
            normal_data = self._generate_extended_normal_data(period_duration)
            
            # Inject normal data
            start_time = time.time()
            self._inject_test_data(normal_data)
            
            # Monitor for false positive detections
            detection_result = self._monitor_for_false_positives(
                period, 
                duration_minutes=period_duration
            )
            
            result = FalsePositiveTestResult(
                test_period=period + 1,
                duration_minutes=period_duration,
                false_positive_detected=detection_result['detected'],
                detection_time_seconds=detection_result['detection_time'],
                anomaly_details=detection_result['details']
            )
            results.append(result)
            
            if detection_result['detected']:
                self.logger.warning(f"False positive detected in period {period + 1}")
            
            # Wait between periods
            time.sleep(60)
        
        return results
    
    def _test_edge_cases(self) -> List[AccuracyTestResult]:
        """Test edge cases and boundary conditions."""
        self.logger.info("Testing edge cases...")
        results = []
        
        edge_cases = [
            {
                "name": "threshold_boundary_above",
                "type": "boundary_test",
                "expected_detection": True,
                "description": "Metric just above detection threshold"
            },
            {
                "name": "threshold_boundary_below",
                "type": "boundary_test", 
                "expected_detection": False,
                "description": "Metric just below detection threshold"
            },
            {
                "name": "rapid_fluctuation",
                "type": "fluctuation_test",
                "expected_detection": True,
                "description": "Rapid metric fluctuations"
            },
            {
                "name": "gradual_drift",
                "type": "drift_test",
                "expected_detection": True,
                "description": "Gradual metric drift over time"
            },
            {
                "name": "intermittent_spikes",
                "type": "intermittent_test",
                "expected_detection": True,
                "description": "Intermittent anomaly spikes"
            },
            {
                "name": "seasonal_pattern",
                "type": "seasonal_test",
                "expected_detection": False,
                "description": "Normal seasonal pattern variation"
            }
        ]
        
        for case in edge_cases:
            self.logger.info(f"Testing edge case: {case['name']}")
            
            # Generate edge case data
            test_data = self._generate_edge_case_data(case)
            
            # Inject and test
            self._inject_test_data(test_data)
            detection_result = self._wait_and_check_detection(case['name'], timeout=120)
            
            result = AccuracyTestResult(
                scenario_name=case['name'],
                expected_detection=case['expected_detection'],
                actual_detection=detection_result['detected'],
                detection_time_seconds=detection_result['detection_time'],
                confidence_score=detection_result['confidence'],
                anomaly_details=detection_result['details'],
                correct_prediction=(case['expected_detection'] == detection_result['detected'])
            )
            results.append(result)
            
            time.sleep(45)
        
        return results
    
    def _test_model_confidence(self) -> List[Dict[str, Any]]:
        """Test model confidence scores and uncertainty quantification."""
        self.logger.info("Testing model confidence...")
        results = []
        
        confidence_scenarios = [
            {
                "name": "high_confidence_anomaly",
                "type": "clear_anomaly",
                "expected_confidence": "high",
                "description": "Clear, unambiguous anomaly"
            },
            {
                "name": "medium_confidence_anomaly",
                "type": "moderate_anomaly", 
                "expected_confidence": "medium",
                "description": "Moderate anomaly with some ambiguity"
            },
            {
                "name": "low_confidence_anomaly",
                "type": "subtle_anomaly",
                "expected_confidence": "low",
                "description": "Subtle anomaly near threshold"
            },
            {
                "name": "high_confidence_normal",
                "type": "clear_normal",
                "expected_confidence": "high",
                "description": "Clearly normal operations"
            }
        ]
        
        for scenario in confidence_scenarios:
            self.logger.info(f"Testing confidence scenario: {scenario['name']}")
            
            # Generate scenario data
            test_data = self._generate_confidence_test_data(scenario)
            
            # Inject and get confidence scores
            self._inject_test_data(test_data)
            confidence_result = self._get_model_confidence_scores(scenario['name'])
            
            results.append({
                "scenario": scenario['name'],
                "expected_confidence": scenario['expected_confidence'],
                "actual_confidence_score": confidence_result['confidence'],
                "confidence_category": confidence_result['category'],
                "uncertainty_metrics": confidence_result['uncertainty'],
                "description": scenario['description']
            })
            
            time.sleep(30)
        
        return results
    
    def _generate_scenario_data(self, scenario: Dict[str, Any]) -> List[MetricData]:
        """Generate test data for a specific scenario."""
        if scenario['type'] == 'normal':
            return self.data_generator.generate_normal_metrics(duration_minutes=10)
        else:
            # Generate anomaly scenario with specified severity
            base_data = self.data_generator.generate_anomaly_scenario(scenario['type'])
            
            # Adjust severity if needed
            if scenario['severity'] == 'critical':
                # Amplify anomaly values
                for metric in base_data:
                    if metric.metric_type in ['queue_depth', 'connection_count']:
                        metric.value *= 2.0
                    elif metric.metric_type == 'memory_usage':
                        metric.value = min(95.0, metric.value * 1.5)
            elif scenario['severity'] == 'low':
                # Reduce anomaly values
                for metric in base_data:
                    if metric.metric_type in ['queue_depth', 'connection_count']:
                        metric.value *= 0.7
                    elif metric.metric_type == 'memory_usage':
                        metric.value = min(75.0, metric.value * 0.8)
            
            return base_data
    
    def _generate_extended_normal_data(self, duration_minutes: int) -> List[MetricData]:
        """Generate extended normal operation data."""
        return self.data_generator.generate_normal_metrics(
            duration_minutes=duration_minutes,
            interval_seconds=30
        )
    
    def _generate_edge_case_data(self, case: Dict[str, Any]) -> List[MetricData]:
        """Generate data for edge case testing."""
        base_data = self.data_generator.generate_normal_metrics(duration_minutes=5)
        
        if case['type'] == 'boundary_test':
            # Create data right at detection boundaries
            for i, metric in enumerate(base_data):
                if metric.metric_type == 'queue_depth' and i % 10 == 0:
                    if case['name'] == 'threshold_boundary_above':
                        metric.value = 1500  # Just above typical threshold
                    else:
                        metric.value = 1400  # Just below typical threshold
        
        elif case['type'] == 'fluctuation_test':
            # Create rapid fluctuations
            for i, metric in enumerate(base_data):
                if metric.metric_type == 'queue_depth':
                    metric.value = 500 + (500 * np.sin(i * 0.5))  # Rapid oscillation
        
        elif case['type'] == 'drift_test':
            # Create gradual drift
            for i, metric in enumerate(base_data):
                if metric.metric_type == 'memory_usage':
                    metric.value = 60 + (i * 0.5)  # Gradual increase
        
        elif case['type'] == 'intermittent_test':
            # Create intermittent spikes
            for i, metric in enumerate(base_data):
                if metric.metric_type == 'queue_depth' and i % 20 == 0:
                    metric.value = 3000  # Intermittent spike
        
        return base_data
    
    def _generate_confidence_test_data(self, scenario: Dict[str, Any]) -> List[MetricData]:
        """Generate data for confidence testing."""
        if scenario['type'] == 'clear_anomaly':
            # Generate very obvious anomaly
            data = self.data_generator.generate_anomaly_scenario('queue_depth_spike')
            for metric in data:
                if metric.metric_type == 'queue_depth':
                    metric.value *= 3.0  # Very clear anomaly
        
        elif scenario['type'] == 'moderate_anomaly':
            # Generate moderate anomaly
            data = self.data_generator.generate_anomaly_scenario('memory_pressure')
        
        elif scenario['type'] == 'subtle_anomaly':
            # Generate subtle anomaly
            data = self.data_generator.generate_normal_metrics(duration_minutes=5)
            for i, metric in enumerate(data):
                if metric.metric_type == 'queue_depth' and i > len(data) // 2:
                    metric.value *= 1.3  # Subtle increase
        
        else:  # clear_normal
            data = self.data_generator.generate_normal_metrics(duration_minutes=5)
        
        return data
    
    def _inject_test_data(self, data: List[MetricData]):
        """Inject test data into the system."""
        # Save data to temporary file for system to process
        test_file = f"/tmp/accuracy_test_data_{int(time.time())}.json"
        with open(test_file, 'w') as f:
            json.dump([
                {
                    "timestamp": metric.timestamp,
                    "node_id": metric.node_id,
                    "metric_type": metric.metric_type,
                    "queue_name": metric.queue_name,
                    "value": metric.value,
                    "tags": metric.tags
                }
                for metric in data
            ], f, indent=2)
        
        self.logger.debug(f"Injected {len(data)} data points via {test_file}")
    
    def _wait_and_check_detection(self, scenario_name: str, timeout: int = 120) -> Dict[str, Any]:
        """Wait for detection and return results."""
        start_time = time.time()
        
        while time.time() - start_time < timeout:
            try:
                ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
                response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=10)
                
                if response.status_code == 200:
                    anomalies = response.json()
                    
                    # Look for recent anomalies
                    recent_anomalies = [
                        a for a in anomalies 
                        if self._is_recent_timestamp(a.get("timestamp"), minutes=3)
                    ]
                    
                    if recent_anomalies:
                        # Get the most recent anomaly
                        latest_anomaly = max(recent_anomalies, key=lambda x: x.get("timestamp", ""))
                        
                        return {
                            "detected": True,
                            "detection_time": time.time() - start_time,
                            "confidence": latest_anomaly.get("confidence_score", 0.0),
                            "details": latest_anomaly
                        }
            
            except Exception as e:
                self.logger.debug(f"Error checking detection: {e}")
            
            time.sleep(5)
        
        return {
            "detected": False,
            "detection_time": 0.0,
            "confidence": 0.0,
            "details": {}
        }
    
    def _monitor_for_false_positives(self, period: int, duration_minutes: int) -> Dict[str, Any]:
        """Monitor for false positive detections during normal operations."""
        start_time = time.time()
        end_time = start_time + (duration_minutes * 60)
        
        while time.time() < end_time:
            try:
                ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
                response = requests.get(f"{ml_service_url}/api/v1/anomalies", timeout=10)
                
                if response.status_code == 200:
                    anomalies = response.json()
                    
                    # Look for anomalies during this monitoring period
                    period_anomalies = [
                        a for a in anomalies 
                        if self._is_timestamp_in_period(a.get("timestamp"), start_time, time.time())
                    ]
                    
                    if period_anomalies:
                        # False positive detected
                        latest_anomaly = max(period_anomalies, key=lambda x: x.get("timestamp", ""))
                        
                        return {
                            "detected": True,
                            "detection_time": time.time() - start_time,
                            "details": latest_anomaly
                        }
            
            except Exception as e:
                self.logger.debug(f"Error monitoring false positives: {e}")
            
            time.sleep(30)  # Check every 30 seconds
        
        return {
            "detected": False,
            "detection_time": 0.0,
            "details": {}
        }
    
    def _get_model_confidence_scores(self, scenario_name: str) -> Dict[str, Any]:
        """Get model confidence scores for a scenario."""
        try:
            ml_service_url = self.config.get("ml_service_url", "http://localhost:8000")
            response = requests.get(f"{ml_service_url}/api/v1/model/confidence", timeout=10)
            
            if response.status_code == 200:
                confidence_data = response.json()
                
                confidence_score = confidence_data.get("confidence_score", 0.0)
                
                # Categorize confidence
                if confidence_score >= 0.8:
                    category = "high"
                elif confidence_score >= 0.5:
                    category = "medium"
                else:
                    category = "low"
                
                return {
                    "confidence": confidence_score,
                    "category": category,
                    "uncertainty": confidence_data.get("uncertainty_metrics", {})
                }
        
        except Exception as e:
            self.logger.debug(f"Error getting confidence scores: {e}")
        
        return {
            "confidence": 0.0,
            "category": "unknown",
            "uncertainty": {}
        }
    
    def _is_recent_timestamp(self, timestamp_str: str, minutes: int = 5) -> bool:
        """Check if timestamp is recent."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00'))
            return datetime.now().timestamp() - timestamp.timestamp() <= (minutes * 60)
        except:
            return False
    
    def _is_timestamp_in_period(self, timestamp_str: str, start_time: float, end_time: float) -> bool:
        """Check if timestamp is within a specific period."""
        try:
            timestamp = datetime.fromisoformat(timestamp_str.replace('Z', '+00:00')).timestamp()
            return start_time <= timestamp <= end_time
        except:
            return False
    
    def _generate_accuracy_report(self, accuracy_results: List[AccuracyTestResult],
                                fp_results: List[FalsePositiveTestResult],
                                edge_case_results: List[AccuracyTestResult],
                                confidence_results: List[Dict[str, Any]]) -> Dict[str, Any]:
        """Generate comprehensive accuracy validation report."""
        
        # Calculate accuracy metrics
        total_accuracy_tests = len(accuracy_results) + len(edge_case_results)
        correct_predictions = sum(1 for r in accuracy_results if r.correct_prediction) + \
                            sum(1 for r in edge_case_results if r.correct_prediction)
        overall_accuracy = correct_predictions / total_accuracy_tests if total_accuracy_tests > 0 else 0
        
        # Calculate precision, recall, F1
        true_positives = sum(1 for r in accuracy_results if r.expected_detection and r.actual_detection)
        false_positives = sum(1 for r in accuracy_results if not r.expected_detection and r.actual_detection)
        false_negatives = sum(1 for r in accuracy_results if r.expected_detection and not r.actual_detection)
        true_negatives = sum(1 for r in accuracy_results if not r.expected_detection and not r.actual_detection)
        
        precision = true_positives / (true_positives + false_positives) if (true_positives + false_positives) > 0 else 0
        recall = true_positives / (true_positives + false_negatives) if (true_positives + false_negatives) > 0 else 0
        f1_score = 2 * (precision * recall) / (precision + recall) if (precision + recall) > 0 else 0
        
        # Calculate false positive rate
        fp_detections = sum(1 for r in fp_results if r.false_positive_detected)
        fp_rate = fp_detections / len(fp_results) if fp_results else 0
        
        # Calculate average detection times
        detection_times = [r.detection_time_seconds for r in accuracy_results if r.actual_detection and r.detection_time_seconds > 0]
        avg_detection_time = statistics.mean(detection_times) if detection_times else 0
        
        # Calculate confidence metrics
        confidence_scores = [r['actual_confidence_score'] for r in confidence_results]
        avg_confidence = statistics.mean(confidence_scores) if confidence_scores else 0
        
        return {
            "validation_timestamp": datetime.now().isoformat(),
            "summary": {
                "overall_accuracy": overall_accuracy,
                "precision": precision,
                "recall": recall,
                "f1_score": f1_score,
                "false_positive_rate": fp_rate,
                "avg_detection_time_seconds": avg_detection_time,
                "avg_confidence_score": avg_confidence
            },
            "requirements_compliance": {
                "accuracy_target_95_percent": overall_accuracy >= self.target_accuracy,
                "fp_rate_target_5_percent": fp_rate <= self.target_fp_rate,
                "detection_time_under_30_seconds": avg_detection_time <= 30.0,
                "all_requirements_met": (
                    overall_accuracy >= self.target_accuracy and 
                    fp_rate <= self.target_fp_rate and 
                    avg_detection_time <= 30.0
                )
            },
            "detailed_metrics": {
                "confusion_matrix": {
                    "true_positives": true_positives,
                    "false_positives": false_positives,
                    "true_negatives": true_negatives,
                    "false_negatives": false_negatives
                },
                "accuracy_by_scenario": [
                    {
                        "scenario": r.scenario_name,
                        "expected": r.expected_detection,
                        "actual": r.actual_detection,
                        "correct": r.correct_prediction,
                        "detection_time": r.detection_time_seconds,
                        "confidence": r.confidence_score
                    }
                    for r in accuracy_results
                ],
                "edge_case_results": [
                    {
                        "scenario": r.scenario_name,
                        "expected": r.expected_detection,
                        "actual": r.actual_detection,
                        "correct": r.correct_prediction,
                        "detection_time": r.detection_time_seconds,
                        "confidence": r.confidence_score
                    }
                    for r in edge_case_results
                ],
                "false_positive_analysis": [
                    {
                        "period": r.test_period,
                        "duration_minutes": r.duration_minutes,
                        "false_positive": r.false_positive_detected,
                        "detection_time": r.detection_time_seconds
                    }
                    for r in fp_results
                ],
                "confidence_analysis": confidence_results
            },
            "test_statistics": {
                "total_accuracy_tests": total_accuracy_tests,
                "correct_predictions": correct_predictions,
                "total_fp_tests": len(fp_results),
                "false_positive_detections": fp_detections,
                "total_edge_case_tests": len(edge_case_results),
                "total_confidence_tests": len(confidence_results)
            }
        }


def main():
    """Main execution for accuracy validation."""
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
            "api_gateway_url": "http://localhost:3000"
        }
    
    # Run accuracy validation
    validator = AccuracyValidator(config)
    report = validator.run_comprehensive_accuracy_validation()
    
    # Save report
    report_file = f"accuracy_validation_report_{int(time.time())}.json"
    with open(report_file, 'w') as f:
        json.dump(report, f, indent=2)
    
    # Print summary
    print(f"\n{'='*70}")
    print("DETECTION ACCURACY VALIDATION REPORT")
    print(f"{'='*70}")
    
    summary = report["summary"]
    compliance = report["requirements_compliance"]
    
    print(f"Overall Accuracy: {summary['overall_accuracy']:.2%}")
    print(f"Precision: {summary['precision']:.2%}")
    print(f"Recall: {summary['recall']:.2%}")
    print(f"F1 Score: {summary['f1_score']:.3f}")
    print(f"False Positive Rate: {summary['false_positive_rate']:.2%}")
    print(f"Avg Detection Time: {summary['avg_detection_time_seconds']:.1f} seconds")
    print(f"Avg Confidence Score: {summary['avg_confidence_score']:.3f}")
    
    print(f"\nRequirements Compliance:")
    print(f"  Accuracy ≥95%: {'✓' if compliance['accuracy_target_95_percent'] else '✗'}")
    print(f"  False Positive Rate ≤5%: {'✓' if compliance['fp_rate_target_5_percent'] else '✗'}")
    print(f"  Detection Time ≤30s: {'✓' if compliance['detection_time_under_30_seconds'] else '✗'}")
    print(f"  All Requirements Met: {'✓' if compliance['all_requirements_met'] else '✗'}")
    
    print(f"\nDetailed report saved to: {report_file}")
    print(f"{'='*70}")


if __name__ == "__main__":
    main()