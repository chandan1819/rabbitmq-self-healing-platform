"""
Unit tests for base ML model classes.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
import numpy as np
import pandas as pd
import tempfile
import os
from pathlib import Path

from models.base import BaseModel, ModelManager


class MockTestModel(BaseModel):
    """Test implementation of BaseModel for testing."""
    
    def __init__(self, model_name: str, model_version: str = "1.0.0"):
        super().__init__(model_name, model_version)
        self.model = {"type": "test_model", "params": {}}  # Simple dict instead of Mock
    
    def train(self, X, y=None):
        """Mock training implementation."""
        self.is_trained = True
        self.training_metadata = {
            'training_samples': len(X),
            'features': X.shape[1] if len(X.shape) > 1 else len(X),
            'training_time': '10s'
        }
        return self.training_metadata
    
    def predict(self, X):
        """Mock prediction implementation."""
        if not self.is_trained:
            raise ValueError("Model not trained")
        # Return mock predictions
        return np.random.rand(len(X))
    
    def validate_input(self, X):
        """Mock input validation."""
        return isinstance(X, (np.ndarray, pd.DataFrame)) and len(X) > 0


class TestBaseModel(unittest.TestCase):
    """Test cases for BaseModel."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.model = MockTestModel("test_model", "1.0.0")
        self.sample_data = np.random.rand(100, 5)
    
    def test_initialization(self):
        """Test model initialization."""
        self.assertEqual(self.model.model_name, "test_model")
        self.assertEqual(self.model.model_version, "1.0.0")
        self.assertFalse(self.model.is_trained)
        self.assertEqual(self.model.training_metadata, {})
        self.assertEqual(self.model.feature_names, [])
    
    def test_train(self):
        """Test model training."""
        result = self.model.train(self.sample_data)
        
        self.assertTrue(self.model.is_trained)
        self.assertIsInstance(result, dict)
        self.assertIn('training_samples', result)
        self.assertEqual(result['training_samples'], 100)
    
    def test_predict_trained_model(self):
        """Test prediction with trained model."""
        # Train first
        self.model.train(self.sample_data)
        
        # Make predictions
        test_data = np.random.rand(10, 5)
        predictions = self.model.predict(test_data)
        
        self.assertEqual(len(predictions), 10)
        self.assertIsInstance(predictions, np.ndarray)
    
    def test_predict_untrained_model(self):
        """Test prediction with untrained model."""
        test_data = np.random.rand(10, 5)
        
        with self.assertRaises(ValueError):
            self.model.predict(test_data)
    
    def test_validate_input_valid(self):
        """Test input validation with valid data."""
        valid_data = np.random.rand(10, 5)
        self.assertTrue(self.model.validate_input(valid_data))
        
        valid_df = pd.DataFrame(valid_data)
        self.assertTrue(self.model.validate_input(valid_df))
    
    def test_validate_input_invalid(self):
        """Test input validation with invalid data."""
        empty_data = np.array([])
        self.assertFalse(self.model.validate_input(empty_data))
        
        invalid_data = "not an array"
        self.assertFalse(self.model.validate_input(invalid_data))
    
    def test_save_and_load_model(self):
        """Test saving and loading model."""
        # Train model first
        self.model.train(self.sample_data)
        self.model.set_feature_names(['feature1', 'feature2', 'feature3', 'feature4', 'feature5'])
        
        with tempfile.TemporaryDirectory() as temp_dir:
            filepath = os.path.join(temp_dir, "test_model.joblib")
            
            # Save model
            save_success = self.model.save_model(filepath)
            self.assertTrue(save_success)
            self.assertTrue(os.path.exists(filepath))
            
            # Create new model instance and load
            new_model = MockTestModel("loaded_model", "1.0.0")
            load_success = new_model.load_model(filepath)
            
            self.assertTrue(load_success)
            self.assertEqual(new_model.model_name, "test_model")  # Should be loaded from file
            self.assertEqual(new_model.model_version, "1.0.0")
            self.assertTrue(new_model.is_trained)
            self.assertEqual(new_model.feature_names, ['feature1', 'feature2', 'feature3', 'feature4', 'feature5'])
    
    def test_save_model_directory_creation(self):
        """Test that save_model creates directories if they don't exist."""
        with tempfile.TemporaryDirectory() as temp_dir:
            nested_path = os.path.join(temp_dir, "nested", "directory", "model.joblib")
            
            save_success = self.model.save_model(nested_path)
            self.assertTrue(save_success)
            self.assertTrue(os.path.exists(nested_path))
    
    def test_get_model_info(self):
        """Test getting model information."""
        self.model.train(self.sample_data)
        self.model.set_feature_names(['f1', 'f2', 'f3', 'f4', 'f5'])
        
        info = self.model.get_model_info()
        
        expected_keys = ['model_name', 'model_version', 'is_trained', 
                        'training_metadata', 'feature_names', 'model_type']
        for key in expected_keys:
            self.assertIn(key, info)
        
        self.assertEqual(info['model_name'], 'test_model')
        self.assertEqual(info['model_version'], '1.0.0')
        self.assertTrue(info['is_trained'])
        self.assertEqual(info['model_type'], 'MockTestModel')
    
    def test_feature_names_management(self):
        """Test feature names management."""
        feature_names = ['feature1', 'feature2', 'feature3']
        
        # Set feature names
        self.model.set_feature_names(feature_names)
        self.assertEqual(self.model.get_feature_names(), feature_names)
        
        # Ensure it's a copy (modifying original shouldn't affect model)
        feature_names.append('feature4')
        self.assertEqual(len(self.model.get_feature_names()), 3)


