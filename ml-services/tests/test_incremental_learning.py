"""
Unit tests for incremental learning system.
"""

import pytest
import numpy as np
import pandas as pd
import json
import tempfile
import os
import time
from unittest.mock import Mock, patch, MagicMock
from datetime import datetime, timedelta

import sys
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from training.incremental import (
    IncrementalLearningSystem,
    ModelDriftDetector,
    ModelPerformanceMetrics,
    RetrainingEvent
)
from training.pipeline import ModelTrainingPipeline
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
        return {"predictions": np.random.random(len(X))}
    
    def validate_input(self, X):
        return True


@pytest.fixture
def mock_training_pipeline():
    """Mock training pipeline."""
    pipeline = Mock(spec=ModelTrainingPipeline)
    pipeline.model_manager = Mock()
    pipeline.model_manager.list_models.return_value = [
        {"model_name": "test_anomaly_model", "model_version": "1.0.0"},
        {"model_name": "test_failure_model", "model_version": "1.0.0"}
    ]
    
    # Mock training methods
    pipeline.train_anomaly_detection_models.return_value = {
        "isolation_forest": {
            "evaluation_metrics": {"f1_score": 0.85, "precision": 0.82, "recall": 0.88}
        }
    }
    
    pipeline.train_failure_prediction_models.return_value = {
        "arima": {
            "evaluation_metrics": {"r2_score": 0.75, "mse": 0.05, "mae": 0.03}
        }
    }
    
    return pipeline


@pytest.fixture
def temp_tracking_dir():
    """Create temporary tracking directory."""
    with tempfile.TemporaryDirectory() as temp_dir:
        yield temp_dir


@pytest.fixture
def drift_detector():
    """Create drift detector."""
    return ModelDriftDetector(window_size=20, drift_threshold=0.05)


@pytest.fixture
def incremental_system(mock_training_pipeline, temp_tracking_dir):
    """Create incremental learning system."""
    config = {
        "weekly_retraining": {
            "enabled": False,  # Disable for testing
            "day_of_week": "sunday",
            "hour": 2,
            "min_new_data_days": 7
        },
        "drift_based_retraining": {
            "enabled": False,  # Disable for testing
            "check_frequency_hours": 6,
            "drift_threshold": 0.05,
            "min_samples_for_drift": 10
        },
        "performance_based_retraining": {
            "enabled": False,  # Disable for testing
            "performance_degradation_threshold": 0.1,
            "min_performance_samples": 5
        }
    }
    
    system = IncrementalLearningSystem(
        mock_training_pipeline,
        retraining_config=config,
        performance_tracking_dir=temp_tracking_dir
    )
    
    return system


