"""
Example usage of the model training pipeline and incremental learning system.
"""

import logging
import sys
import os
from datetime import datetime, timedelta

# Add the parent directory to the path
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from training.pipeline import ModelTrainingPipeline
from training.incremental import IncrementalLearningSystem, ModelDriftDetector
from training.evaluator import ModelEvaluator

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


def demonstrate_training_pipeline():
    """Demonstrate the model training pipeline."""
    logger.info("=== Model Training Pipeline Demo ===")
    
    try:
        # Initialize training pipeline
        # Note: In a real environment, you'd provide actual InfluxDB credentials
        pipeline = ModelTrainingPipeline(
            influx_url="http://localhost:8086",
            influx_token="demo-token",
            influx_org="demo-org",
            influx_bucket="demo-bucket",
            models_directory="demo_models",
            training_config_path="training/config.json"
        )
        
        logger.info("Training pipeline initialized successfully")
        
        # Demonstrate configuration loading
        config = pipeline.training_config
        logger.info(f"Loaded configuration with {len(config)} sections")
        
        # Demonstrate data validation
        import pandas as pd
        import numpy as np
        
        # Create sample data for validation
        sample_data = pd.DataFrame({
            'timestamp': pd.date_range('2024-01-01', periods=1000, freq='1min'),
            'feature_1': np.random.random(1000),
            'feature_2': np.random.random(1000),
            'feature_3': np.random.random(1000)
        })
        
        validation_result = pipeline.validate_training_data(sample_data)
        logger.info(f"Data validation result: {validation_result['is_valid']}")
        logger.info(f"Data metrics: {validation_result['metrics']}")
        
        # Demonstrate training history
        training_history = pipeline.get_training_history()
        logger.info(f"Training history contains {len(training_history)} entries")
        
        logger.info("Training pipeline demo completed successfully")
        
    except Exception as e:
        logger.error(f"Training pipeline demo failed: {e}")


def demonstrate_model_evaluator():
    """Demonstrate the model evaluator."""
    logger.info("=== Model Evaluator Demo ===")
    
    try:
        evaluator = ModelEvaluator()
        
        # Create mock evaluation data
        import numpy as np
        
        # Simulate anomaly detection evaluation
        y_true_anomaly = np.random.choice([0, 1], size=1000, p=[0.95, 0.05])
        anomaly_scores = np.random.random(1000)
        
        # Simulate a mock model for evaluation
        class MockAnomalyModel:
            def __init__(self):
                self.model_name = "demo_anomaly_model"
                self.model_version = "1.0.0"
            
            def predict(self, X):
                return {"anomaly_scores": anomaly_scores}
        
        mock_model = MockAnomalyModel()
        X_test = np.random.random((1000, 5))
        
        # Evaluate the mock model
        evaluation_result = evaluator.evaluate_anomaly_detection_model(
            mock_model, X_test, y_true_anomaly
        )
        
        logger.info(f"Anomaly detection evaluation completed")
        logger.info(f"F1 Score: {evaluation_result['basic_metrics']['f1_score']:.3f}")
        logger.info(f"Precision: {evaluation_result['basic_metrics']['precision']:.3f}")
        logger.info(f"Recall: {evaluation_result['basic_metrics']['recall']:.3f}")
        
        # Generate evaluation report
        report = evaluator.generate_evaluation_report(evaluation_result)
        logger.info("Generated evaluation report")
        
        # Demonstrate model comparison
        evaluation_results = [evaluation_result]  # In practice, you'd have multiple results
        comparison = evaluator.compare_models(evaluation_results, metric="f1_score")
        logger.info(f"Model comparison completed: {len(comparison['models'])} models compared")
        
        logger.info("Model evaluator demo completed successfully")
        
    except Exception as e:
        logger.error(f"Model evaluator demo failed: {e}")


