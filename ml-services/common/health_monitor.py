"""
Health monitoring for ML services
"""
import asyncio
import logging
import time
import psutil
import requests
from typing import Dict, Any, Optional, Callable
from enum import Enum
from dataclasses import dataclass, asdict
from datetime import datetime

logger = logging.getLogger(__name__)


class HealthStatus(Enum):
    HEALTHY = "healthy"
    UNHEALTHY = "unhealthy"
    DEGRADED = "degraded"
    UNKNOWN = "unknown"


@dataclass
class HealthCheckResult:
    name: str
    status: HealthStatus
    message: str = ""
    details: Optional[Dict[str, Any]] = None
    error: Optional[str] = None
    timestamp: Optional[datetime] = None
    duration_ms: Optional[float] = None
    
    def to_dict(self) -> Dict[str, Any]:
        result = asdict(self)
        result['status'] = self.status.value
        if self.timestamp:
            result['timestamp'] = self.timestamp.isoformat()
        return result


class HealthCheck:
    """Base class for health checks"""
    
    def __init__(self, name: str):
        self.name = name
    
    async def check(self) -> HealthCheckResult:
        """Perform the health check"""
        raise NotImplementedError


class MemoryHealthCheck(HealthCheck):
    """Check memory usage"""
    
    def __init__(self, name: str = "memory", max_memory_percent: float = 80.0):
        super().__init__(name)
        self.max_memory_percent = max_memory_percent
    
    async def check(self) -> HealthCheckResult:
        try:
            memory = psutil.virtual_memory()
            current_percent = memory.percent
            
            if current_percent > self.max_memory_percent:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.DEGRADED,
                    message=f"High memory usage: {current_percent:.1f}%",
                    details={
                        "current_percent": current_percent,
                        "max_percent": self.max_memory_percent,
                        "used_mb": memory.used // 1024 // 1024,
                        "total_mb": memory.total // 1024 // 1024
                    }
                )
            
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.HEALTHY,
                message=f"Memory usage normal: {current_percent:.1f}%",
                details={
                    "current_percent": current_percent,
                    "max_percent": self.max_memory_percent,
                    "used_mb": memory.used // 1024 // 1024,
                    "total_mb": memory.total // 1024 // 1024
                }
            )
            
        except Exception as e:
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.UNHEALTHY,
                message="Failed to check memory usage",
                error=str(e)
            )


class DiskHealthCheck(HealthCheck):
    """Check disk space"""
    
    def __init__(self, name: str = "disk", path: str = "/", min_free_gb: float = 1.0):
        super().__init__(name)
        self.path = path
        self.min_free_gb = min_free_gb
    
    async def check(self) -> HealthCheckResult:
        try:
            disk = psutil.disk_usage(self.path)
            free_gb = disk.free / 1024 / 1024 / 1024
            
            if free_gb < self.min_free_gb:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.DEGRADED,
                    message=f"Low disk space: {free_gb:.1f}GB free",
                    details={
                        "free_gb": free_gb,
                        "min_gb": self.min_free_gb,
                        "path": self.path,
                        "total_gb": disk.total / 1024 / 1024 / 1024
                    }
                )
            
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.HEALTHY,
                message=f"Disk space sufficient: {free_gb:.1f}GB free",
                details={
                    "free_gb": free_gb,
                    "min_gb": self.min_free_gb,
                    "path": self.path,
                    "total_gb": disk.total / 1024 / 1024 / 1024
                }
            )
            
        except Exception as e:
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.UNHEALTHY,
                message="Failed to check disk space",
                error=str(e)
            )


class HTTPHealthCheck(HealthCheck):
    """Check HTTP endpoint health"""
    
    def __init__(self, name: str, url: str, timeout: float = 10.0):
        super().__init__(name)
        self.url = url
        self.timeout = timeout
    
    async def check(self) -> HealthCheckResult:
        try:
            start_time = time.time()
            response = requests.get(self.url, timeout=self.timeout)
            duration_ms = (time.time() - start_time) * 1000
            
            if 200 <= response.status_code < 300:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.HEALTHY,
                    message=f"HTTP endpoint healthy (status: {response.status_code})",
                    details={
                        "url": self.url,
                        "status_code": response.status_code,
                        "response_time_ms": duration_ms
                    },
                    duration_ms=duration_ms
                )
            else:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.UNHEALTHY,
                    message=f"HTTP endpoint returned status {response.status_code}",
                    details={
                        "url": self.url,
                        "status_code": response.status_code,
                        "response_time_ms": duration_ms
                    },
                    duration_ms=duration_ms
                )
                
        except requests.exceptions.Timeout:
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.UNHEALTHY,
                message=f"HTTP endpoint timeout after {self.timeout}s",
                error="Request timeout"
            )
        except Exception as e:
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.UNHEALTHY,
                message="HTTP endpoint check failed",
                error=str(e)
            )


