"""
Unit tests for model training pipeline.
"""

import pytest
import numpy as np
import pandas as pd
import json
import tempfile
import os
from unittest.mock import Mock, patch, MagicMock
from datetime import datetime, timedelta

import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from training.pipeline import ModelTrainingPipeline
from training.evaluator import ModelEvaluator
from models.base import BaseModel


class MockModel(BaseModel):
    """Mock model for testing."""
    
    def __init__(self, model_name: str, model_version: str = "1.0.0"):
        super().__init__(model_name, model_version)
        self.model = Mock()
    
    def train(self, X, y=None):
        self.is_trained = True
        return {"training_time": 10.0, "samples_trained": len(X)}
    
    def predict(self, X):
        if "anomaly" in self.model_name:
            return {"anomaly_scores": np.random.random(len(X))}
        else:
            return np.random.random(len(X))
    
    def validate_input(self, X):
        return isinstance(X, (np.ndarray, pd.DataFrame))


@pytest.fixture
def mock_data_service():
    """Mock training data service."""
    service = Mock()
    
    # Mock training data
    features = pd.DataFrame({
        'feature_1': np.random.random(1000),
        'feature_2': np.random.random(1000),
        'feature_3': np.random.random(1000)
    })
    labels = np.random.choice([0, 1], size=1000, p=[0.95, 0.05])
    
    service.prepare_anomaly_training_data.return_value = (features, labels)
    
    # Mock time series data
    ts_data = {
        'X_train': np.random.random((100, 10, 5)),
        'y_train': np.random.random((100, 5)),
        'X_val': np.random.random((25, 10, 5)),
        'y_val': np.random.random((25, 5)),
        'feature_names': ['f1', 'f2', 'f3', 'f4', 'f5'],
        'sequence_length': 10,
        'prediction_horizon': 5
    }
    service.prepare_time_series_data.return_value = ts_data
    
    return service


@pytest.fixture
def temp_config():
    """Create temporary config file."""
    config = {
        "data_validation": {
            "min_data_quality_score": 0.8,
            "min_training_samples": 100,
            "max_missing_data_percentage": 10.0
        },
        "model_configs": {
            "isolation_forest": {
                "contamination": 0.05,
                "n_estimators": 10,
                "random_state": 42
            },
            "statistical_anomaly": {
                "z_score_threshold": 3.0,
                "iqr_multiplier": 1.5
            }
        },
        "validation": {
            "test_size": 0.2,
            "cv_folds": 3,
            "performance_thresholds": {
                "anomaly_detection": {
                    "min_f1_score": 0.5,
                    "max_false_positive_rate": 0.1
                }
            }
        }
    }
    
    with tempfile.NamedTemporaryFile(mode='w', suffix='.json', delete=False) as f:
        json.dump(config, f)
        temp_path = f.name
    
    yield temp_path
    
    # Cleanup
    os.unlink(temp_path)


@pytest.fixture
def training_pipeline(mock_data_service, temp_config):
    """Create training pipeline with mocked dependencies."""
    with patch('training.pipeline.TrainingDataService', return_value=mock_data_service):
        pipeline = ModelTrainingPipeline(
            influx_url="http://localhost:8086",
            influx_token="test-token",
            influx_org="test-org",
            influx_bucket="test-bucket",
            training_config_path=temp_config
        )
        pipeline.data_service = mock_data_service
        return pipeline


