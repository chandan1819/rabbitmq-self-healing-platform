#!/usr/bin/env python3
"""
Integration test runner for RabbitMQ anomaly detection system.
Orchestrates Docker Compose environment and runs comprehensive tests.
"""

import os
import sys
import time
import subprocess
import logging
import argparse
import json
from typing import List, Dict, Any


class IntegrationTestRunner:
    """Orchestrates integration testing environment and execution."""
    
    def __init__(self, config_file: str = None):
        self.logger = logging.getLogger(__name__)
        self.config = self._load_config(config_file)
        self.compose_file = "docker-compose.test.yml"
        self.test_environment_ready = False
        
    def _load_config(self, config_file: str) -> Dict[str, Any]:
        """Load test configuration."""
        default_config = {
            "services": [
                "rabbitmq-test-1",
                "rabbitmq-test-2", 
                "influxdb-test",
                "kafka-test",
                "data-collection-test",
                "ml-services-test",
                "decision-engine-test",
                "action-executor-test"
            ],
            "health_check_timeout": 300,
            "health_check_interval": 10,
            "test_timeout": 1800,
            "cleanup_on_failure": True,
            "generate_test_data": True
        }
        
        if config_file and os.path.exists(config_file):
            with open(config_file, 'r') as f:
                user_config = json.load(f)
                default_config.update(user_config)
        
        return default_config
    
    def setup_environment(self) -> bool:
        """Set up the test environment using Docker Compose."""
        self.logger.info("Setting up integration test environment...")
        
        try:
            # Stop any existing containers
            self._run_command(["docker-compose", "-f", self.compose_file, "down", "-v"])
            
            # Start the test environment
            self.logger.info("Starting Docker Compose services...")
            result = self._run_command([
                "docker-compose", "-f", self.compose_file, "up", "-d"
            ])
            
            if result.returncode != 0:
                self.logger.error("Failed to start Docker Compose services")
                return False
            
            # Wait for services to be healthy
            if not self._wait_for_services():
                self.logger.error("Services failed to become healthy")
                return False
            
            # Generate test data if configured
            if self.config.get("generate_test_data", True):
                self._generate_test_data()
            
            self.test_environment_ready = True
            self.logger.info("Test environment setup completed successfully")
            return True
            
        except Exception as e:
            self.logger.error(f"Failed to setup test environment: {str(e)}")
            return False
    
    def _wait_for_services(self) -> bool:
        """Wait for all services to become healthy."""
        self.logger.info("Waiting for services to become healthy...")
        
        timeout = self.config.get("health_check_timeout", 300)
        interval = self.config.get("health_check_interval", 10)
        start_time = time.time()
        
        health_checks = {
            "rabbitmq-test-1": self._check_rabbitmq_health,
            "influxdb-test": self._check_influxdb_health,
            "kafka-test": self._check_kafka_health
        }
        
        while time.time() - start_time < timeout:
            all_healthy = True
            
            for service, health_check in health_checks.items():
                if not health_check():
                    all_healthy = False
                    self.logger.info(f"Waiting for {service} to become healthy...")
                    break
            
            if all_healthy:
                self.logger.info("All services are healthy")
                return True
            
            time.sleep(interval)
        
        self.logger.error("Timeout waiting for services to become healthy")
        return False
    
    def _check_rabbitmq_health(self) -> bool:
        """Check RabbitMQ health."""
        try:
            result = self._run_command([
                "curl", "-f", "-u", "testuser:testpass",
                "http://localhost:15672/api/overview"
            ], capture_output=True)
            return result.returncode == 0
        except:
            return False
    
    def _check_influxdb_health(self) -> bool:
        """Check InfluxDB health."""
        try:
            result = self._run_command([
                "curl", "-f", "http://localhost:8086/health"
            ], capture_output=True)
            return result.returncode == 0
        except:
            return False
    
    def _check_kafka_health(self) -> bool:
        """Check Kafka health."""
        try:
            # Simple port check for Kafka
            import socket
            sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            result = sock.connect_ex(('localhost', 9092))
            sock.close()
            return result == 0
        except:
            return False
    
    def _generate_test_data(self):
        """Generate test data for integration tests."""
        self.logger.info("Generating test data...")
        
        try:
            # Run test data generator
            result = self._run_command([
                "python3", "utils/test_data_generator.py"
            ])
            
            if result.returncode == 0:
                self.logger.info("Test data generated successfully")
            else:
                self.logger.warning("Test data generation failed, continuing with tests")
                
        except Exception as e:
            self.logger.warning(f"Test data generation error: {str(e)}")
    
    def run_tests(self, test_suite: str = None, enable_comprehensive_validation: bool = False) -> bool:
        """Run integration tests."""
        if not self.test_environment_ready:
            self.logger.error("Test environment not ready")
            return False
        
        self.logger.info("Running integration tests...")
        
        try:
            # Run comprehensive validation if enabled
            if enable_comprehensive_validation:
                self.logger.info("Running comprehensive system validation...")
                validation_success = self._run_comprehensive_validation()
                if not validation_success:
                    self.logger.error("Comprehensive validation failed")
                    return False
            
            # Determine which tests to run
            if test_suite:
                test_files = [f"tests/{test_suite}"]
            else:
                test_files = [
                    "tests/test_end_to_end.py",
                    "tests/test_data_flow.py"
                ]
            
            # Run pytest with the specified test files
            cmd = ["python3", "-m", "pytest"] + test_files + [
                "-v",
                "--tb=short",
                "--junitxml=test_results.xml",
                f"--timeout={self.config.get('test_timeout', 1800)}"
            ]
            
            self.logger.info(f"Running command: {' '.join(cmd)}")
            result = self._run_command(cmd)
            
            if result.returncode == 0:
                self.logger.info("All integration tests passed")
                return True
            else:
                self.logger.error("Some integration tests failed")
                return False
                
        except Exception as e:
            self.logger.error(f"Failed to run integration tests: {str(e)}")
            return False
    
    def _run_comprehensive_validation(self) -> bool:
        """Run comprehensive system validation."""
        try:
            validation_script = os.path.join(os.path.dirname(__file__), "validation", "run_comprehensive_validation.py")
            validation_config = os.path.join(os.path.dirname(__file__), "validation", "validation_config.json")
            
            cmd = [
                "python3", validation_script,
                "--config", validation_config,
                "--output", "comprehensive_validation_report.json"
            ]
            
            self.logger.info("Running comprehensive validation...")
            result = self._run_command(cmd)
            
            return result.returncode == 0
            
        except Exception as e:
            self.logger.error(f"Failed to run comprehensive validation: {str(e)}")
            return False
    
    def cleanup_environment(self):
        """Clean up the test environment."""
        self.logger.info("Cleaning up test environment...")
        
        try:
            # Stop and remove containers
            self._run_command([
                "docker-compose", "-f", self.compose_file, "down", "-v"
            ])
            
            # Remove test data files
            test_files = [
                "test-data/normal_metrics.json",
                "test-data/queue_spike_metrics.json",
                "test-data/memory_pressure_metrics.json",
                "test-data/connection_storm_metrics.json",
                "test-data/normal_logs.json",
                "test-data/error_logs.json"
            ]
            
            for file_path in test_files:
                if os.path.exists(file_path):
                    os.remove(file_path)
            
            self.logger.info("Test environment cleanup completed")
            
        except Exception as e:
            self.logger.error(f"Failed to cleanup test environment: {str(e)}")
    
    def _run_command(self, cmd: List[str], capture_output: bool = False) -> subprocess.CompletedProcess:
        """Run a shell command."""
        if capture_output:
            return subprocess.run(cmd, capture_output=True, text=True)
        else:
            return subprocess.run(cmd)
    
    def generate_report(self):
        """Generate comprehensive test report."""
        self.logger.info("Generating test report...")
        
        report = {
            "test_run": {
                "timestamp": time.strftime("%Y-%m-%d %H:%M:%S"),
                "environment": "integration",
                "configuration": self.config
            },
            "results": {}
        }
        
        # Load individual test reports if they exist
        report_files = [
            "integration_test_report.json",
            "data_flow_test_report.json"
        ]
        
        for report_file in report_files:
            if os.path.exists(report_file):
                try:
                    with open(report_file, 'r') as f:
                        test_report = json.load(f)
                        report["results"][report_file] = test_report
                except Exception as e:
                    self.logger.warning(f"Failed to load report {report_file}: {str(e)}")
        
        # Save comprehensive report
        with open("comprehensive_test_report.json", 'w') as f:
            json.dump(report, f, indent=2)
        
        self.logger.info("Test report generated: comprehensive_test_report.json")


