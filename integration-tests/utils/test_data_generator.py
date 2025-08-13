#!/usr/bin/env python3
"""
Test data generation utilities for integration testing.
Generates realistic RabbitMQ metrics and log data for testing scenarios.
"""

import json
import random
import time
from datetime import datetime, timedelta
from typing import Dict, List, Any, Optional
import numpy as np
from dataclasses import dataclass, asdict


@dataclass
class MetricData:
    """Represents a single metric data point."""
    timestamp: str
    node_id: str
    metric_type: str
    queue_name: Optional[str]
    value: float
    tags: Dict[str, str]


@dataclass
class LogEntry:
    """Represents a single log entry."""
    timestamp: str
    level: str
    node_id: str
    message: str
    component: str


class TestDataGenerator:
    """Generates test data for RabbitMQ monitoring scenarios."""
    
    def __init__(self):
        self.nodes = ["rabbit@rabbit-test-1", "rabbit@rabbit-test-2"]
        self.queues = [
            "orders.processing", "orders.completed", "notifications.email",
            "notifications.sms", "analytics.events", "user.registrations"
        ]
        self.metric_types = [
            "queue_depth", "message_rate", "consumer_count", "memory_usage",
            "disk_usage", "connection_count", "channel_count"
        ]
        
    def generate_normal_metrics(self, duration_minutes: int = 60, 
                              interval_seconds: int = 15) -> List[MetricData]:
        """Generate normal operating metrics."""
        metrics = []
        start_time = datetime.now() - timedelta(minutes=duration_minutes)
        
        for i in range(0, duration_minutes * 60, interval_seconds):
            timestamp = start_time + timedelta(seconds=i)
            
            for node in self.nodes:
                for queue in self.queues:
                    # Generate realistic queue depth (normal distribution)
                    queue_depth = max(0, int(np.random.normal(500, 100)))
                    metrics.append(MetricData(
                        timestamp=timestamp.isoformat(),
                        node_id=node,
                        metric_type="queue_depth",
                        queue_name=queue,
                        value=queue_depth,
                        tags={"cluster": "test", "environment": "integration"}
                    ))
                    
                    # Generate message rate
                    message_rate = max(0, np.random.normal(50, 10))
                    metrics.append(MetricData(
                        timestamp=timestamp.isoformat(),
                        node_id=node,
                        metric_type="message_rate",
                        queue_name=queue,
                        value=message_rate,
                        tags={"cluster": "test", "environment": "integration"}
                    ))
                
                # Generate node-level metrics
                memory_usage = np.random.normal(60, 5)  # 60% average
                metrics.append(MetricData(
                    timestamp=timestamp.isoformat(),
                    node_id=node,
                    metric_type="memory_usage",
                    queue_name=None,
                    value=memory_usage,
                    tags={"cluster": "test", "environment": "integration"}
                ))
                
                connection_count = max(0, int(np.random.normal(100, 20)))
                metrics.append(MetricData(
                    timestamp=timestamp.isoformat(),
                    node_id=node,
                    metric_type="connection_count",
                    queue_name=None,
                    value=connection_count,
                    tags={"cluster": "test", "environment": "integration"}
                ))
        
        return metrics
    
    def generate_anomaly_scenario(self, scenario_type: str) -> List[MetricData]:
        """Generate metrics for specific anomaly scenarios."""
        metrics = []
        start_time = datetime.now()
        
        if scenario_type == "queue_depth_spike":
            # Simulate sudden queue depth increase
            for i in range(0, 300, 15):  # 5 minutes of data
                timestamp = start_time + timedelta(seconds=i)
                
                for node in self.nodes:
                    for queue in self.queues:
                        if queue == "orders.processing" and i > 60:  # Spike after 1 minute
                            queue_depth = 5000 + random.randint(0, 1000)
                        else:
                            queue_depth = max(0, int(np.random.normal(500, 100)))
                        
                        metrics.append(MetricData(
                            timestamp=timestamp.isoformat(),
                            node_id=node,
                            metric_type="queue_depth",
                            queue_name=queue,
                            value=queue_depth,
                            tags={"cluster": "test", "environment": "integration"}
                        ))
        
        elif scenario_type == "memory_pressure":
            # Simulate memory pressure scenario
            for i in range(0, 600, 15):  # 10 minutes of data
                timestamp = start_time + timedelta(seconds=i)
                
                for node in self.nodes:
                    if node == "rabbit@rabbit-test-1" and i > 120:  # Pressure after 2 minutes
                        memory_usage = min(95, 80 + (i - 120) * 0.1)
                    else:
                        memory_usage = np.random.normal(60, 5)
                    
                    metrics.append(MetricData(
                        timestamp=timestamp.isoformat(),
                        node_id=node,
                        metric_type="memory_usage",
                        queue_name=None,
                        value=memory_usage,
                        tags={"cluster": "test", "environment": "integration"}
                    ))
        
        elif scenario_type == "connection_storm":
            # Simulate connection storm
            for i in range(0, 180, 15):  # 3 minutes of data
                timestamp = start_time + timedelta(seconds=i)
                
                for node in self.nodes:
                    if i > 30:  # Storm after 30 seconds
                        connection_count = 1000 + random.randint(0, 500)
                    else:
                        connection_count = max(0, int(np.random.normal(100, 20)))
                    
                    metrics.append(MetricData(
                        timestamp=timestamp.isoformat(),
                        node_id=node,
                        metric_type="connection_count",
                        queue_name=None,
                        value=connection_count,
                        tags={"cluster": "test", "environment": "integration"}
                    ))
        
        return metrics
    
    def generate_log_entries(self, scenario_type: str = "normal") -> List[LogEntry]:
        """Generate log entries for different scenarios."""
        logs = []
        start_time = datetime.now()
        
        if scenario_type == "normal":
            # Generate normal operational logs
            for i in range(0, 300, 30):  # 5 minutes, every 30 seconds
                timestamp = start_time + timedelta(seconds=i)
                
                for node in self.nodes:
                    logs.append(LogEntry(
                        timestamp=timestamp.isoformat(),
                        level="INFO",
                        node_id=node,
                        message="Connection accepted from 192.168.1.100:45678",
                        component="connection"
                    ))
                    
                    logs.append(LogEntry(
                        timestamp=timestamp.isoformat(),
                        level="INFO",
                        node_id=node,
                        message="Queue 'orders.processing' declared",
                        component="queue"
                    ))
        
        elif scenario_type == "error_scenario":
            # Generate error logs
            for i in range(0, 180, 15):  # 3 minutes
                timestamp = start_time + timedelta(seconds=i)
                
                logs.append(LogEntry(
                    timestamp=timestamp.isoformat(),
                    level="ERROR",
                    node_id="rabbit@rabbit-test-1",
                    message="Memory alarm set - insufficient free memory",
                    component="alarm"
                ))
                
                logs.append(LogEntry(
                    timestamp=timestamp.isoformat(),
                    level="WARN",
                    node_id="rabbit@rabbit-test-1",
                    message="High memory watermark set to 0.6 of available memory",
                    component="memory"
                ))
        
        return logs
    
    def save_metrics_to_file(self, metrics: List[MetricData], filename: str):
        """Save metrics to JSON file."""
        with open(filename, 'w') as f:
            json.dump([asdict(metric) for metric in metrics], f, indent=2)
    
    def save_logs_to_file(self, logs: List[LogEntry], filename: str):
        """Save logs to JSON file."""
        with open(filename, 'w') as f:
            json.dump([asdict(log) for log in logs], f, indent=2)