def demonstrate_drift_detector():
    """Demonstrate the drift detector."""
    logger.info("=== Drift Detector Demo ===")
    
    try:
        drift_detector = ModelDriftDetector(window_size=50, drift_threshold=0.05)
        
        # Simulate stable performance
        import numpy as np
        logger.info("Adding stable performance samples...")
        for i in range(30):
            performance = 0.85 + np.random.normal(0, 0.02)
            drift_detector.add_performance_sample("stable_model", performance)
        
        # Check for drift (should be no drift)
        drift_result = drift_detector.detect_drift("stable_model")
        logger.info(f"Stable model drift detected: {drift_result['drift_detected']}")
        logger.info(f"Drift score: {drift_result['drift_score']:.4f}")
        
        # Simulate performance degradation
        logger.info("Adding degraded performance samples...")
        for i in range(20):
            performance = 0.70 + np.random.normal(0, 0.02)  # Significant drop
            drift_detector.add_performance_sample("degraded_model", performance)
        
        # Add some baseline performance first
        for i in range(30):
            performance = 0.85 + np.random.normal(0, 0.02)
            drift_detector.add_performance_sample("degraded_model", performance)
        
        # Add degraded performance
        for i in range(20):
            performance = 0.70 + np.random.normal(0, 0.02)
            drift_detector.add_performance_sample("degraded_model", performance)
        
        # Check for drift (should detect drift)
        drift_result = drift_detector.detect_drift("degraded_model")
        logger.info(f"Degraded model drift detected: {drift_result['drift_detected']}")
        logger.info(f"Drift score: {drift_result['drift_score']:.4f}")
        logger.info(f"Performance change: {drift_result['performance_change']:.4f}")
        
        # Get drift summary
        summary = drift_detector.get_drift_summary()
        logger.info(f"Drift summary for {len(summary)} models")
        
        logger.info("Drift detector demo completed successfully")
        
    except Exception as e:
        logger.error(f"Drift detector demo failed: {e}")


def demonstrate_incremental_learning():
    """Demonstrate the incremental learning system."""
    logger.info("=== Incremental Learning System Demo ===")
    
    try:
        # Create a mock training pipeline
        from unittest.mock import Mock
        
        mock_pipeline = Mock()
        mock_pipeline.model_manager = Mock()
        mock_pipeline.model_manager.list_models.return_value = [
            {"model_name": "demo_model", "model_version": "1.0.0"}
        ]
        
        # Initialize incremental learning system
        config = {
            "weekly_retraining": {"enabled": False},
            "drift_based_retraining": {"enabled": False},
            "performance_based_retraining": {"enabled": False}
        }
        
        incremental_system = IncrementalLearningSystem(
            mock_pipeline,
            retraining_config=config,
            performance_tracking_dir="demo_tracking"
        )
        
        logger.info("Incremental learning system initialized")
        
        # Demonstrate performance tracking
        performance_metrics = {
            "accuracy": 0.92,
            "precision": 0.88,
            "recall": 0.90,
            "f1_score": 0.89
        }
        
        incremental_system.track_model_performance(
            "demo_model", "1.0.0", performance_metrics, data_size=1000
        )
        
        logger.info("Performance tracking demonstrated")
        
        # Add more performance samples to demonstrate drift detection
        import numpy as np
        for i in range(20):
            metrics = {
                "f1_score": 0.89 + np.random.normal(0, 0.02),
                "precision": 0.88 + np.random.normal(0, 0.02),
                "recall": 0.90 + np.random.normal(0, 0.02),
                "accuracy": 0.92 + np.random.normal(0, 0.02)
            }
            incremental_system.track_model_performance(
                "demo_model", "1.0.0", metrics, data_size=1000
            )
        
        # Get performance summary
        summary = incremental_system.get_performance_summary("demo_model")
        logger.info(f"Performance summary: avg F1 = {summary['demo_model']['avg_f1_score']:.3f}")
        
        # Get retraining summary
        retraining_summary = incremental_system.get_retraining_summary()
        logger.info(f"Retraining summary: {retraining_summary}")
        
        # Close the system
        incremental_system.close()
        
        logger.info("Incremental learning system demo completed successfully")
        
    except Exception as e:
        logger.error(f"Incremental learning system demo failed: {e}")


def main():
    """Run all demonstrations."""
    logger.info("Starting ML Training System Demonstrations")
    
    # Run demonstrations
    demonstrate_training_pipeline()
    print()
    
    demonstrate_model_evaluator()
    print()
    
    demonstrate_drift_detector()
    print()
    
    demonstrate_incremental_learning()
    print()
    
    logger.info("All demonstrations completed")


if __name__ == "__main__":
    main()