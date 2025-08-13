#!/usr/bin/env python3
"""
Metric load generator for performance testing.
Generates high-volume metric data to test system capacity.
"""

import asyncio
import json
import time
import random
import logging
from typing import Dict, List, Any
from dataclasses import dataclass, asdict
from datetime import datetime, timedelta
import aiohttp
import aiokafka
import numpy as np


@dataclass
class MetricLoadConfig:
    """Configuration for metric load generation."""
    metrics_per_second: int
    duration_minutes: int
    concurrent_producers: int
    queue_count: int
    ramp_up_minutes: int = 1


@dataclass
class LoadTestMetric:
    """Metric data structure for load testing."""
    timestamp: str
    node_id: str
    metric_type: str
    queue_name: str
    value: float
    tags: Dict[str, str]


class MetricLoadGenerator:
    """Generates high-volume metric loads for performance testing."""
    
    def __init__(self, config: MetricLoadConfig, kafka_brokers: str = "localhost:9092"):
        self.config = config
        self.kafka_brokers = kafka_brokers
        self.logger = logging.getLogger(__name__)
        
        # Test data configuration
        self.nodes = [f"rabbit@test-node-{i}" for i in range(1, 5)]
        self.queues = [f"test.queue.{i}" for i in range(1, config.queue_count + 1)]
        self.metric_types = [
            "queue_depth", "message_rate", "consumer_count", 
            "memory_usage", "disk_usage", "connection_count"
        ]
        
        # Performance tracking
        self.metrics_sent = 0
        self.errors = 0
        self.start_time = None
        self.latencies = []
        
    async def run_load_test(self) -> Dict[str, Any]:
        """Run the metric load test."""
        self.logger.info(f"Starting metric load test: {self.config.metrics_per_second} metrics/sec for {self.config.duration_minutes} minutes")
        
        self.start_time = time.time()
        
        # Create Kafka producer
        producer = aiokafka.AIOKafkaProducer(
            bootstrap_servers=self.kafka_brokers,
            value_serializer=lambda x: json.dumps(x).encode('utf-8')
        )
        
        try:
            await producer.start()
            
            # Create producer tasks
            tasks = []
            metrics_per_producer = self.config.metrics_per_second // self.config.concurrent_producers
            
            for i in range(self.config.concurrent_producers):
                task = asyncio.create_task(
                    self._producer_worker(producer, i, metrics_per_producer)
                )
                tasks.append(task)
            
            # Wait for all producers to complete
            await asyncio.gather(*tasks)
            
        finally:
            await producer.stop()
        
        return self._generate_results()
    
    async def _producer_worker(self, producer: aiokafka.AIOKafkaProducer, 
                             worker_id: int, metrics_per_second: int):
        """Worker that produces metrics at specified rate."""
        interval = 1.0 / metrics_per_second if metrics_per_second > 0 else 1.0
        end_time = self.start_time + (self.config.duration_minutes * 60)
        
        # Ramp up period
        ramp_up_end = self.start_time + (self.config.ramp_up_minutes * 60)
        
        while time.time() < end_time:
            current_time = time.time()
            
            # Calculate current rate based on ramp-up
            if current_time < ramp_up_end:
                ramp_progress = (current_time - self.start_time) / (self.config.ramp_up_minutes * 60)
                current_rate = int(metrics_per_second * ramp_progress)
            else:
                current_rate = metrics_per_second
            
            if current_rate > 0:
                # Generate and send metric
                metric = self._generate_metric()
                
                try:
                    send_start = time.time()
                    await producer.send("rabbitmq.metrics", asdict(metric))
                    send_end = time.time()
                    
                    self.metrics_sent += 1
                    self.latencies.append((send_end - send_start) * 1000)  # Convert to ms
                    
                except Exception as e:
                    self.errors += 1
                    self.logger.error(f"Error sending metric: {str(e)}")
            
            # Wait for next interval
            await asyncio.sleep(interval)
    
    def _generate_metric(self) -> LoadTestMetric:
        """Generate a single test metric."""
        now = datetime.now()
        
        # Add some randomness to timestamps to simulate real-world scenarios
        timestamp_offset = random.uniform(-5, 5)  # ±5 seconds
        metric_time = now + timedelta(seconds=timestamp_offset)
        
        node = random.choice(self.nodes)
        queue = random.choice(self.queues)
        metric_type = random.choice(self.metric_types)
        
        # Generate realistic values based on metric type
        if metric_type == "queue_depth":
            value = max(0, np.random.normal(500, 200))
        elif metric_type == "message_rate":
            value = max(0, np.random.exponential(50))
        elif metric_type == "consumer_count":
            value = random.randint(0, 10)
        elif metric_type == "memory_usage":
            value = random.uniform(30, 90)
        elif metric_type == "disk_usage":
            value = random.uniform(10, 80)
        elif metric_type == "connection_count":
            value = random.randint(50, 200)
        else:
            value = random.uniform(0, 100)
        
        return LoadTestMetric(
            timestamp=metric_time.isoformat(),
            node_id=node,
            metric_type=metric_type,
            queue_name=queue,
            value=value,
            tags={
                "test": "load_test",
                "environment": "performance",
                "cluster": "test-cluster"
            }
        )
    
    def _generate_results(self) -> Dict[str, Any]:
        """Generate test results summary."""
        duration = time.time() - self.start_time
        
        return {
            "test_type": "metric_load_test",
            "configuration": asdict(self.config),
            "results": {
                "duration_seconds": duration,
                "metrics_sent": self.metrics_sent,
                "errors": self.errors,
                "success_rate": (self.metrics_sent / (self.metrics_sent + self.errors)) if (self.metrics_sent + self.errors) > 0 else 0,
                "actual_rate": self.metrics_sent / duration if duration > 0 else 0,
                "target_rate": self.config.metrics_per_second
            },
            "latency_stats": {
                "min_ms": min(self.latencies) if self.latencies else 0,
                "max_ms": max(self.latencies) if self.latencies else 0,
                "avg_ms": sum(self.latencies) / len(self.latencies) if self.latencies else 0,
                "p95_ms": np.percentile(self.latencies, 95) if self.latencies else 0,
                "p99_ms": np.percentile(self.latencies, 99) if self.latencies else 0
            }
        }


