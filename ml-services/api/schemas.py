"""
Pydantic schemas for API request/response models.
"""

from pydantic import BaseModel, Field
from typing import List, Dict, Any, Optional, Union
from datetime import datetime


class HealthResponse(BaseModel):
    """Health check response schema."""
    status: str = Field(..., description="Service status")
    timestamp: datetime = Field(..., description="Response timestamp")
    version: str = Field(..., description="Service version")


class ModelInfo(BaseModel):
    """Model information schema."""
    model_name: str = Field(..., description="Name of the model")
    model_version: str = Field(..., description="Version of the model")
    model_type: str = Field(..., description="Type/class of the model")
    is_trained: bool = Field(..., description="Whether the model is trained")
    feature_names: List[str] = Field(..., description="List of feature names")
    training_metadata: Dict[str, Any] = Field(..., description="Training metadata")


class PredictionRequest(BaseModel):
    """Prediction request schema."""
    model_name: str = Field(..., description="Name of the model to use")
    model_version: str = Field(default="1.0.0", description="Version of the model")
    features: Union[List[List[float]], List[Dict[str, float]]] = Field(
        ..., description="Feature data for prediction"
    )
    feature_names: Optional[List[str]] = Field(
        None, description="Names of features (optional)"
    )


class PredictionResponse(BaseModel):
    """Prediction response schema."""
    model_name: str = Field(..., description="Name of the model used")
    model_version: str = Field(..., description="Version of the model used")
    predictions: Union[List[float], List[Dict[str, Any]]] = Field(
        ..., description="Model predictions"
    )
    prediction_metadata: Dict[str, Any] = Field(
        default_factory=dict, description="Additional prediction metadata"
    )
    timestamp: datetime = Field(..., description="Prediction timestamp")


class TrainingRequest(BaseModel):
    """Training request schema."""
    model_name: str = Field(..., description="Name of the model to train")
    model_version: str = Field(default="1.0.0", description="Version of the model")
    training_data: List[List[float]] = Field(..., description="Training feature data")
    target_data: Optional[List[float]] = Field(None, description="Target data for supervised learning")
    feature_names: Optional[List[str]] = Field(None, description="Names of features")
    training_params: Dict[str, Any] = Field(
        default_factory=dict, description="Training parameters"
    )


class TrainingResponse(BaseModel):
    """Training response schema."""
    model_name: str = Field(..., description="Name of the trained model")
    model_version: str = Field(..., description="Version of the trained model")
    training_status: str = Field(..., description="Training status (success/failed)")
    training_metrics: Dict[str, Any] = Field(..., description="Training metrics")
    timestamp: datetime = Field(..., description="Training completion timestamp")


class ErrorResponse(BaseModel):
    """Error response schema."""
    error: str = Field(..., description="Error message")
    error_code: str = Field(..., description="Error code")
    timestamp: datetime = Field(..., description="Error timestamp")
    details: Optional[Dict[str, Any]] = Field(None, description="Additional error details")


class ModelListResponse(BaseModel):
    """Model list response schema."""
    models: List[ModelInfo] = Field(..., description="List of available models")
    total_count: int = Field(..., description="Total number of models")
    timestamp: datetime = Field(..., description="Response timestamp")