class TestModelTrainingPipeline:
    """Test cases for ModelTrainingPipeline."""
    
    def test_init(self, training_pipeline):
        """Test pipeline initialization."""
        assert training_pipeline.data_service is not None
        assert training_pipeline.model_manager is not None
        assert training_pipeline.training_config is not None
        assert isinstance(training_pipeline.training_history, list)
    
    def test_load_training_config(self, temp_config):
        """Test loading training configuration."""
        with patch('training.pipeline.TrainingDataService'):
            pipeline = ModelTrainingPipeline(
                "http://localhost:8086", "token", "org", "bucket",
                training_config_path=temp_config
            )
        
        assert "data_validation" in pipeline.training_config
        assert "model_configs" in pipeline.training_config
        assert "validation" in pipeline.training_config
    
    def test_validate_training_data_valid(self, training_pipeline):
        """Test data validation with valid data."""
        data = pd.DataFrame({
            'timestamp': pd.date_range('2024-01-01', periods=1000, freq='1min'),
            'feature_1': np.random.random(1000),
            'feature_2': np.random.random(1000)
        })
        
        result = training_pipeline.validate_training_data(data, min_samples=500)
        
        assert result["is_valid"] is True
        assert len(result["issues"]) == 0
        assert result["metrics"]["total_samples"] == 1000
    
    def test_validate_training_data_insufficient_samples(self, training_pipeline):
        """Test data validation with insufficient samples."""
        data = pd.DataFrame({
            'feature_1': np.random.random(50),
            'feature_2': np.random.random(50)
        })
        
        result = training_pipeline.validate_training_data(data, min_samples=100)
        
        assert result["is_valid"] is False
        assert any("Insufficient data" in issue for issue in result["issues"])
    
    def test_validate_training_data_missing_values(self, training_pipeline):
        """Test data validation with missing values."""
        data = pd.DataFrame({
            'feature_1': np.random.random(1000),
            'feature_2': np.random.random(1000)
        })
        # Add missing values
        data.loc[:100, 'feature_1'] = np.nan
        
        result = training_pipeline.validate_training_data(data)
        
        assert result["metrics"]["missing_data_percentage"] > 0
    
    @patch('training.pipeline.IsolationForestAnomalyDetector')
    @patch('training.pipeline.StatisticalAnomalyDetector')
    def test_train_anomaly_detection_models(
        self, 
        mock_stat_detector, 
        mock_iso_forest, 
        training_pipeline
    ):
        """Test training anomaly detection models."""
        # Setup mocks
        mock_iso_instance = MockModel("isolation_forest_anomaly")
        mock_stat_instance = MockModel("statistical_anomaly")
        
        mock_iso_forest.return_value = mock_iso_instance
        mock_stat_detector.return_value = mock_stat_instance
        
        # Run training
        results = training_pipeline.train_anomaly_detection_models(days_of_history=30)
        
        # Verify results
        assert "isolation_forest" in results
        assert "statistical_anomaly" in results
        
        # Verify models were trained
        assert mock_iso_instance.is_trained
        assert mock_stat_instance.is_trained
        
        # Verify training history was recorded
        assert len(training_pipeline.training_history) > 0
    
    @patch('training.pipeline.ARIMAFailurePredictionModel')
    def test_train_failure_prediction_models(
        self, 
        mock_arima, 
        training_pipeline
    ):
        """Test training failure prediction models."""
        # Setup mock
        mock_arima_instance = MockModel("arima_failure_test_metric_test_node")
        mock_arima.return_value = mock_arima_instance
        
        # Run training
        results = training_pipeline.train_failure_prediction_models(
            "test_metric", "test_node", days_of_history=30
        )
        
        # Verify results
        assert "arima" in results
        assert mock_arima_instance.is_trained
        
        # Verify training history was recorded
        assert len(training_pipeline.training_history) > 0
    
    def test_validate_model_performance_no_model(self, training_pipeline):
        """Test model performance validation with non-existent model."""
        result = training_pipeline.validate_model_performance("non_existent_model")
        
        assert result["is_valid"] is False
    
    def test_validate_model_performance_no_training_data(self, training_pipeline):
        """Test model performance validation with no training data."""
        # Register a mock model
        mock_model = MockModel("test_model")
        training_pipeline.model_manager.register_model(mock_model)
        
        result = training_pipeline.validate_model_performance("test_model")
        
        assert result["validation_status"] == "no_training_data"
        assert result["is_valid"] is False
    
    @patch('training.pipeline.IsolationForestAnomalyDetector')
    @patch('training.pipeline.StatisticalAnomalyDetector')
    def test_run_full_training_pipeline(
        self, 
        mock_stat_detector, 
        mock_iso_forest, 
        training_pipeline
    ):
        """Test running the full training pipeline."""
        # Setup mocks
        mock_iso_instance = MockModel("isolation_forest_anomaly")
        mock_stat_instance = MockModel("statistical_anomaly")
        
        mock_iso_forest.return_value = mock_iso_instance
        mock_stat_detector.return_value = mock_stat_instance
        
        # Run full pipeline
        results = training_pipeline.run_full_training_pipeline(
            days_of_history=30,
            metric_types=["queue_depth"],
            node_ids=["node1"]
        )
        
        # Verify results structure
        assert "start_time" in results
        assert "end_time" in results
        assert "anomaly_detection" in results
        assert "failure_prediction" in results
        assert "validation_results" in results
        assert "overall_status" in results
    
    def test_get_training_history(self, training_pipeline):
        """Test getting training history."""
        # Add some mock history
        training_pipeline.training_history.append({
            "timestamp": datetime.utcnow().isoformat(),
            "model_type": "test"
        })
        
        history = training_pipeline.get_training_history()
        
        assert isinstance(history, list)
        assert len(history) == 1
        assert history[0]["model_type"] == "test"


