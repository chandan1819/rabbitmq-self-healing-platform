"""
Base ML model interface and abstract classes.
"""

from abc import ABC, abstractmethod
from typing import Dict, List, Any, Optional, Union
import numpy as np
import pandas as pd
import pickle
import joblib
import logging
from datetime import datetime
from pathlib import Path

logger = logging.getLogger(__name__)


class BaseModel(ABC):
    """Abstract base class for all ML models."""
    
    def __init__(self, model_name: str, model_version: str = "1.0.0"):
        """Initialize base model."""
        self.model_name = model_name
        self.model_version = model_version
        self.model = None
        self.is_trained = False
        self.training_metadata = {}
        self.feature_names = []
    
    @abstractmethod
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """Train the model."""
        pass
    
    @abstractmethod
    def predict(self, X: Union[np.ndarray, pd.DataFrame]) -> Union[np.ndarray, Dict[str, Any]]:
        """Make predictions."""
        pass
    
    @abstractmethod
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        pass
    
    def save_model(self, filepath: str) -> bool:
        """Save model to disk."""
        try:
            model_data = {
                'model': self.model,
                'model_name': self.model_name,
                'model_version': self.model_version,
                'is_trained': self.is_trained,
                'training_metadata': self.training_metadata,
                'feature_names': self.feature_names,
                'saved_at': datetime.utcnow().isoformat()
            }
            
            # Save additional attributes if they exist (like scalers)
            for attr_name in dir(self):
                if not attr_name.startswith('_') and attr_name not in model_data:
                    attr_value = getattr(self, attr_name)
                    # Only save serializable attributes
                    if not callable(attr_value):
                        try:
                            # Test if it's serializable
                            import pickle
                            pickle.dumps(attr_value)
                            model_data[attr_name] = attr_value
                        except:
                            pass  # Skip non-serializable attributes
            
            # Create directory if it doesn't exist
            Path(filepath).parent.mkdir(parents=True, exist_ok=True)
            
            # Save using joblib for better scikit-learn compatibility
            joblib.dump(model_data, filepath)
            
            logger.info(f"Model {self.model_name} saved to {filepath}")
            return True
            
        except Exception as e:
            logger.error(f"Error saving model: {str(e)}")
            return False
    
    def load_model(self, filepath: str) -> bool:
        """Load model from disk."""
        try:
            model_data = joblib.load(filepath)
            
            self.model = model_data['model']
            self.model_name = model_data['model_name']
            self.model_version = model_data['model_version']
            self.is_trained = model_data['is_trained']
            self.training_metadata = model_data['training_metadata']
            self.feature_names = model_data['feature_names']
            
            # Load additional attributes
            core_attributes = {'model', 'model_name', 'model_version', 'is_trained', 
                             'training_metadata', 'feature_names', 'saved_at'}
            for key, value in model_data.items():
                if key not in core_attributes:
                    setattr(self, key, value)
            
            logger.info(f"Model {self.model_name} loaded from {filepath}")
            return True
            
        except Exception as e:
            logger.error(f"Error loading model: {str(e)}")
            return False
    
    def get_model_info(self) -> Dict[str, Any]:
        """Get model information."""
        return {
            'model_name': self.model_name,
            'model_version': self.model_version,
            'is_trained': self.is_trained,
            'training_metadata': self.training_metadata,
            'feature_names': self.feature_names,
            'model_type': self.__class__.__name__
        }
    
    def set_feature_names(self, feature_names: List[str]):
        """Set feature names for the model."""
        self.feature_names = feature_names.copy()
    
    def get_feature_names(self) -> List[str]:
        """Get feature names."""
        return self.feature_names.copy()


class ModelManager:
    """Manages multiple ML models and their lifecycle."""
    
    def __init__(self, models_directory: str = "models"):
        """Initialize model manager."""
        self.models_directory = Path(models_directory)
        self.models_directory.mkdir(parents=True, exist_ok=True)
        self.loaded_models = {}
    
    def register_model(self, model: BaseModel) -> bool:
        """Register a model instance."""
        try:
            model_key = f"{model.model_name}_{model.model_version}"
            self.loaded_models[model_key] = model
            logger.info(f"Registered model: {model_key}")
            return True
        except Exception as e:
            logger.error(f"Error registering model: {str(e)}")
            return False
    
    def get_model(self, model_name: str, model_version: str = "1.0.0") -> Optional[BaseModel]:
        """Get a registered model."""
        model_key = f"{model_name}_{model_version}"
        return self.loaded_models.get(model_key)
    
    def load_model_from_file(self, model_name: str, model_version: str, model_class: type) -> Optional[BaseModel]:
        """Load model from file and register it."""
        try:
            model_instance = model_class(model_name, model_version)
            filepath = self.models_directory / f"{model_name}_{model_version}.joblib"
            
            if filepath.exists() and model_instance.load_model(str(filepath)):
                self.register_model(model_instance)
                return model_instance
            else:
                logger.warning(f"Model file not found: {filepath}")
                return None
                
        except Exception as e:
            logger.error(f"Error loading model from file: {str(e)}")
            return None
    
    def save_model(self, model_name: str, model_version: str = "1.0.0") -> bool:
        """Save a registered model to file."""
        try:
            model = self.get_model(model_name, model_version)
            if not model:
                logger.error(f"Model not found: {model_name}_{model_version}")
                return False
            
            filepath = self.models_directory / f"{model_name}_{model_version}.joblib"
            return model.save_model(str(filepath))
            
        except Exception as e:
            logger.error(f"Error saving model: {str(e)}")
            return False
    
    def list_models(self) -> List[Dict[str, Any]]:
        """List all registered models."""
        return [model.get_model_info() for model in self.loaded_models.values()]
    
    def remove_model(self, model_name: str, model_version: str = "1.0.0") -> bool:
        """Remove a model from registry."""
        try:
            model_key = f"{model_name}_{model_version}"
            if model_key in self.loaded_models:
                del self.loaded_models[model_key]
                logger.info(f"Removed model: {model_key}")
                return True
            else:
                logger.warning(f"Model not found: {model_key}")
                return False
        except Exception as e:
            logger.error(f"Error removing model: {str(e)}")
            return False