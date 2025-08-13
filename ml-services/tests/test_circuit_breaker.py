"""
Tests for circuit breaker implementation
"""
import pytest
import time
from unittest.mock import Mock

from common.circuit_breaker import (
    CircuitBreaker,
    CircuitBreakerState,
    CircuitBreakerError,
    circuit_breaker,
    CircuitBreakerManager
)


class TestCircuitBreaker:
    
    def test_initial_state(self):
        """Test circuit breaker initial state"""
        cb = CircuitBreaker("test")
        assert cb.state == CircuitBreakerState.CLOSED
        assert cb.failure_count == 0
    
    def test_successful_execution(self):
        """Test successful function execution"""
        cb = CircuitBreaker("test")
        
        def success_func():
            return "success"
        
        result = cb.call(success_func)
        assert result == "success"
        assert cb.state == CircuitBreakerState.CLOSED
        assert cb.failure_count == 0
    
    def test_failure_counting(self):
        """Test failure counting and state transition"""
        cb = CircuitBreaker("test", failure_threshold=3)
        
        def failing_func():
            raise ValueError("test error")
        
        # Execute failures up to threshold
        for i in range(3):
            with pytest.raises(ValueError):
                cb.call(failing_func)
        
        assert cb.state == CircuitBreakerState.OPEN
        assert cb.failure_count == 3
    
    def test_open_state_blocking(self):
        """Test that open circuit blocks execution"""
        cb = CircuitBreaker("test", failure_threshold=1)
        
        def failing_func():
            raise ValueError("test error")
        
        # Trigger failure to open circuit
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        assert cb.state == CircuitBreakerState.OPEN
        
        # Next execution should be blocked
        def success_func():
            return "success"
        
        with pytest.raises(CircuitBreakerError):
            cb.call(success_func)
    
    def test_half_open_transition(self):
        """Test transition to half-open state after timeout"""
        cb = CircuitBreaker("test", failure_threshold=1, recovery_timeout=0.1)
        
        def failing_func():
            raise ValueError("test error")
        
        # Trigger failure to open circuit
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        assert cb.state == CircuitBreakerState.OPEN
        
        # Wait for timeout
        time.sleep(0.2)
        
        # Next execution should transition to half-open
        def success_func():
            return "success"
        
        result = cb.call(success_func)
        assert result == "success"
        assert cb.state == CircuitBreakerState.CLOSED
    
    def test_half_open_failure(self):
        """Test failure in half-open state returns to open"""
        cb = CircuitBreaker("test", failure_threshold=1, recovery_timeout=0.1)
        
        def failing_func():
            raise ValueError("test error")
        
        # Trigger failure to open circuit
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        # Wait for timeout
        time.sleep(0.2)
        
        # Fail in half-open state
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        assert cb.state == CircuitBreakerState.OPEN
    
    def test_fallback_execution(self):
        """Test execution with fallback"""
        cb = CircuitBreaker("test", failure_threshold=1)
        
        def failing_func():
            raise ValueError("test error")
        
        def fallback_func():
            return "fallback"
        
        # Trigger failure to open circuit
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        # Execute with fallback
        result = cb.call_with_fallback(failing_func, fallback_func)
        assert result == "fallback"
    
    def test_reset(self):
        """Test manual reset functionality"""
        cb = CircuitBreaker("test", failure_threshold=1)
        
        def failing_func():
            raise ValueError("test error")
        
        # Trigger failure to open circuit
        with pytest.raises(ValueError):
            cb.call(failing_func)
        
        assert cb.state == CircuitBreakerState.OPEN
        
        # Reset circuit breaker
        cb.reset()
        
        assert cb.state == CircuitBreakerState.CLOSED
        assert cb.failure_count == 0
    
    def test_get_stats(self):
        """Test statistics retrieval"""
        cb = CircuitBreaker("test")
        stats = cb.get_stats()
        
        assert stats["name"] == "test"
        assert stats["state"] == CircuitBreakerState.CLOSED.value
        assert stats["failure_count"] == 0


class TestCircuitBreakerDecorator:
    
    def test_decorator_success(self):
        """Test circuit breaker decorator with successful execution"""
        @circuit_breaker("test_decorator")
        def success_func():
            return "success"
        
        result = success_func()
        assert result == "success"
        assert success_func.circuit_breaker.state == CircuitBreakerState.CLOSED
    
    def test_decorator_failure(self):
        """Test circuit breaker decorator with failures"""
        @circuit_breaker("test_decorator", failure_threshold=2)
        def failing_func():
            raise ValueError("test error")
        
        # Execute failures up to threshold
        for i in range(2):
            with pytest.raises(ValueError):
                failing_func()
        
        assert failing_func.circuit_breaker.state == CircuitBreakerState.OPEN
        
        # Next execution should be blocked
        with pytest.raises(CircuitBreakerError):
            failing_func()


class TestCircuitBreakerManager:
    
    def test_get_or_create(self):
        """Test getting or creating circuit breakers"""
        manager = CircuitBreakerManager()
        
        cb1 = manager.get_or_create("test1")
        cb2 = manager.get_or_create("test1")  # Should return same instance
        cb3 = manager.get_or_create("test2")  # Should create new instance
        
        assert cb1 is cb2
        assert cb1 is not cb3
        assert cb1.name == "test1"
        assert cb3.name == "test2"
    
    def test_get(self):
        """Test getting circuit breaker by name"""
        manager = CircuitBreakerManager()
        
        # Non-existent circuit breaker
        cb = manager.get("nonexistent")
        assert cb is None
        
        # Create and retrieve
        created_cb = manager.get_or_create("test")
        retrieved_cb = manager.get("test")
        assert created_cb is retrieved_cb
    
    def test_get_all_stats(self):
        """Test getting statistics for all circuit breakers"""
        manager = CircuitBreakerManager()
        
        cb1 = manager.get_or_create("test1")
        cb2 = manager.get_or_create("test2")
        
        stats = manager.get_all_stats()
        assert "test1" in stats
        assert "test2" in stats
        assert stats["test1"]["name"] == "test1"
        assert stats["test2"]["name"] == "test2"
    
    def test_reset_all(self):
        """Test resetting all circuit breakers"""
        manager = CircuitBreakerManager()
        
        cb1 = manager.get_or_create("test1", failure_threshold=1)
        cb2 = manager.get_or_create("test2", failure_threshold=1)
        
        # Trigger failures to open circuits
        def failing_func():
            raise ValueError("test error")
        
        with pytest.raises(ValueError):
            cb1.call(failing_func)
        with pytest.raises(ValueError):
            cb2.call(failing_func)
        
        assert cb1.state == CircuitBreakerState.OPEN
        assert cb2.state == CircuitBreakerState.OPEN
        
        # Reset all
        manager.reset_all()
        
        assert cb1.state == CircuitBreakerState.CLOSED
        assert cb2.state == CircuitBreakerState.CLOSED