class TestModelEvaluator:
    """Test cases for ModelEvaluator."""
    
    @pytest.fixture
    def evaluator(self):
        """Create model evaluator."""
        return ModelEvaluator()
    
    @pytest.fixture
    def mock_anomaly_model(self):
        """Create mock anomaly detection model."""
        model = MockModel("test_anomaly_model")
        return model
    
    @pytest.fixture
    def mock_regression_model(self):
        """Create mock regression model."""
        model = MockModel("test_regression_model")
        return model
    
    def test_evaluate_anomaly_detection_model(self, evaluator, mock_anomaly_model):
        """Test anomaly detection model evaluation."""
        # Create test data
        X_test = np.random.random((100, 5))
        y_test = np.random.choice([0, 1], size=100, p=[0.9, 0.1])
        
        # Run evaluation
        result = evaluator.evaluate_anomaly_detection_model(
            mock_anomaly_model, X_test, y_test
        )
        
        # Verify result structure
        assert "model_name" in result
        assert "basic_metrics" in result
        assert "confusion_metrics" in result
        assert "rates" in result
        assert "threshold_analysis" in result
        assert "score_analysis" in result
        
        # Verify metrics are present
        basic_metrics = result["basic_metrics"]
        assert "accuracy" in basic_metrics
        assert "precision" in basic_metrics
        assert "recall" in basic_metrics
        assert "f1_score" in basic_metrics
    
    def test_evaluate_failure_prediction_model(self, evaluator, mock_regression_model):
        """Test failure prediction model evaluation."""
        # Create test data
        X_test = np.random.random((100, 5))
        y_test = np.random.random(100)
        
        # Run evaluation
        result = evaluator.evaluate_failure_prediction_model(
            mock_regression_model, X_test, y_test
        )
        
        # Verify result structure
        assert "model_name" in result
        assert "basic_metrics" in result
        assert "tolerance_analysis" in result
        assert "residual_analysis" in result
        assert "prediction_analysis" in result
        
        # Verify metrics are present
        basic_metrics = result["basic_metrics"]
        assert "mse" in basic_metrics
        assert "mae" in basic_metrics
        assert "rmse" in basic_metrics
        assert "r2_score" in basic_metrics
    
    def test_cross_validate_model(self, evaluator, mock_anomaly_model):
        """Test cross-validation."""
        # Create test data
        X = np.random.random((100, 5))
        y = np.random.choice([0, 1], size=100)
        
        # Mock the model to have sklearn-compatible interface
        mock_anomaly_model.model = Mock()
        mock_anomaly_model.model.fit = Mock()
        mock_anomaly_model.model.predict = Mock(return_value=y)
        
        with patch('training.evaluator.cross_val_score') as mock_cv:
            mock_cv.return_value = np.array([0.8, 0.85, 0.82, 0.88, 0.79])
            
            result = evaluator.cross_validate_model(
                mock_anomaly_model, X, y, cv_folds=5
            )
        
        # Verify result structure
        assert "cv_scores" in result
        assert "mean_score" in result
        assert "std_score" in result
        assert len(result["cv_scores"]) == 5
    
    def test_compare_models(self, evaluator):
        """Test model comparison."""
        # Create mock evaluation results
        results = [
            {
                "model_name": "model_1",
                "model_version": "1.0.0",
                "basic_metrics": {"f1_score": 0.85}
            },
            {
                "model_name": "model_2",
                "model_version": "1.0.0",
                "basic_metrics": {"f1_score": 0.92}
            },
            {
                "model_name": "model_3",
                "model_version": "1.0.0",
                "basic_metrics": {"f1_score": 0.78}
            }
        ]
        
        comparison = evaluator.compare_models(results, metric="f1_score")
        
        # Verify comparison structure
        assert "comparison_metric" in comparison
        assert "models" in comparison
        assert "best_model" in comparison
        assert "ranking" in comparison
        
        # Verify best model is correct
        assert comparison["best_model"]["model_name"] == "model_2"
        assert comparison["ranking"][0]["model_name"] == "model_2"
    
    def test_generate_evaluation_report(self, evaluator):
        """Test evaluation report generation."""
        # Create mock evaluation result
        evaluation_result = {
            "model_name": "test_model",
            "model_version": "1.0.0",
            "evaluation_timestamp": datetime.utcnow().isoformat(),
            "test_data_size": 1000,
            "basic_metrics": {
                "accuracy": 0.95,
                "precision": 0.88,
                "recall": 0.92,
                "f1_score": 0.90
            },
            "confusion_metrics": {
                "true_positives": 92,
                "false_positives": 12,
                "true_negatives": 888,
                "false_negatives": 8
            }
        }
        
        report = evaluator.generate_evaluation_report(evaluation_result)
        
        # Verify report content
        assert "Model Evaluation Report" in report
        assert "test_model" in report
        assert "Performance Metrics" in report
        assert "0.95" in report  # accuracy value
    
    def test_get_evaluation_history(self, evaluator):
        """Test getting evaluation history."""
        # Add some mock history
        evaluator.evaluation_history.append({
            "model_name": "test_model",
            "timestamp": datetime.utcnow().isoformat()
        })
        
        history = evaluator.get_evaluation_history()
        
        assert isinstance(history, list)
        assert len(history) == 1
        assert history[0]["model_name"] == "test_model"


if __name__ == "__main__":
    pytest.main([__file__])