def main():
    """Generate test data files for integration testing."""
    generator = TestDataGenerator()
    
    # Generate normal metrics
    normal_metrics = generator.generate_normal_metrics(duration_minutes=30)
    generator.save_metrics_to_file(normal_metrics, "test-data/normal_metrics.json")
    
    # Generate anomaly scenarios
    queue_spike_metrics = generator.generate_anomaly_scenario("queue_depth_spike")
    generator.save_metrics_to_file(queue_spike_metrics, "test-data/queue_spike_metrics.json")
    
    memory_pressure_metrics = generator.generate_anomaly_scenario("memory_pressure")
    generator.save_metrics_to_file(memory_pressure_metrics, "test-data/memory_pressure_metrics.json")
    
    connection_storm_metrics = generator.generate_anomaly_scenario("connection_storm")
    generator.save_metrics_to_file(connection_storm_metrics, "test-data/connection_storm_metrics.json")
    
    # Generate log entries
    normal_logs = generator.generate_log_entries("normal")
    generator.save_logs_to_file(normal_logs, "test-data/normal_logs.json")
    
    error_logs = generator.generate_log_entries("error_scenario")
    generator.save_logs_to_file(error_logs, "test-data/error_logs.json")
    
    print("Test data generated successfully!")


if __name__ == "__main__":
    main()