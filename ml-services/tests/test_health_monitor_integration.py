"""
Integration tests for health monitoring
"""
import pytest
import asyncio
import time
from unittest.mock import Mock, AsyncMock

from common.health_monitor import (
    HealthMonitor,
    HealthStatus,
    MemoryHealthCheck,
    DiskHealthCheck,
    HTTPHealthCheck,
    ModelHealthCheck
)


@pytest.mark.asyncio
async def test_health_monitor_integration():
    """Test health monitor with multiple checks"""
    monitor = HealthMonitor(check_interval=0.1)
    
    # Register checks
    monitor.register_check(MemoryHealthCheck(max_memory_percent=99.0))  # Should be healthy
    monitor.register_check(DiskHealthCheck(min_free_gb=0.1))  # Should be healthy
    
    # Start monitoring
    await monitor.start()
    
    # Wait for checks to run
    await asyncio.sleep(0.2)
    
    # Check results
    overall = monitor.get_overall_health()
    assert overall.status == HealthStatus.HEALTHY
    assert len(monitor.last_results) == 2
    
    # Stop monitoring
    await monitor.stop()


@pytest.mark.asyncio
async def test_health_monitor_with_failing_check():
    """Test health monitor with failing checks"""
    monitor = HealthMonitor(check_interval=0.1)
    
    # Register a check that will fail
    monitor.register_check(MemoryHealthCheck(max_memory_percent=0.1))  # Should be degraded
    
    # Start monitoring
    await monitor.start()
    
    # Wait for checks to run
    await asyncio.sleep(0.2)
    
    # Check results
    overall = monitor.get_overall_health()
    assert overall.status == HealthStatus.DEGRADED
    
    # Stop monitoring
    await monitor.stop()


@pytest.mark.asyncio
async def test_model_health_check():
    """Test model health check"""
    # Mock model manager
    model_manager = Mock()
    model_manager.list_models.return_value = [
        {"model_name": "test1", "is_trained": True},
        {"model_name": "test2", "is_trained": False},
    ]
    
    check = ModelHealthCheck("models", model_manager)
    result = await check.check()
    
    assert result.status == HealthStatus.HEALTHY
    assert "1 trained models" in result.message
    assert result.details["trained_count"] == 1


@pytest.mark.asyncio
async def test_model_health_check_no_models():
    """Test model health check with no models"""
    # Mock model manager with no models
    model_manager = Mock()
    model_manager.list_models.return_value = []
    
    check = ModelHealthCheck("models", model_manager)
    result = await check.check()
    
    assert result.status == HealthStatus.DEGRADED
    assert "No models registered" in result.message


@pytest.mark.asyncio
async def test_model_health_check_no_trained_models():
    """Test model health check with no trained models"""
    # Mock model manager with untrained models
    model_manager = Mock()
    model_manager.list_models.return_value = [
        {"model_name": "test1", "is_trained": False},
        {"model_name": "test2", "is_trained": False},
    ]
    
    check = ModelHealthCheck("models", model_manager)
    result = await check.check()
    
    assert result.status == HealthStatus.DEGRADED
    assert "No trained models available" in result.message


@pytest.mark.asyncio
async def test_health_monitor_lifecycle():
    """Test health monitor start/stop lifecycle"""
    monitor = HealthMonitor(check_interval=0.1)
    
    # Should not be running initially
    assert not monitor._running
    
    # Start monitoring
    await monitor.start()
    assert monitor._running
    
    # Starting again should be safe
    await monitor.start()
    assert monitor._running
    
    # Stop monitoring
    await monitor.stop()
    assert not monitor._running
    
    # Stopping again should be safe
    await monitor.stop()
    assert not monitor._running


@pytest.mark.asyncio
async def test_health_check_exception_handling():
    """Test health check exception handling"""
    monitor = HealthMonitor()
    
    # Create a check that raises an exception
    class FailingCheck:
        def __init__(self):
            self.name = "failing"
        
        async def check(self):
            raise ValueError("Test exception")
    
    monitor.register_check(FailingCheck())
    
    # Run the check
    result = await monitor.check_health("failing")
    
    assert result is not None
    assert result.status == HealthStatus.UNHEALTHY
    assert "Health check failed with exception" in result.message
    assert "Test exception" in result.error


@pytest.mark.asyncio
async def test_health_monitor_unregister():
    """Test unregistering health checks"""
    monitor = HealthMonitor()
    
    # Register a check
    check = MemoryHealthCheck()
    monitor.register_check(check)
    
    assert "memory" in monitor.checks
    
    # Run the check
    result = await monitor.check_health("memory")
    assert result is not None
    assert "memory" in monitor.last_results
    
    # Unregister the check
    monitor.unregister_check("memory")
    
    assert "memory" not in monitor.checks
    assert "memory" not in monitor.last_results
    
    # Should return None for unregistered check
    result = await monitor.check_health("memory")
    assert result is None