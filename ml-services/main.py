"""
Main FastAPI application for ML model service.
"""

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse
import logging
import uvicorn
from contextlib import asynccontextmanager

from api.routes import router as api_router
from api.routes import model_manager
from common.health_monitor import (
    health_monitor,
    MemoryHealthCheck,
    DiskHealthCheck,
    ModelHealthCheck
)

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Application lifespan events."""
    # Startup
    logger.info("Starting ML Model Service")
    
    # Register health checks
    health_monitor.register_check(MemoryHealthCheck(max_memory_percent=80.0))
    health_monitor.register_check(DiskHealthCheck(min_free_gb=1.0))
    health_monitor.register_check(ModelHealthCheck("models", model_manager))
    
    # Start health monitoring
    await health_monitor.start()
    
    # Initialize any default models here if needed
    # For now, we'll just log that the service is ready
    logger.info("ML Model Service ready to accept requests")
    
    yield
    
    # Shutdown
    logger.info("Shutting down ML Model Service")
    await health_monitor.stop()


# Create FastAPI application
app = FastAPI(
    title="RabbitMQ Anomaly Detection ML Service",
    description="Machine Learning service for RabbitMQ anomaly detection and failure prediction",
    version="1.0.0",
    lifespan=lifespan
)

# Add CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],  # Configure appropriately for production
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Include API routes
app.include_router(api_router, prefix="/api/v1")


@app.exception_handler(Exception)
async def global_exception_handler(request, exc):
    """Global exception handler."""
    logger.error(f"Unhandled exception: {str(exc)}")
    return JSONResponse(
        status_code=500,
        content={
            "error": "Internal server error",
            "error_code": "INTERNAL_ERROR",
            "timestamp": "2024-01-01T00:00:00Z"
        }
    )


# Health monitoring endpoints
@app.get("/health")
async def health_check():
    """Detailed health check endpoint."""
    overall = health_monitor.get_overall_health()
    
    status_code = 200
    if overall.status.value == "unhealthy":
        status_code = 503
    elif overall.status.value == "degraded":
        status_code = 200  # Still OK but with warnings
    
    return JSONResponse(
        status_code=status_code,
        content=overall.to_dict()
    )


@app.get("/health/ready")
async def readiness_check():
    """Readiness probe endpoint for Kubernetes."""
    overall = health_monitor.get_overall_health()
    
    status_code = 200 if overall.status.value != "unhealthy" else 503
    
    return JSONResponse(
        status_code=status_code,
        content={
            "status": overall.status.value,
            "message": overall.message,
            "timestamp": overall.timestamp.isoformat() if overall.timestamp else None
        }
    )


@app.get("/health/live")
async def liveness_check():
    """Liveness probe endpoint for Kubernetes."""
    return JSONResponse(
        status_code=200,
        content={
            "status": "alive",
            "timestamp": "2024-01-01T00:00:00Z"
        }
    )


# Root endpoint
@app.get("/")
async def root():
    """Root endpoint."""
    return {
        "service": "RabbitMQ Anomaly Detection ML Service",
        "version": "1.0.0",
        "status": "running",
        "docs": "/docs"
    }


if __name__ == "__main__":
    uvicorn.run(
        "main:app",
        host="0.0.0.0",
        port=8081,
        reload=True,
        log_level="info"
    )