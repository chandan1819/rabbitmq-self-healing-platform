"""
FastAPI routes for ML model service.
"""

from fastapi import APIRouter, HTTPException, Depends
from fastapi.responses import JSONResponse
from typing import Dict, Any
import logging
from datetime import datetime
import numpy as np
import pandas as pd

from api.schemas import (
    HealthResponse, ModelInfo, ModelListResponse,
    PredictionRequest, PredictionResponse,
    TrainingRequest, TrainingResponse,
    ErrorResponse
)
from models.base import ModelManager
from common.circuit_breaker import circuit_breaker_manager, CircuitBreakerError

logger = logging.getLogger(__name__)

# Initialize router
router = APIRouter()

# Global model manager instance
model_manager = ModelManager()


def get_model_manager() -> ModelManager:
    """Dependency to get model manager instance."""
    return model_manager


@router.get("/health", response_model=HealthResponse)
async def health_check():
    """Health check endpoint."""
    return HealthResponse(
        status="healthy",
        timestamp=datetime.utcnow(),
        version="1.0.0"
    )


@router.get("/circuit-breakers")
async def get_circuit_breaker_status():
    """Get status of all circuit breakers."""
    try:
        stats = circuit_breaker_manager.get_all_stats()
        return {
            "circuit_breakers": stats,
            "timestamp": datetime.utcnow()
        }
    except Exception as e:
        logger.error(f"Error getting circuit breaker status: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/circuit-breakers/reset")
async def reset_circuit_breakers():
    """Reset all circuit breakers."""
    try:
        circuit_breaker_manager.reset_all()
        return {
            "message": "All circuit breakers reset successfully",
            "timestamp": datetime.utcnow()
        }
    except Exception as e:
        logger.error(f"Error resetting circuit breakers: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/models", response_model=ModelListResponse)
async def list_models(manager: ModelManager = Depends(get_model_manager)):
    """List all available models."""
    try:
        models = manager.list_models()
        model_infos = [
            ModelInfo(
                model_name=model['model_name'],
                model_version=model['model_version'],
                model_type=model['model_type'],
                is_trained=model['is_trained'],
                feature_names=model['feature_names'],
                training_metadata=model['training_metadata']
            )
            for model in models
        ]
        
        return ModelListResponse(
            models=model_infos,
            total_count=len(model_infos),
            timestamp=datetime.utcnow()
        )
        
    except Exception as e:
        logger.error(f"Error listing models: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/models/{model_name}", response_model=ModelInfo)