class TestModelDriftDetector:
    """Test cases for ModelDriftDetector."""
    
    def test_init(self, drift_detector):
        """Test drift detector initialization."""
        assert drift_detector.window_size == 20
        assert drift_detector.drift_threshold == 0.05
        assert drift_detector.performance_history == {}
    
    def test_add_performance_sample(self, drift_detector):
        """Test adding performance samples."""
        drift_detector.add_performance_sample("test_model", 0.85)
        drift_detector.add_performance_sample("test_model", 0.87)
        
        assert "test_model" in drift_detector.performance_history
        assert len(drift_detector.performance_history["test_model"]) == 2
        assert drift_detector.performance_history["test_model"][0]["performance"] == 0.85
    
    def test_detect_drift_no_history(self, drift_detector):
        """Test drift detection with no history."""
        result = drift_detector.detect_drift("nonexistent_model")
        
        assert result["drift_detected"] is False
        assert result["reason"] == "no_history"
    
    def test_detect_drift_insufficient_data(self, drift_detector):
        """Test drift detection with insufficient data."""
        # Add only a few samples
        for i in range(5):
            drift_detector.add_performance_sample("test_model", 0.8 + i * 0.01)
        
        result = drift_detector.detect_drift("test_model")
        
        assert result["drift_detected"] is False
        assert result["reason"] == "insufficient_data"
    
    def test_detect_drift_no_drift(self, drift_detector):
        """Test drift detection with stable performance."""
        # Add stable performance samples
        for i in range(20):
            drift_detector.add_performance_sample("test_model", 0.85 + np.random.normal(0, 0.01))
        
        result = drift_detector.detect_drift("test_model")
        
        assert result["drift_detected"] is False
        assert result["reason"] == "no_drift"
        assert "drift_score" in result
        assert "baseline_mean" in result
        assert "recent_mean" in result
    
    def test_detect_drift_with_drift(self, drift_detector):
        """Test drift detection with actual drift."""
        # Add baseline performance (good)
        for i in range(10):
            drift_detector.add_performance_sample("test_model", 0.85 + np.random.normal(0, 0.01))
        
        # Add degraded performance (drift)
        for i in range(10):
            drift_detector.add_performance_sample("test_model", 0.70 + np.random.normal(0, 0.01))
        
        result = drift_detector.detect_drift("test_model")
        
        # Should detect drift due to significant performance drop
        assert "drift_score" in result
        assert result["drift_score"] > 0.1  # Significant drift
        assert result["performance_change"] < 0  # Performance decreased
    
    def test_get_drift_summary(self, drift_detector):
        """Test getting drift summary for all models."""
        # Add data for multiple models
        for model in ["model_1", "model_2"]:
            for i in range(15):
                drift_detector.add_performance_sample(model, 0.8 + np.random.normal(0, 0.02))
        
        summary = drift_detector.get_drift_summary()
        
        assert "model_1" in summary
        assert "model_2" in summary
        assert "drift_detected" in summary["model_1"]
        assert "drift_score" in summary["model_1"]