class ModelHealthCheck(HealthCheck):
    """Check ML model health"""
    
    def __init__(self, name: str, model_manager):
        super().__init__(name)
        self.model_manager = model_manager
    
    async def check(self) -> HealthCheckResult:
        try:
            models = self.model_manager.list_models()
            trained_models = [m for m in models if m.get('is_trained', False)]
            
            if not models:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.DEGRADED,
                    message="No models registered",
                    details={"model_count": 0, "trained_count": 0}
                )
            
            if not trained_models:
                return HealthCheckResult(
                    name=self.name,
                    status=HealthStatus.DEGRADED,
                    message="No trained models available",
                    details={"model_count": len(models), "trained_count": 0}
                )
            
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.HEALTHY,
                message=f"{len(trained_models)} trained models available",
                details={
                    "model_count": len(models),
                    "trained_count": len(trained_models),
                    "models": [m.get('model_name') for m in trained_models]
                }
            )
            
        except Exception as e:
            return HealthCheckResult(
                name=self.name,
                status=HealthStatus.UNHEALTHY,
                message="Failed to check model status",
                error=str(e)
            )


class HealthMonitor:
    """Health monitoring service"""
    
    def __init__(self, check_interval: float = 30.0):
        self.check_interval = check_interval
        self.checks: Dict[str, HealthCheck] = {}
        self.last_results: Dict[str, HealthCheckResult] = {}
        self._running = False
        self._task: Optional[asyncio.Task] = None
    
    def register_check(self, check: HealthCheck):
        """Register a health check"""
        self.checks[check.name] = check
        logger.info(f"Registered health check: {check.name}")
    
    def unregister_check(self, name: str):
        """Unregister a health check"""
        if name in self.checks:
            del self.checks[name]
            if name in self.last_results:
                del self.last_results[name]
            logger.info(f"Unregistered health check: {name}")
    
    async def check_health(self, name: str) -> Optional[HealthCheckResult]:
        """Run a specific health check"""
        if name not in self.checks:
            return None
        
        check = self.checks[name]
        start_time = time.time()
        
        try:
            result = await check.check()
            result.timestamp = datetime.utcnow()
            if result.duration_ms is None:
                result.duration_ms = (time.time() - start_time) * 1000
            
            self.last_results[name] = result
            return result
            
        except Exception as e:
            result = HealthCheckResult(
                name=name,
                status=HealthStatus.UNHEALTHY,
                message="Health check failed with exception",
                error=str(e),
                timestamp=datetime.utcnow(),
                duration_ms=(time.time() - start_time) * 1000
            )
            self.last_results[name] = result
            return result
    
    async def check_all_health(self) -> Dict[str, HealthCheckResult]:
        """Run all health checks"""
        tasks = []
        for name in self.checks:
            tasks.append(self.check_health(name))
        
        results = await asyncio.gather(*tasks, return_exceptions=True)
        
        health_results = {}
        for i, result in enumerate(results):
            name = list(self.checks.keys())[i]
            if isinstance(result, Exception):
                health_results[name] = HealthCheckResult(
                    name=name,
                    status=HealthStatus.UNHEALTHY,
                    message="Health check failed",
                    error=str(result),
                    timestamp=datetime.utcnow()
                )
            elif result is not None:
                health_results[name] = result
        
        return health_results
    
    def get_overall_health(self) -> HealthCheckResult:
        """Get overall health status"""
        if not self.last_results:
            return HealthCheckResult(
                name="overall",
                status=HealthStatus.UNKNOWN,
                message="No health checks registered",
                timestamp=datetime.utcnow()
            )
        
        unhealthy_count = 0
        degraded_count = 0
        
        for result in self.last_results.values():
            if result.status == HealthStatus.UNHEALTHY:
                unhealthy_count += 1
            elif result.status == HealthStatus.DEGRADED:
                degraded_count += 1
        
        if unhealthy_count > 0:
            status = HealthStatus.UNHEALTHY
            message = f"{unhealthy_count} unhealthy checks"
        elif degraded_count > 0:
            status = HealthStatus.DEGRADED
            message = f"{degraded_count} degraded checks"
        else:
            status = HealthStatus.HEALTHY
            message = f"All {len(self.last_results)} checks healthy"
        
        return HealthCheckResult(
            name="overall",
            status=status,
            message=message,
            details={name: result.to_dict() for name, result in self.last_results.items()},
            timestamp=datetime.utcnow()
        )
    
    async def start(self):
        """Start health monitoring"""
        if self._running:
            return
        
        self._running = True
        self._task = asyncio.create_task(self._monitor_loop())
        logger.info("Health monitoring started")
    
    async def stop(self):
        """Stop health monitoring"""
        if not self._running:
            return
        
        self._running = False
        if self._task:
            self._task.cancel()
            try:
                await self._task
            except asyncio.CancelledError:
                pass
        
        logger.info("Health monitoring stopped")
    
    async def _monitor_loop(self):
        """Main monitoring loop"""
        while self._running:
            try:
                await self.check_all_health()
                
                # Log any unhealthy services
                for name, result in self.last_results.items():
                    if result.status == HealthStatus.UNHEALTHY:
                        logger.warning(f"Health check failed for {name}: {result.message}")
                    elif result.status == HealthStatus.DEGRADED:
                        logger.warning(f"Health check degraded for {name}: {result.message}")
                
                await asyncio.sleep(self.check_interval)
                
            except asyncio.CancelledError:
                break
            except Exception as e:
                logger.error(f"Error in health monitoring loop: {e}")
                await asyncio.sleep(self.check_interval)


# Global health monitor instance
health_monitor = HealthMonitor()