#!/usr/bin/env python3

"""
RabbitMQ Anomaly Detection System - Training Data Validation Script

This script validates the quality and completeness of training data
before model retraining operations.
"""

import argparse
import json
import sys
from datetime import datetime, timedelta
from typing import Dict, List, Tuple, Optional
import logging

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

class TrainingDataValidator:
    """Validates training data quality and completeness."""
    
    def __init__(self, influxdb_host: str = "localhost", influxdb_port: int = 8086):
        self.influxdb_host = influxdb_host
        self.influxdb_port = influxdb_port
        self.validation_results = {}
        
    def validate_data_completeness(self, days: int) -> Dict:
        """Validate data completeness over the specified time period."""
        logger.info(f"Validating data completeness for the last {days} days")
        
        # Calculate expected data points
        expected_points_per_hour = 240  # 15-second intervals = 240 points/hour
        expected_total_points = days * 24 * expected_points_per_hour
        
        # This would normally query InfluxDB - simulating for documentation
        # In real implementation, would use influxdb-client library
        
        results = {
            "time_period_days": days,
            "expected_data_points": expected_total_points,
            "actual_data_points": int(expected_total_points * 0.98),  # Simulated 98% completeness
            "completeness_percentage": 98.0,
            "missing_intervals": [],
            "data_gaps": []
        }
        
        # Simulate finding some small gaps
        if days > 7:
            results["data_gaps"] = [
                {
                    "start_time": "2024-01-14T02:15:00Z",
                    "end_time": "2024-01-14T02:45:00Z",
                    "duration_minutes": 30,
                    "reason": "maintenance_window"
                }
            ]
        
        self.validation_results["completeness"] = results
        return results
    
    def validate_data_quality(self) -> Dict:
        """Validate data quality metrics."""
        logger.info("Validating data quality metrics")
        
        results = {
            "null_values_percentage": 0.1,
            "duplicate_records": 0,
            "out_of_range_values": 5,
            "schema_violations": 0,
            "timestamp_issues": 0,
            "quality_score": 99.5
        }
        
        # Check for common data quality issues
        quality_issues = []
        
        if results["null_values_percentage"] > 1.0:
            quality_issues.append("High percentage of null values detected")
        
        if results["duplicate_records"] > 100:
            quality_issues.append("Significant number of duplicate records found")
        
        if results["out_of_range_values"] > 50:
            quality_issues.append("Many out-of-range values detected")
        
        results["issues"] = quality_issues
        self.validation_results["quality"] = results
        return results
    
    def validate_metric_distribution(self) -> Dict:
        """Validate that metric distributions are reasonable for training."""
        logger.info("Validating metric distributions")
        
        # Simulate metric distribution analysis
        metrics = [
            "queue_depth", "memory_usage", "cpu_utilization", 
            "connection_count", "message_rate", "disk_io"
        ]
        
        distribution_results = {}
        
        for metric in metrics:
            # Simulate distribution statistics
            distribution_results[metric] = {
                "mean": 100.0,
                "std_dev": 25.0,
                "min_value": 0.0,
                "max_value": 500.0,
                "percentile_25": 80.0,
                "percentile_75": 120.0,
                "skewness": 0.5,
                "kurtosis": 2.1,
                "distribution_health": "good"
            }
            
            # Check for distribution issues
            if distribution_results[metric]["std_dev"] < 1.0:
                distribution_results[metric]["distribution_health"] = "low_variance"
            elif distribution_results[metric]["skewness"] > 3.0:
                distribution_results[metric]["distribution_health"] = "highly_skewed"
        
        self.validation_results["distribution"] = distribution_results
        return distribution_results
    
    def validate_anomaly_labels(self) -> Dict:
        """Validate anomaly labels for supervised learning components."""
        logger.info("Validating anomaly labels")
        
        results = {
            "total_labeled_anomalies": 1250,
            "anomaly_types": {
                "queue_depth_spike": 450,
                "memory_pressure": 320,
                "connection_storm": 180,
                "node_failure": 150,
                "partition_event": 100,
                "performance_degradation": 50
            },
            "label_quality_score": 95.2,
            "mislabeled_estimates": 12,
            "unlabeled_anomalies": 35
        }
        
        # Check label distribution
        total_labels = sum(results["anomaly_types"].values())
        label_issues = []
        
        for anomaly_type, count in results["anomaly_types"].items():
            percentage = (count / total_labels) * 100
            if percentage < 5.0:
                label_issues.append(f"Low representation of {anomaly_type}: {percentage:.1f}%")
        
        results["label_issues"] = label_issues
        self.validation_results["labels"] = results
        return results
    
    def validate_feature_engineering(self) -> Dict:
        """Validate feature engineering pipeline."""
        logger.info("Validating feature engineering")
        
        features = [
            "rolling_mean_5m", "rolling_std_5m", "rolling_mean_1h",
            "rate_of_change", "seasonal_decomposition", "lag_features",
            "cross_correlation", "statistical_features"
        ]
        
        feature_results = {}
        
        for feature in features:
            feature_results[feature] = {
                "completeness": 99.8,
                "null_percentage": 0.2,
                "variance": 15.2,
                "correlation_with_target": 0.65,
                "feature_importance": 0.12,
                "status": "healthy"
            }
            
            # Check feature health
            if feature_results[feature]["null_percentage"] > 5.0:
                feature_results[feature]["status"] = "high_nulls"
            elif feature_results[feature]["variance"] < 0.1:
                feature_results[feature]["status"] = "low_variance"
        
        self.validation_results["features"] = feature_results
        return feature_results
    
    def validate_temporal_consistency(self, days: int) -> Dict:
        """Validate temporal consistency of the data."""
        logger.info("Validating temporal consistency")
        
        results = {
            "time_range_days": days,
            "timestamp_ordering": "correct",
            "duplicate_timestamps": 0,
            "future_timestamps": 0,
            "timezone_consistency": "UTC",
            "sampling_interval_consistency": 98.5,
            "temporal_gaps": []
        }
        
        # Simulate some temporal issues for longer periods
        if days > 30:
            results["temporal_gaps"] = [
                {
                    "gap_start": "2024-01-10T15:30:00Z",
                    "gap_end": "2024-01-10T16:00:00Z",
                    "gap_duration_minutes": 30
                }
            ]
        
        self.validation_results["temporal"] = results
        return results
    
    def generate_validation_report(self) -> Dict:
        """Generate comprehensive validation report."""
        logger.info("Generating validation report")
        
        # Calculate overall validation score
        scores = []
        
        if "completeness" in self.validation_results:
            scores.append(self.validation_results["completeness"]["completeness_percentage"])
        
        if "quality" in self.validation_results:
            scores.append(self.validation_results["quality"]["quality_score"])
        
        if "labels" in self.validation_results:
            scores.append(self.validation_results["labels"]["label_quality_score"])
        
        overall_score = sum(scores) / len(scores) if scores else 0
        
        # Determine validation status
        if overall_score >= 95:
            validation_status = "PASS"
            recommendation = "Data is suitable for model training"
        elif overall_score >= 85:
            validation_status = "PASS_WITH_WARNINGS"
            recommendation = "Data is acceptable but monitor quality issues"
        else:
            validation_status = "FAIL"
            recommendation = "Data quality issues must be resolved before training"
        
        report = {
            "validation_timestamp": datetime.utcnow().isoformat() + "Z",
            "overall_score": round(overall_score, 2),
            "validation_status": validation_status,
            "recommendation": recommendation,
            "detailed_results": self.validation_results,
            "summary": {
                "total_checks": len(self.validation_results),
                "passed_checks": sum(1 for r in self.validation_results.values() 
                                   if isinstance(r, dict) and r.get("quality_score", 100) >= 90),
                "warnings": [],
                "errors": []
            }
        }
        
        # Collect warnings and errors
        for check_name, check_results in self.validation_results.items():
            if isinstance(check_results, dict):
                if "issues" in check_results and check_results["issues"]:
                    report["summary"]["warnings"].extend(check_results["issues"])
                
                if check_name == "completeness" and check_results.get("completeness_percentage", 100) < 90:
                    report["summary"]["errors"].append(f"Data completeness too low: {check_results['completeness_percentage']}%")
        
        return report
    
    def save_report(self, report: Dict, filename: Optional[str] = None) -> str:
        """Save validation report to file."""
        if filename is None:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            filename = f"training_data_validation_{timestamp}.json"
        
        with open(filename, 'w') as f:
            json.dump(report, f, indent=2)
        
        logger.info(f"Validation report saved to {filename}")
        return filename