class TestModelManager(unittest.TestCase):
    """Test cases for ModelManager."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.temp_dir = tempfile.mkdtemp()
        self.manager = ModelManager(self.temp_dir)
        self.test_model = MockTestModel("test_model", "1.0.0")
    
    def tearDown(self):
        """Clean up test fixtures."""
        import shutil
        shutil.rmtree(self.temp_dir, ignore_errors=True)
    
    def test_initialization(self):
        """Test manager initialization."""
        self.assertTrue(self.manager.models_directory.exists())
        self.assertEqual(self.manager.loaded_models, {})
    
    def test_register_model(self):
        """Test model registration."""
        success = self.manager.register_model(self.test_model)
        
        self.assertTrue(success)
        self.assertIn("test_model_1.0.0", self.manager.loaded_models)
        
        retrieved_model = self.manager.get_model("test_model", "1.0.0")
        self.assertEqual(retrieved_model, self.test_model)
    
    def test_get_model_not_found(self):
        """Test getting non-existent model."""
        model = self.manager.get_model("nonexistent", "1.0.0")
        self.assertIsNone(model)
    
    def test_save_and_load_model_from_file(self):
        """Test saving and loading model from file."""
        # Register and train model
        self.test_model.train(np.random.rand(50, 3))
        self.manager.register_model(self.test_model)
        
        # Save model
        save_success = self.manager.save_model("test_model", "1.0.0")
        self.assertTrue(save_success)
        
        # Check file exists
        expected_filepath = self.manager.models_directory / "test_model_1.0.0.joblib"
        self.assertTrue(expected_filepath.exists())
        
        # Clear registry and load from file
        self.manager.loaded_models.clear()
        
        loaded_model = self.manager.load_model_from_file("test_model", "1.0.0", MockTestModel)
        self.assertIsNotNone(loaded_model)
        self.assertTrue(loaded_model.is_trained)
        self.assertEqual(loaded_model.model_name, "test_model")
    
    def test_load_model_from_file_not_found(self):
        """Test loading non-existent model file."""
        loaded_model = self.manager.load_model_from_file("nonexistent", "1.0.0", MockTestModel)
        self.assertIsNone(loaded_model)
    
    def test_list_models(self):
        """Test listing models."""
        # Initially empty
        models = self.manager.list_models()
        self.assertEqual(len(models), 0)
        
        # Register some models
        model1 = MockTestModel("model1", "1.0.0")
        model2 = MockTestModel("model2", "2.0.0")
        
        self.manager.register_model(model1)
        self.manager.register_model(model2)
        
        models = self.manager.list_models()
        self.assertEqual(len(models), 2)
        
        model_names = [model['model_name'] for model in models]
        self.assertIn('model1', model_names)
        self.assertIn('model2', model_names)
    
    def test_remove_model(self):
        """Test removing model from registry."""
        # Register model
        self.manager.register_model(self.test_model)
        self.assertIsNotNone(self.manager.get_model("test_model", "1.0.0"))
        
        # Remove model
        success = self.manager.remove_model("test_model", "1.0.0")
        self.assertTrue(success)
        self.assertIsNone(self.manager.get_model("test_model", "1.0.0"))
        
        # Try to remove non-existent model
        success = self.manager.remove_model("nonexistent", "1.0.0")
        self.assertFalse(success)
    
    def test_save_model_not_found(self):
        """Test saving non-existent model."""
        success = self.manager.save_model("nonexistent", "1.0.0")
        self.assertFalse(success)


if __name__ == '__main__':
    unittest.main()