class TestIncrementalLearningSystem:
    """Test cases for IncrementalLearningSystem."""
    
    def test_init(self, incremental_system):
        """Test incremental learning system initialization."""
        assert incremental_system.training_pipeline is not None
        assert incremental_system.model_manager is not None
        assert incremental_system.evaluator is not None
        assert incremental_system.drift_detector is not None
        assert isinstance(incremental_system.performance_history, list)
        assert isinstance(incremental_system.retraining_history, list)
    
    def test_track_model_performance(self, incremental_system):
        """Test tracking model performance."""
        performance_metrics = {
            "accuracy": 0.92,
            "precision": 0.88,
            "recall": 0.90,
            "f1_score": 0.89
        }
        
        incremental_system.track_model_performance(
            "test_model", "1.0.0", performance_metrics, data_size=1000
        )
        
        assert len(incremental_system.performance_history) == 1
        
        tracked_metrics = incremental_system.performance_history[0]
        assert tracked_metrics.model_name == "test_model"
        assert tracked_metrics.model_version == "1.0.0"
        assert tracked_metrics.f1_score == 0.89
        assert tracked_metrics.data_size == 1000
    
    def test_retrain_model_anomaly(self, incremental_system):
        """Test retraining an anomaly detection model."""
        # Setup mock model
        mock_model = MockModel("test_anomaly_model", "1.0.0")
        incremental_system.model_manager.get_model.return_value = mock_model
        
        result = incremental_system.retrain_model(
            "test_anomaly_model",
            trigger_reason="test_trigger",
            days_of_history=30
        )
        
        assert result["success"] is True
        assert result["model_name"] == "test_anomaly_model"
        assert result["old_version"] == "1.0.0"
        assert "new_version" in result
        assert "performance_improvement" in result
        
        # Check that retraining was recorded
        assert len(incremental_system.retraining_history) == 1
        
        retraining_event = incremental_system.retraining_history[0]
        assert retraining_event.model_name == "test_anomaly_model"
        assert retraining_event.trigger_reason == "test_trigger"
        assert retraining_event.success is True
    
    def test_retrain_model_failure_prediction(self, incremental_system):
        """Test retraining a failure prediction model."""
        # Setup mock model with proper naming
        mock_model = MockModel("arima_failure_queue_depth_node1", "1.0.0")
        incremental_system.model_manager.get_model.return_value = mock_model
        
        result = incremental_system.retrain_model(
            "arima_failure_queue_depth_node1",
            trigger_reason="test_trigger",
            days_of_history=30
        )
        
        assert result["success"] is True
        assert result["model_name"] == "arima_failure_queue_depth_node1"
        
        # Verify that the correct training method was called
        incremental_system.training_pipeline.train_failure_prediction_models.assert_called_once_with(
            "queue", "depth", 30
        )
    
    def test_retrain_model_failure(self, incremental_system):
        """Test retraining failure handling."""
        # Setup mock to raise exception
        incremental_system.training_pipeline.train_anomaly_detection_models.side_effect = Exception("Training failed")
        
        mock_model = MockModel("test_anomaly_model", "1.0.0")
        incremental_system.model_manager.get_model.return_value = mock_model
        
        result = incremental_system.retrain_model(
            "test_anomaly_model",
            trigger_reason="test_trigger"
        )
        
        assert result["success"] is False
        assert "error" in result
        assert "Training failed" in result["error"]
        
        # Check that failed retraining was recorded
        assert len(incremental_system.retraining_history) == 1
        
        retraining_event = incremental_system.retraining_history[0]
        assert retraining_event.success is False
        assert retraining_event.error_message == "Training failed"
    
    def test_should_retrain_model_recent_retraining(self, incremental_system):
        """Test that model is not retrained if recently retrained."""
        # Add recent retraining event
        recent_event = RetrainingEvent(
            timestamp=datetime.utcnow().isoformat(),
            trigger_reason="test",
            model_name="test_model",
            old_version="1.0.0",
            new_version="1.0.1",
            performance_improvement=0.05,
            training_duration_minutes=10.0,
            data_size=1000,
            success=True
        )
        incremental_system.retraining_history.append(recent_event)
        
        should_retrain = incremental_system._should_retrain_model("test_model", "weekly_schedule")
        
        assert should_retrain is False
    
    def test_get_recent_performance(self, incremental_system):
        """Test getting recent performance metrics."""
        # Add some performance history
        for i in range(10):
            timestamp = datetime.utcnow() - timedelta(days=i)
            metrics = ModelPerformanceMetrics(
                timestamp=timestamp.isoformat(),
                model_name="test_model",
                model_version="1.0.0",
                accuracy=0.9,
                precision=0.85,
                recall=0.88,
                f1_score=0.86
            )
            incremental_system.performance_history.append(metrics)
        
        recent_performance = incremental_system._get_recent_performance("test_model", days=5)
        
        assert recent_performance is not None
        assert len(recent_performance) == 5  # Last 5 days
        assert all(m.model_name == "test_model" for m in recent_performance)
    
    def test_is_performance_degraded(self, incremental_system):
        """Test performance degradation detection."""
        # Add baseline performance (good)
        for i in range(20, 30):  # 20-30 days ago
            timestamp = datetime.utcnow() - timedelta(days=i)
            metrics = ModelPerformanceMetrics(
                timestamp=timestamp.isoformat(),
                model_name="test_model",
                model_version="1.0.0",
                accuracy=0.9,
                precision=0.85,
                recall=0.88,
                f1_score=0.86  # Good performance
            )
            incremental_system.performance_history.append(metrics)
        
        # Add recent degraded performance
        recent_performance = []
        for i in range(5):  # Last 5 days
            timestamp = datetime.utcnow() - timedelta(days=i)
            metrics = ModelPerformanceMetrics(
                timestamp=timestamp.isoformat(),
                model_name="test_model",
                model_version="1.0.0",
                accuracy=0.7,
                precision=0.65,
                recall=0.68,
                f1_score=0.66  # Degraded performance
            )
            incremental_system.performance_history.append(metrics)
            recent_performance.append(metrics)
        
        is_degraded = incremental_system._is_performance_degraded("test_model", recent_performance)
        
        assert is_degraded is True
    
    def test_get_performance_summary(self, incremental_system):
        """Test getting performance summary."""
        # Add performance history for multiple models
        for model_name in ["model_1", "model_2"]:
            for i in range(10):
                timestamp = datetime.utcnow() - timedelta(days=i)
                metrics = ModelPerformanceMetrics(
                    timestamp=timestamp.isoformat(),
                    model_name=model_name,
                    model_version="1.0.0",
                    accuracy=0.9,
                    precision=0.85,
                    recall=0.88,
                    f1_score=0.86 + np.random.normal(0, 0.02)
                )
                incremental_system.performance_history.append(metrics)
        
        summary = incremental_system.get_performance_summary(days=30)
        
        assert "model_1" in summary
        assert "model_2" in summary
        
        model_1_summary = summary["model_1"]
        assert "sample_count" in model_1_summary
        assert "avg_f1_score" in model_1_summary
        assert "latest_performance" in model_1_summary
        assert "drift_status" in model_1_summary
        assert model_1_summary["sample_count"] == 10
    
    def test_get_retraining_summary(self, incremental_system):
        """Test getting retraining summary."""
        # Add retraining history
        for i in range(5):
            timestamp = datetime.utcnow() - timedelta(days=i)
            event = RetrainingEvent(
                timestamp=timestamp.isoformat(),
                trigger_reason="test_trigger",
                model_name=f"model_{i}",
                old_version="1.0.0",
                new_version="1.0.1",
                performance_improvement=0.05 + np.random.normal(0, 0.01),
                training_duration_minutes=10.0 + np.random.normal(0, 2),
                data_size=1000,
                success=i < 4  # One failure
            )
            incremental_system.retraining_history.append(event)
        
        summary = incremental_system.get_retraining_summary(days=30)
        
        assert "total_retraining_events" in summary
        assert "successful_retraining" in summary
        assert "failed_retraining" in summary
        assert "success_rate" in summary
        assert "avg_training_duration_minutes" in summary
        assert "trigger_reasons" in summary
        assert "recent_events" in summary
        
        assert summary["total_retraining_events"] == 5
        assert summary["successful_retraining"] == 4
        assert summary["failed_retraining"] == 1
        assert summary["success_rate"] == 80.0
    
    def test_scheduler_start_stop(self, incremental_system):
        """Test starting and stopping the scheduler."""
        # Enable scheduling for this test
        incremental_system.retraining_config["weekly_retraining"]["enabled"] = True
        incremental_system.retraining_config["drift_based_retraining"]["enabled"] = True
        incremental_system.retraining_config["performance_based_retraining"]["enabled"] = True
        
        # Start scheduler
        incremental_system.start_scheduler()
        
        assert incremental_system.scheduler_running is True
        assert incremental_system.scheduler_thread is not None
        
        # Stop scheduler
        incremental_system.stop_scheduler()
        
        assert incremental_system.scheduler_running is False
    
    def test_close(self, incremental_system):
        """Test closing the incremental learning system."""
        # Add some data
        incremental_system.track_model_performance(
            "test_model", "1.0.0", {"f1_score": 0.85}, data_size=100
        )
        
        # Close system
        incremental_system.close()
        
        # Verify scheduler is stopped
        assert incremental_system.scheduler_running is False