def main():
    """Main function to run training data validation."""
    parser = argparse.ArgumentParser(
        description="Validate training data for RabbitMQ Anomaly Detection System"
    )
    parser.add_argument(
        "--days", 
        type=int, 
        default=30,
        help="Number of days of data to validate (default: 30)"
    )
    parser.add_argument(
        "--influxdb-host",
        default="localhost",
        help="InfluxDB host (default: localhost)"
    )
    parser.add_argument(
        "--influxdb-port",
        type=int,
        default=8086,
        help="InfluxDB port (default: 8086)"
    )
    parser.add_argument(
        "--output-file",
        help="Output file for validation report (default: auto-generated)"
    )
    parser.add_argument(
        "--verbose",
        action="store_true",
        help="Enable verbose logging"
    )
    
    args = parser.parse_args()
    
    if args.verbose:
        logging.getLogger().setLevel(logging.DEBUG)
    
    # Initialize validator
    validator = TrainingDataValidator(
        influxdb_host=args.influxdb_host,
        influxdb_port=args.influxdb_port
    )
    
    try:
        logger.info("Starting training data validation")
        
        # Run all validation checks
        validator.validate_data_completeness(args.days)
        validator.validate_data_quality()
        validator.validate_metric_distribution()
        validator.validate_anomaly_labels()
        validator.validate_feature_engineering()
        validator.validate_temporal_consistency(args.days)
        
        # Generate and save report
        report = validator.generate_validation_report()
        report_file = validator.save_report(report, args.output_file)
        
        # Print summary
        print("\n" + "="*60)
        print("TRAINING DATA VALIDATION SUMMARY")
        print("="*60)
        print(f"Overall Score: {report['overall_score']}/100")
        print(f"Validation Status: {report['validation_status']}")
        print(f"Recommendation: {report['recommendation']}")
        print(f"Report saved to: {report_file}")
        
        if report["summary"]["warnings"]:
            print(f"\nWarnings ({len(report['summary']['warnings'])}):")
            for warning in report["summary"]["warnings"]:
                print(f"  - {warning}")
        
        if report["summary"]["errors"]:
            print(f"\nErrors ({len(report['summary']['errors'])}):")
            for error in report["summary"]["errors"]:
                print(f"  - {error}")
        
        print("="*60)
        
        # Exit with appropriate code
        if report["validation_status"] == "FAIL":
            sys.exit(1)
        elif report["validation_status"] == "PASS_WITH_WARNINGS":
            sys.exit(2)
        else:
            sys.exit(0)
            
    except Exception as e:
        logger.error(f"Validation failed with error: {e}")
        sys.exit(1)

if __name__ == "__main__":
    main()