"""
Unit tests for API routes.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
from fastapi.testclient import TestClient
import numpy as np
import json

# Import the FastAPI app
from main import app
from models.base import BaseModel, ModelManager


class MockModel(BaseModel):
    """Mock model for testing."""
    
    def __init__(self, model_name: str, model_version: str = "1.0.0"):
        super().__init__(model_name, model_version)
        self.model = Mock()
    
    def train(self, X, y=None):
        self.is_trained = True
        return {"accuracy": 0.95, "training_samples": len(X)}
    
    def predict(self, X):
        if not self.is_trained:
            raise ValueError("Model not trained")
        return np.random.rand(len(X))
    
    def validate_input(self, X):
        return isinstance(X, np.ndarray) and len(X) > 0


class TestAPIRoutes(unittest.TestCase):
    """Test cases for API routes."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.client = TestClient(app)
        
        # Create mock model manager
        self.mock_manager = Mock(spec=ModelManager)
        self.mock_model = MockModel("test_model", "1.0.0")
        self.mock_model.is_trained = True
        
        # Patch the model manager directly
        self.manager_patcher = patch('api.routes.model_manager', self.mock_manager)
        self.manager_patcher.start()
    
    def tearDown(self):
        """Clean up test fixtures."""
        self.manager_patcher.stop()
    
    def test_root_endpoint(self):
        """Test root endpoint."""
        response = self.client.get("/")
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertIn("service", data)
        self.assertIn("version", data)
        self.assertEqual(data["status"], "running")
    
    def test_health_check(self):
        """Test health check endpoint."""
        response = self.client.get("/api/v1/health")
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["status"], "healthy")
        self.assertIn("timestamp", data)
        self.assertIn("version", data)
    
    def test_list_models_empty(self):
        """Test listing models when none are registered."""
        self.mock_manager.list_models.return_value = []
        
        response = self.client.get("/api/v1/models")
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["total_count"], 0)
        self.assertEqual(len(data["models"]), 0)
    
    def test_list_models_with_data(self):
        """Test listing models with registered models."""
        mock_model_info = {
            'model_name': 'test_model',
            'model_version': '1.0.0',
            'model_type': 'MockModel',
            'is_trained': True,
            'feature_names': ['f1', 'f2'],
            'training_metadata': {'accuracy': 0.95}
        }
        
        self.mock_manager.list_models.return_value = [mock_model_info]
        
        response = self.client.get("/api/v1/models")
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["total_count"], 1)
        self.assertEqual(len(data["models"]), 1)
        self.assertEqual(data["models"][0]["model_name"], "test_model")
    
    def test_get_model_info_success(self):
        """Test getting model info for existing model."""
        self.mock_manager.get_model.return_value = self.mock_model
        
        response = self.client.get("/api/v1/models/test_model?model_version=1.0.0")
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["model_name"], "test_model")
        self.assertEqual(data["model_version"], "1.0.0")
    
    def test_get_model_info_not_found(self):
        """Test getting model info for non-existent model."""
        self.mock_manager.get_model.return_value = None
        
        response = self.client.get("/api/v1/models/nonexistent")
        
        self.assertEqual(response.status_code, 404)
        self.assertIn("not found", response.json()["detail"])
    
    def test_predict_success(self):
        """Test successful prediction."""
        self.mock_manager.get_model.return_value = self.mock_model
        
        request_data = {
            "model_name": "test_model",
            "model_version": "1.0.0",
            "features": [[1.0, 2.0, 3.0], [4.0, 5.0, 6.0]]
        }
        
        response = self.client.post("/api/v1/models/test_model/predict", json=request_data)
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["model_name"], "test_model")
        self.assertIn("predictions", data)
        self.assertIn("timestamp", data)
    
    def test_predict_model_not_found(self):
        """Test prediction with non-existent model."""
        self.mock_manager.get_model.return_value = None
        
        request_data = {
            "model_name": "nonexistent",
            "model_version": "1.0.0",
            "features": [[1.0, 2.0, 3.0]]
        }
        
        response = self.client.post("/api/v1/models/nonexistent/predict", json=request_data)
        
        self.assertEqual(response.status_code, 404)
    
    def test_predict_untrained_model(self):
        """Test prediction with untrained model."""
        untrained_model = MockModel("untrained", "1.0.0")
        untrained_model.is_trained = False
        self.mock_manager.get_model.return_value = untrained_model
        
        request_data = {
            "model_name": "untrained",
            "model_version": "1.0.0",
            "features": [[1.0, 2.0, 3.0]]
        }
        
        response = self.client.post("/api/v1/models/untrained/predict", json=request_data)
        
        self.assertEqual(response.status_code, 400)
        self.assertIn("not trained", response.json()["detail"])
    
    def test_predict_with_dict_features(self):
        """Test prediction with dictionary-formatted features."""
        self.mock_manager.get_model.return_value = self.mock_model
        
        request_data = {
            "model_name": "test_model",
            "model_version": "1.0.0",
            "features": [
                {"feature1": 1.0, "feature2": 2.0},
                {"feature1": 3.0, "feature2": 4.0}
            ]
        }
        
        response = self.client.post("/api/v1/models/test_model/predict", json=request_data)
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertIn("predictions", data)
    
    def test_train_model_success(self):
        """Test successful model training."""
        self.mock_manager.get_model.return_value = self.mock_model
        self.mock_manager.save_model.return_value = True
        
        request_data = {
            "model_name": "test_model",
            "model_version": "1.0.0",
            "training_data": [[1.0, 2.0], [3.0, 4.0], [5.0, 6.0]],
            "target_data": [0, 1, 0],
            "feature_names": ["feature1", "feature2"]
        }
        
        response = self.client.post("/api/v1/models/test_model/train", json=request_data)
        
        self.assertEqual(response.status_code, 200)
        data = response.json()
        self.assertEqual(data["training_status"], "success")
        self.assertIn("training_metrics", data)
    
    def test_train_model_not_found(self):
        """Test training non-existent model."""
        self.mock_manager.get_model.return_value = None
        
        request_data = {
            "model_name": "nonexistent",
            "model_version": "1.0.0",
            "training_data": [[1.0, 2.0]],
        }
        
        response = self.client.post("/api/v1/models/nonexistent/train", json=request_data)
        
        self.assertEqual(response.status_code, 404)
    
    def test_delete_model_success(self):
        """Test successful model deletion."""
        self.mock_manager.remove_model.return_value = True
        
        response = self.client.delete("/api/v1/models/test_model?model_version=1.0.0")
        
        self.assertEqual(response.status_code, 200)
        self.assertIn("removed successfully", response.json()["message"])
    
    def test_delete_model_not_found(self):
        """Test deleting non-existent model."""
        self.mock_manager.remove_model.return_value = False
        
        response = self.client.delete("/api/v1/models/nonexistent")
        
        self.assertEqual(response.status_code, 404)
    
    def test_save_model_success(self):
        """Test successful model saving."""
        self.mock_manager.save_model.return_value = True
        
        response = self.client.post("/api/v1/models/test_model/save?model_version=1.0.0")
        
        self.assertEqual(response.status_code, 200)
        self.assertIn("saved successfully", response.json()["message"])
    
    def test_save_model_failure(self):
        """Test model saving failure."""
        self.mock_manager.save_model.return_value = False
        
        response = self.client.post("/api/v1/models/test_model/save")
        
        self.assertEqual(response.status_code, 404)
    
    def test_invalid_json_request(self):
        """Test handling of invalid JSON requests."""
        response = self.client.post(
            "/api/v1/models/test_model/predict",
            data="invalid json",
            headers={"Content-Type": "application/json"}
        )
        
        self.assertEqual(response.status_code, 422)  # Unprocessable Entity
    
    def test_missing_required_fields(self):
        """Test handling of requests with missing required fields."""
        request_data = {
            "model_name": "test_model",
            # Missing features field
        }
        
        response = self.client.post("/api/v1/models/test_model/predict", json=request_data)
        
        self.assertEqual(response.status_code, 422)  # Validation error


if __name__ == '__main__':
    unittest.main()