def main():
    """Main entry point for integration test runner."""
    parser = argparse.ArgumentParser(description="Run RabbitMQ anomaly detection integration tests")
    parser.add_argument("--config", help="Configuration file path")
    parser.add_argument("--test-suite", help="Specific test suite to run")
    parser.add_argument("--no-cleanup", action="store_true", help="Skip cleanup after tests")
    parser.add_argument("--setup-only", action="store_true", help="Only setup environment, don't run tests")
    parser.add_argument("--cleanup-only", action="store_true", help="Only cleanup environment")
    parser.add_argument("--verbose", "-v", action="store_true", help="Verbose logging")
    parser.add_argument("--comprehensive-validation", action="store_true", help="Enable comprehensive system validation")
    
    args = parser.parse_args()
    
    # Configure logging
    log_level = logging.DEBUG if args.verbose else logging.INFO
    logging.basicConfig(
        level=log_level,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )
    
    runner = IntegrationTestRunner(args.config)
    
    try:
        if args.cleanup_only:
            runner.cleanup_environment()
            return 0
        
        # Setup environment
        if not runner.setup_environment():
            logging.error("Failed to setup test environment")
            return 1
        
        if args.setup_only:
            logging.info("Environment setup completed. Use --cleanup-only to clean up.")
            return 0
        
        # Run tests
        success = runner.run_tests(args.test_suite, args.comprehensive_validation)
        
        # Generate report
        runner.generate_report()
        
        # Cleanup unless specified otherwise
        if not args.no_cleanup:
            runner.cleanup_environment()
        
        return 0 if success else 1
        
    except KeyboardInterrupt:
        logging.info("Test run interrupted by user")
        if not args.no_cleanup:
            runner.cleanup_environment()
        return 1
    except Exception as e:
        logging.error(f"Unexpected error: {str(e)}")
        if not args.no_cleanup:
            runner.cleanup_environment()
        return 1


if __name__ == "__main__":
    sys.exit(main())