class TestModelPerformanceMetrics:
    """Test cases for ModelPerformanceMetrics dataclass."""
    
    def test_create_metrics(self):
        """Test creating performance metrics."""
        metrics = ModelPerformanceMetrics(
            timestamp="2024-01-01T00:00:00",
            model_name="test_model",
            model_version="1.0.0",
            accuracy=0.95,
            precision=0.92,
            recall=0.88,
            f1_score=0.90,
            mse=0.05,
            mae=0.03,
            r2_score=0.85,
            data_size=1000,
            drift_score=0.02,
            performance_degradation=0.01
        )
        
        assert metrics.model_name == "test_model"
        assert metrics.f1_score == 0.90
        assert metrics.data_size == 1000


class TestRetrainingEvent:
    """Test cases for RetrainingEvent dataclass."""
    
    def test_create_event(self):
        """Test creating retraining event."""
        event = RetrainingEvent(
            timestamp="2024-01-01T00:00:00",
            trigger_reason="drift_detected",
            model_name="test_model",
            old_version="1.0.0",
            new_version="1.0.1",
            performance_improvement=0.05,
            training_duration_minutes=15.5,
            data_size=2000,
            success=True
        )
        
        assert event.trigger_reason == "drift_detected"
        assert event.performance_improvement == 0.05
        assert event.success is True
        assert event.error_message is None


if __name__ == "__main__":
    pytest.main([__file__])