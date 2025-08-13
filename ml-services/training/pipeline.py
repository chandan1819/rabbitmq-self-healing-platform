"""
Automated model training pipeline with historical data validation.
"""

import logging
import json
import os
from datetime import datetime, timedelta
from typing import Dict, List, Optional, Any, Tuple
from pathlib import Path
import pandas as pd
import numpy as np
from sklearn.model_selection import train_test_split, cross_val_score
from sklearn.metrics import accuracy_score, precision_score, recall_score, f1_score
from sklearn.metrics import mean_squared_error, mean_absolute_error, r2_score

import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from models.base import BaseModel, ModelManager
from models.anomaly_detection import IsolationForestAnomalyDetector, StatisticalAnomalyDetector
from models.failure_prediction import LSTMFailurePredictionModel, ARIMAFailurePredictionModel
from training_data.service import TrainingDataService

logger = logging.getLogger(__name__)


class ModelTrainingPipeline:
    """Automated training pipeline for ML models."""
    
    def __init__(
        self,
        influx_url: str,
        influx_token: str,
        influx_org: str,
        influx_bucket: str,
        models_directory: str = "models",
        training_config_path: str = "training/config.json"
    ):
        """Initialize the training pipeline."""
        self.data_service = TrainingDataService(
            influx_url, influx_token, influx_org, influx_bucket
        )
        self.model_manager = ModelManager(models_directory)
        self.training_config = self._load_training_config(training_config_path)
        self.training_history = []
        
    def _load_training_config(self, config_path: str) -> Dict[str, Any]:
        """Load training configuration."""
        default_config = {
            "data_validation": {
                "min_data_quality_score": 0.8,
                "min_training_samples": 1000,
                "max_missing_data_percentage": 10.0
            },
            "model_configs": {
                "isolation_forest": {
                    "contamination": 0.05,
                    "n_estimators": 100,
                    "random_state": 42
                },
                "statistical_anomaly": {
                    "z_score_threshold": 3.0,
                    "iqr_multiplier": 1.5
                },
                "lstm_failure": {
                    "sequence_length": 60,
                    "prediction_horizon": 15,
                    "hidden_units": 50,
                    "epochs": 100
                },
                "arima_failure": {
                    "order": [1, 1, 1],
                    "seasonal_order": [1, 1, 1, 24]
                }
            },
            "validation": {
                "test_size": 0.2,
                "cv_folds": 5,
                "performance_thresholds": {
                    "anomaly_detection": {
                        "min_f1_score": 0.8,
                        "max_false_positive_rate": 0.05
                    },
                    "failure_prediction": {
                        "min_r2_score": 0.7,
                        "max_mae": 0.1
                    }
                }
            }
        }
        
        try:
            if os.path.exists(config_path):
                with open(config_path, 'r') as f:
                    config = json.load(f)
                # Merge with defaults
                for key, value in default_config.items():
                    if key not in config:
                        config[key] = value
                return config
            else:
                # Create default config file
                os.makedirs(os.path.dirname(config_path), exist_ok=True)
                with open(config_path, 'w') as f:
                    json.dump(default_config, f, indent=2)
                return default_config
        except Exception as e:
            logger.warning(f"Error loading config, using defaults: {e}")
            return default_config
    
    def validate_training_data(
        self, 
        data: pd.DataFrame, 
        min_samples: int = None
    ) -> Dict[str, Any]:
        """Validate training data quality and completeness."""
        if min_samples is None:
            min_samples = self.training_config["data_validation"]["min_training_samples"]
        
        validation_results = {
            "is_valid": True,
            "issues": [],
            "metrics": {}
        }
        
        # Check data size
        if len(data) < min_samples:
            validation_results["is_valid"] = False
            validation_results["issues"].append(
                f"Insufficient data: {len(data)} < {min_samples} required samples"
            )
        
        # Check for missing values
        missing_percentage = (data.isnull().sum().sum() / (len(data) * len(data.columns))) * 100
        validation_results["metrics"]["missing_data_percentage"] = missing_percentage
        
        max_missing = self.training_config["data_validation"]["max_missing_data_percentage"]
        if missing_percentage > max_missing:
            validation_results["is_valid"] = False
            validation_results["issues"].append(
                f"Too much missing data: {missing_percentage:.1f}% > {max_missing}% threshold"
            )
        
        # Check data distribution
        numeric_columns = data.select_dtypes(include=[np.number]).columns
        for col in numeric_columns:
            if data[col].std() == 0:
                validation_results["issues"].append(f"Column {col} has zero variance")
        
        # Check temporal consistency (if timestamp column exists)
        if 'timestamp' in data.columns:
            time_gaps = data['timestamp'].diff().dropna()
            if time_gaps.std() > time_gaps.mean():
                validation_results["issues"].append("Irregular time intervals detected")
        
        validation_results["metrics"]["total_samples"] = len(data)
        validation_results["metrics"]["feature_count"] = len(data.columns)
        validation_results["metrics"]["date_range"] = {
            "start": data['timestamp'].min().isoformat() if 'timestamp' in data.columns else None,
            "end": data['timestamp'].max().isoformat() if 'timestamp' in data.columns else None
        }
        
        logger.info(f"Data validation completed: {'PASSED' if validation_results['is_valid'] else 'FAILED'}")
        return validation_results
    
    def train_anomaly_detection_models(
        self, 
        days_of_history: int = 30
    ) -> Dict[str, Any]:
        """Train anomaly detection models."""
        logger.info("Starting anomaly detection model training")
        
        # Prepare training data
        features, labels = self.data_service.prepare_anomaly_training_data(days_of_history)
        
        # Validate data
        validation_results = self.validate_training_data(features)
        if not validation_results["is_valid"]:
            raise ValueError(f"Data validation failed: {validation_results['issues']}")
        
        # Split data
        X_train, X_test, y_train, y_test = train_test_split(
            features, labels, 
            test_size=self.training_config["validation"]["test_size"],
            random_state=42,
            stratify=labels
        )
        
        training_results = {}
        
        # Train Isolation Forest
        logger.info("Training Isolation Forest model")
        iso_forest = IsolationForestAnomalyDetector(
            "isolation_forest_anomaly", "1.0.0"
        )
        
        iso_config = self.training_config["model_configs"]["isolation_forest"]
        iso_forest.contamination = iso_config["contamination"]
        iso_forest.n_estimators = iso_config["n_estimators"]
        iso_forest.random_state = iso_config["random_state"]
        
        iso_training_result = iso_forest.train(X_train, y_train)
        iso_predictions = iso_forest.predict(X_test)
        
        # Evaluate Isolation Forest
        iso_metrics = self._evaluate_anomaly_model(y_test, iso_predictions["anomaly_scores"])
        training_results["isolation_forest"] = {
            "training_result": iso_training_result,
            "evaluation_metrics": iso_metrics,
            "model_info": iso_forest.get_model_info()
        }
        
        # Register and save model
        self.model_manager.register_model(iso_forest)
        self.model_manager.save_model("isolation_forest_anomaly", "1.0.0")
        
        # Train Statistical Anomaly Detector
        logger.info("Training Statistical Anomaly Detector")
        stat_detector = StatisticalAnomalyDetector(
            "statistical_anomaly", "1.0.0"
        )
        
        stat_config = self.training_config["model_configs"]["statistical_anomaly"]
        stat_detector.z_score_threshold = stat_config["z_score_threshold"]
        stat_detector.iqr_multiplier = stat_config["iqr_multiplier"]
        
        stat_training_result = stat_detector.train(X_train, y_train)
        stat_predictions = stat_detector.predict(X_test)
        
        # Evaluate Statistical model
        stat_metrics = self._evaluate_anomaly_model(y_test, stat_predictions["anomaly_scores"])
        training_results["statistical_anomaly"] = {
            "training_result": stat_training_result,
            "evaluation_metrics": stat_metrics,
            "model_info": stat_detector.get_model_info()
        }
        
        # Register and save model
        self.model_manager.register_model(stat_detector)
        self.model_manager.save_model("statistical_anomaly", "1.0.0")
        
        # Record training session
        training_session = {
            "timestamp": datetime.utcnow().isoformat(),
            "model_type": "anomaly_detection",
            "training_data_size": len(X_train),
            "validation_data_size": len(X_test),
            "data_validation": validation_results,
            "results": training_results
        }
        self.training_history.append(training_session)
        
        logger.info("Anomaly detection model training completed")
        return training_results
    
    def train_failure_prediction_models(
        self,
        metric_type: str,
        node_id: str,
        days_of_history: int = 30
    ) -> Dict[str, Any]:
        """Train failure prediction models for specific metric/node."""
        logger.info(f"Training failure prediction models for {metric_type}/{node_id}")
        
        # Prepare time series data
        ts_data = self.data_service.prepare_time_series_data(
            metric_type, node_id, days_of_history
        )
        
        # Validate data
        validation_results = self.validate_training_data(
            pd.DataFrame(ts_data["X_train"].reshape(-1, ts_data["X_train"].shape[-1]))
        )
        
        training_results = {}
        
        # Train ARIMA model
        logger.info("Training ARIMA failure prediction model")
        arima_model = ARIMAFailurePredictionModel(
            f"arima_failure_{metric_type}_{node_id}", "1.0.0"
        )
        
        arima_config = self.training_config["model_configs"]["arima_failure"]
        arima_model.set_hyperparameters(
            order=tuple(arima_config["order"]),
            seasonal_order=tuple(arima_config["seasonal_order"])
        )
        
        # For ARIMA, we need 1D time series data
        train_values = ts_data["y_train"].flatten()
        val_values = ts_data["y_val"].flatten()
        
        arima_training_result = arima_model.train(train_values)
        arima_predictions_result = arima_model.predict()
        arima_predictions = np.array(arima_predictions_result["predictions"])
        
        # Evaluate ARIMA - truncate predictions to match validation length
        arima_pred_truncated = arima_predictions[:len(val_values)]
        arima_metrics = self._evaluate_regression_model(val_values, arima_pred_truncated)
        training_results["arima"] = {
            "training_result": arima_training_result,
            "evaluation_metrics": arima_metrics,
            "model_info": arima_model.get_model_info()
        }
        
        # Register and save model
        self.model_manager.register_model(arima_model)
        self.model_manager.save_model(f"arima_failure_{metric_type}_{node_id}", "1.0.0")
        
        # Record training session
        training_session = {
            "timestamp": datetime.utcnow().isoformat(),
            "model_type": "failure_prediction",
            "metric_type": metric_type,
            "node_id": node_id,
            "training_data_size": len(ts_data["X_train"]),
            "validation_data_size": len(ts_data["X_val"]),
            "data_validation": validation_results,
            "results": training_results
        }
        self.training_history.append(training_session)
        
        logger.info("Failure prediction model training completed")
        return training_results
    
    def _evaluate_anomaly_model(
        self, 
        y_true: np.ndarray, 
        anomaly_scores: np.ndarray
    ) -> Dict[str, float]:
        """Evaluate anomaly detection model performance."""
        # Convert scores to binary predictions using threshold
        threshold = np.percentile(anomaly_scores, 95)  # Top 5% as anomalies
        y_pred = (anomaly_scores > threshold).astype(int)
        
        metrics = {
            "accuracy": accuracy_score(y_true, y_pred),
            "precision": precision_score(y_true, y_pred, zero_division=0),
            "recall": recall_score(y_true, y_pred, zero_division=0),
            "f1_score": f1_score(y_true, y_pred, zero_division=0),
            "false_positive_rate": np.sum((y_pred == 1) & (y_true == 0)) / np.sum(y_true == 0),
            "threshold_used": threshold
        }
        
        return metrics
    
    def _evaluate_regression_model(
        self, 
        y_true: np.ndarray, 
        y_pred: np.ndarray
    ) -> Dict[str, float]:
        """Evaluate regression model performance."""
        metrics = {
            "mse": mean_squared_error(y_true, y_pred),
            "mae": mean_absolute_error(y_true, y_pred),
            "rmse": np.sqrt(mean_squared_error(y_true, y_pred)),
            "r2_score": r2_score(y_true, y_pred),
            "mape": np.mean(np.abs((y_true - y_pred) / y_true)) * 100
        }
        
        return metrics
    
    def validate_model_performance(
        self, 
        model_name: str, 
        model_version: str = "1.0.0"
    ) -> Dict[str, Any]:
        """Validate model performance against thresholds."""
        model = self.model_manager.get_model(model_name, model_version)
        if not model:
            raise ValueError(f"Model not found: {model_name}_{model_version}")
        
        # Find the latest training results for this model
        latest_training = None
        for session in reversed(self.training_history):
            if model_name in str(session.get("results", {})):
                latest_training = session
                break
        
        if not latest_training:
            return {"validation_status": "no_training_data", "is_valid": False}
        
        # Get performance thresholds
        thresholds = self.training_config["validation"]["performance_thresholds"]
        
        validation_result = {
            "validation_status": "passed",
            "is_valid": True,
            "issues": [],
            "metrics": latest_training["results"]
        }
        
        # Check anomaly detection thresholds
        if "anomaly" in model_name:
            anomaly_thresholds = thresholds["anomaly_detection"]
            
            for model_type, results in latest_training["results"].items():
                metrics = results["evaluation_metrics"]
                
                if metrics["f1_score"] < anomaly_thresholds["min_f1_score"]:
                    validation_result["is_valid"] = False
                    validation_result["issues"].append(
                        f"{model_type} F1 score {metrics['f1_score']:.3f} below threshold "
                        f"{anomaly_thresholds['min_f1_score']}"
                    )
                
                if metrics["false_positive_rate"] > anomaly_thresholds["max_false_positive_rate"]:
                    validation_result["is_valid"] = False
                    validation_result["issues"].append(
                        f"{model_type} false positive rate {metrics['false_positive_rate']:.3f} "
                        f"above threshold {anomaly_thresholds['max_false_positive_rate']}"
                    )
        
        # Check failure prediction thresholds
        elif "failure" in model_name:
            failure_thresholds = thresholds["failure_prediction"]
            
            for model_type, results in latest_training["results"].items():
                metrics = results["evaluation_metrics"]
                
                if metrics["r2_score"] < failure_thresholds["min_r2_score"]:
                    validation_result["is_valid"] = False
                    validation_result["issues"].append(
                        f"{model_type} R² score {metrics['r2_score']:.3f} below threshold "
                        f"{failure_thresholds['min_r2_score']}"
                    )
                
                if metrics["mae"] > failure_thresholds["max_mae"]:
                    validation_result["is_valid"] = False
                    validation_result["issues"].append(
                        f"{model_type} MAE {metrics['mae']:.3f} above threshold "
                        f"{failure_thresholds['max_mae']}"
                    )
        
        if not validation_result["is_valid"]:
            validation_result["validation_status"] = "failed"
        
        return validation_result
    
    def run_full_training_pipeline(
        self, 
        days_of_history: int = 30,
        metric_types: List[str] = None,
        node_ids: List[str] = None
    ) -> Dict[str, Any]:
        """Run the complete training pipeline."""
        logger.info("Starting full training pipeline")
        
        pipeline_results = {
            "start_time": datetime.utcnow().isoformat(),
            "anomaly_detection": {},
            "failure_prediction": {},
            "validation_results": {},
            "overall_status": "success"
        }
        
        try:
            # Train anomaly detection models
            pipeline_results["anomaly_detection"] = self.train_anomaly_detection_models(
                days_of_history
            )
            
            # Validate anomaly models
            for model_name in ["isolation_forest_anomaly", "statistical_anomaly"]:
                validation = self.validate_model_performance(model_name)
                pipeline_results["validation_results"][model_name] = validation
                
                if not validation["is_valid"]:
                    pipeline_results["overall_status"] = "validation_failed"
            
            # Train failure prediction models for each metric/node combination
            if metric_types and node_ids:
                for metric_type in metric_types:
                    for node_id in node_ids:
                        try:
                            key = f"{metric_type}_{node_id}"
                            pipeline_results["failure_prediction"][key] = \
                                self.train_failure_prediction_models(
                                    metric_type, node_id, days_of_history
                                )
                            
                            # Validate failure prediction model
                            model_name = f"arima_failure_{metric_type}_{node_id}"
                            validation = self.validate_model_performance(model_name)
                            pipeline_results["validation_results"][model_name] = validation
                            
                            if not validation["is_valid"]:
                                pipeline_results["overall_status"] = "validation_failed"
                                
                        except Exception as e:
                            logger.error(f"Failed to train model for {key}: {e}")
                            pipeline_results["failure_prediction"][key] = {"error": str(e)}
            
        except Exception as e:
            logger.error(f"Training pipeline failed: {e}")
            pipeline_results["overall_status"] = "failed"
            pipeline_results["error"] = str(e)
        
        pipeline_results["end_time"] = datetime.utcnow().isoformat()
        
        # Save pipeline results
        self._save_pipeline_results(pipeline_results)
        
        logger.info(f"Training pipeline completed with status: {pipeline_results['overall_status']}")
        return pipeline_results
    
    def _save_pipeline_results(self, results: Dict[str, Any]):
        """Save pipeline results to file."""
        try:
            results_dir = Path("training/results")
            results_dir.mkdir(parents=True, exist_ok=True)
            
            timestamp = datetime.utcnow().strftime("%Y%m%d_%H%M%S")
            results_file = results_dir / f"training_results_{timestamp}.json"
            
            with open(results_file, 'w') as f:
                json.dump(results, f, indent=2, default=str)
            
            logger.info(f"Training results saved to {results_file}")
            
        except Exception as e:
            logger.error(f"Failed to save training results: {e}")
    
    def get_training_history(self) -> List[Dict[str, Any]]:
        """Get training history."""
        return self.training_history.copy()
    
    def close(self):
        """Close connections and cleanup resources."""
        if self.data_service:
            self.data_service.close()