async def get_model_info(
    model_name: str,
    model_version: str = "1.0.0",
    manager: ModelManager = Depends(get_model_manager)
):
    """Get information about a specific model."""
    try:
        model = manager.get_model(model_name, model_version)
        if not model:
            raise HTTPException(
                status_code=404,
                detail=f"Model {model_name} version {model_version} not found"
            )
        
        model_info = model.get_model_info()
        return ModelInfo(
            model_name=model_info['model_name'],
            model_version=model_info['model_version'],
            model_type=model_info['model_type'],
            is_trained=model_info['is_trained'],
            feature_names=model_info['feature_names'],
            training_metadata=model_info['training_metadata']
        )
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Error getting model info: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/models/{model_name}/predict", response_model=PredictionResponse)
async def predict(
    model_name: str,
    request: PredictionRequest,
    manager: ModelManager = Depends(get_model_manager)
):
    """Make predictions using a trained model."""
    # Get circuit breaker for this model
    cb = circuit_breaker_manager.get_or_create(
        f"ml-prediction-{request.model_name}",
        failure_threshold=5,
        recovery_timeout=30
    )
    
    def make_prediction():
        # Get model
        model = manager.get_model(request.model_name, request.model_version)
        if not model:
            raise HTTPException(
                status_code=404,
                detail=f"Model {request.model_name} version {request.model_version} not found"
            )
        
        if not model.is_trained:
            raise HTTPException(
                status_code=400,
                detail=f"Model {request.model_name} is not trained"
            )
        
        # Prepare input data
        if isinstance(request.features[0], dict):
            # Convert dict format to DataFrame
            df = pd.DataFrame(request.features)
            X = df.values
        else:
            # Assume list of lists format
            X = np.array(request.features)
        
        # Validate input
        if not model.validate_input(X):
            raise HTTPException(
                status_code=400,
                detail="Invalid input data format"
            )
        
        # Make predictions
        predictions = model.predict(X)
        
        # Format predictions for response
        if isinstance(predictions, np.ndarray):
            predictions_list = predictions.tolist()
        elif isinstance(predictions, dict):
            predictions_list = predictions
        else:
            predictions_list = list(predictions)
        
        return PredictionResponse(
            model_name=request.model_name,
            model_version=request.model_version,
            predictions=predictions_list,
            prediction_metadata={
                "input_shape": list(X.shape),
                "feature_count": X.shape[1] if len(X.shape) > 1 else len(X)
            },
            timestamp=datetime.utcnow()
        )
    
    def fallback_prediction():
        # Return fallback response when circuit is open
        logger.warning(f"Circuit breaker open for model {request.model_name}, returning fallback")
        return PredictionResponse(
            model_name=request.model_name,
            model_version=request.model_version,
            predictions=[],
            prediction_metadata={
                "fallback": True,
                "reason": "Circuit breaker open"
            },
            timestamp=datetime.utcnow()
        )
    
    try:
        return cb.call_with_fallback(make_prediction, fallback_prediction)
    except HTTPException:
        raise
    except CircuitBreakerError:
        return fallback_prediction()
    except Exception as e:
        logger.error(f"Error making prediction: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/models/{model_name}/train", response_model=TrainingResponse)
async def train_model(
    model_name: str,
    request: TrainingRequest,
    manager: ModelManager = Depends(get_model_manager)
):
    """Train a model with provided data."""
    try:
        # Get model
        model = manager.get_model(request.model_name, request.model_version)
        if not model:
            raise HTTPException(
                status_code=404,
                detail=f"Model {request.model_name} version {request.model_version} not found"
            )
        
        # Prepare training data
        X = np.array(request.training_data)
        y = np.array(request.target_data) if request.target_data else None
        
        # Set feature names if provided
        if request.feature_names:
            model.set_feature_names(request.feature_names)
        
        # Train model
        training_metrics = model.train(X, y)
        
        # Save trained model
        save_success = manager.save_model(request.model_name, request.model_version)
        if not save_success:
            logger.warning(f"Failed to save trained model {request.model_name}")
        
        return TrainingResponse(
            model_name=request.model_name,
            model_version=request.model_version,
            training_status="success",
            training_metrics=training_metrics,
            timestamp=datetime.utcnow()
        )
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Error training model: {str(e)}")
        return TrainingResponse(
            model_name=request.model_name,
            model_version=request.model_version,
            training_status="failed",
            training_metrics={"error": str(e)},
            timestamp=datetime.utcnow()
        )


@router.delete("/models/{model_name}")
async def delete_model(
    model_name: str,
    model_version: str = "1.0.0",
    manager: ModelManager = Depends(get_model_manager)
):
    """Remove a model from the registry."""
    try:
        success = manager.remove_model(model_name, model_version)
        if not success:
            raise HTTPException(
                status_code=404,
                detail=f"Model {model_name} version {model_version} not found"
            )
        
        return {"message": f"Model {model_name} version {model_version} removed successfully"}
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Error deleting model: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/models/{model_name}/save")
async def save_model(
    model_name: str,
    model_version: str = "1.0.0",
    manager: ModelManager = Depends(get_model_manager)
):
    """Save a model to disk."""
    try:
        success = manager.save_model(model_name, model_version)
        if not success:
            raise HTTPException(
                status_code=404,
                detail=f"Model {model_name} version {model_version} not found or save failed"
            )
        
        return {"message": f"Model {model_name} version {model_version} saved successfully"}
        
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Error saving model: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))