class MLInferenceLoadGenerator:
    """Generates load for ML inference performance testing."""
    
    def __init__(self, ml_service_url: str = "http://localhost:8000"):
        self.ml_service_url = ml_service_url
        self.logger = logging.getLogger(__name__)
        
        # Performance tracking
        self.requests_sent = 0
        self.errors = 0
        self.response_times = []
        self.start_time = None
    
    async def run_inference_load_test(self, concurrent_requests: int, 
                                    request_rate: int, duration_minutes: int) -> Dict[str, Any]:
        """Run ML inference load test."""
        self.logger.info(f"Starting ML inference load test: {concurrent_requests} concurrent, {request_rate} req/sec for {duration_minutes} minutes")
        
        self.start_time = time.time()
        
        # Create HTTP session
        async with aiohttp.ClientSession() as session:
            # Create worker tasks
            tasks = []
            requests_per_worker = request_rate // concurrent_requests
            
            for i in range(concurrent_requests):
                task = asyncio.create_task(
                    self._inference_worker(session, requests_per_worker, duration_minutes)
                )
                tasks.append(task)
            
            # Wait for all workers to complete
            await asyncio.gather(*tasks)
        
        return self._generate_inference_results()
    
    async def _inference_worker(self, session: aiohttp.ClientSession, 
                               requests_per_second: int, duration_minutes: int):
        """Worker that sends inference requests."""
        interval = 1.0 / requests_per_second if requests_per_second > 0 else 1.0
        end_time = self.start_time + (duration_minutes * 60)
        
        while time.time() < end_time:
            # Generate test data for inference
            test_data = self._generate_inference_data()
            
            try:
                request_start = time.time()
                
                async with session.post(
                    f"{self.ml_service_url}/api/v1/detect",
                    json=test_data,
                    timeout=aiohttp.ClientTimeout(total=30)
                ) as response:
                    await response.json()  # Read response
                    request_end = time.time()
                    
                    self.requests_sent += 1
                    self.response_times.append((request_end - request_start) * 1000)
                    
            except Exception as e:
                self.errors += 1
                self.logger.error(f"Error in inference request: {str(e)}")
            
            await asyncio.sleep(interval)
    
    def _generate_inference_data(self) -> Dict[str, Any]:
        """Generate test data for ML inference."""
        return {
            "metrics": [
                {
                    "timestamp": datetime.now().isoformat(),
                    "node_id": "rabbit@test-node-1",
                    "metric_type": "queue_depth",
                    "value": random.uniform(0, 1000),
                    "queue_name": "test.queue.1"
                },
                {
                    "timestamp": datetime.now().isoformat(),
                    "node_id": "rabbit@test-node-1",
                    "metric_type": "memory_usage",
                    "value": random.uniform(30, 90)
                }
            ]
        }
    
    def _generate_inference_results(self) -> Dict[str, Any]:
        """Generate inference test results."""
        duration = time.time() - self.start_time
        
        return {
            "test_type": "ml_inference_load_test",
            "results": {
                "duration_seconds": duration,
                "requests_sent": self.requests_sent,
                "errors": self.errors,
                "success_rate": (self.requests_sent / (self.requests_sent + self.errors)) if (self.requests_sent + self.errors) > 0 else 0,
                "actual_rate": self.requests_sent / duration if duration > 0 else 0
            },
            "response_time_stats": {
                "min_ms": min(self.response_times) if self.response_times else 0,
                "max_ms": max(self.response_times) if self.response_times else 0,
                "avg_ms": sum(self.response_times) / len(self.response_times) if self.response_times else 0,
                "p95_ms": np.percentile(self.response_times, 95) if self.response_times else 0,
                "p99_ms": np.percentile(self.response_times, 99) if self.response_times else 0
            }
        }


async def main():
    """Main function for running load tests."""
    logging.basicConfig(level=logging.INFO)
    
    # Metric load test
    metric_config = MetricLoadConfig(
        metrics_per_second=1000,
        duration_minutes=5,
        concurrent_producers=10,
        queue_count=20,
        ramp_up_minutes=1
    )
    
    metric_generator = MetricLoadGenerator(metric_config)
    metric_results = await metric_generator.run_load_test()
    
    print("Metric Load Test Results:")
    print(json.dumps(metric_results, indent=2))
    
    # ML inference load test
    inference_generator = MLInferenceLoadGenerator()
    inference_results = await inference_generator.run_inference_load_test(
        concurrent_requests=10,
        request_rate=100,
        duration_minutes=3
    )
    
    print("\nML Inference Load Test Results:")
    print(json.dumps(inference_results, indent=2))


if __name__ == "__main__":
    asyncio.run(main())