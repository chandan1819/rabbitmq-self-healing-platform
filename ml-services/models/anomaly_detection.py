"""
Anomaly detection models for RabbitMQ metrics.
"""

import logging
from typing import Dict, List, Any, Optional, Union, Tuple
import numpy as np
import pandas as pd
from sklearn.ensemble import IsolationForest
from sklearn.svm import OneClassSVM
from sklearn.preprocessing import StandardScaler
from sklearn.metrics import classification_report, confusion_matrix
import joblib

from .base import BaseModel

logger = logging.getLogger(__name__)


class IsolationForestAnomalyDetector(BaseModel):
    """Isolation Forest-based anomaly detection model."""
    
    def __init__(self, model_name: str = "isolation_forest", model_version: str = "1.0.0"):
        """Initialize Isolation Forest anomaly detector."""
        super().__init__(model_name, model_version)
        self.contamination = 0.1  # Expected proportion of anomalies
        self.n_estimators = 100
        self.random_state = 42
        self.scaler = StandardScaler()
        self.model = None
    
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """
        Train the Isolation Forest model.
        
        Args:
            X: Training features
            y: Not used for unsupervised learning (optional for evaluation)
            
        Returns:
            Training metrics dictionary
        """
        try:
            logger.info(f"Training Isolation Forest with {len(X)} samples")
            
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Scale features
            X_scaled = self.scaler.fit_transform(X)
            
            # Initialize and train model
            self.model = IsolationForest(
                contamination=self.contamination,
                n_estimators=self.n_estimators,
                random_state=self.random_state,
                n_jobs=-1
            )
            
            self.model.fit(X_scaled)
            self.is_trained = True
            
            # Calculate training metrics
            anomaly_scores = self.model.decision_function(X_scaled)
            predictions = self.model.predict(X_scaled)
            
            # Count anomalies (predictions = -1 for anomalies, 1 for normal)
            n_anomalies = np.sum(predictions == -1)
            anomaly_rate = n_anomalies / len(X)
            
            training_metrics = {
                'training_samples': len(X),
                'features': X.shape[1],
                'n_estimators': self.n_estimators,
                'contamination': self.contamination,
                'detected_anomalies': int(n_anomalies),
                'anomaly_rate': float(anomaly_rate),
                'score_mean': float(np.mean(anomaly_scores)),
                'score_std': float(np.std(anomaly_scores)),
                'score_min': float(np.min(anomaly_scores)),
                'score_max': float(np.max(anomaly_scores))
            }
            
            # If ground truth labels are provided, calculate additional metrics
            if y is not None:
                y_binary = np.array(y)
                # Convert predictions to binary (1 for anomaly, 0 for normal)
                pred_binary = (predictions == -1).astype(int)
                
                # Calculate classification metrics
                from sklearn.metrics import precision_score, recall_score, f1_score
                
                training_metrics.update({
                    'precision': float(precision_score(y_binary, pred_binary, zero_division=0)),
                    'recall': float(recall_score(y_binary, pred_binary, zero_division=0)),
                    'f1_score': float(f1_score(y_binary, pred_binary, zero_division=0)),
                    'true_positives': int(np.sum((y_binary == 1) & (pred_binary == 1))),
                    'false_positives': int(np.sum((y_binary == 0) & (pred_binary == 1))),
                    'true_negatives': int(np.sum((y_binary == 0) & (pred_binary == 0))),
                    'false_negatives': int(np.sum((y_binary == 1) & (pred_binary == 0)))
                })
            
            self.training_metadata = training_metrics
            logger.info(f"Training completed. Detected {n_anomalies} anomalies ({anomaly_rate:.2%})")
            
            return training_metrics
            
        except Exception as e:
            logger.error(f"Error training Isolation Forest: {str(e)}")
            raise
    
    def predict(self, X: Union[np.ndarray, pd.DataFrame]) -> Dict[str, Any]:
        """
        Predict anomalies and return detailed results.
        
        Args:
            X: Input features
            
        Returns:
            Dictionary with predictions, scores, and metadata
        """
        if not self.is_trained:
            raise ValueError("Model must be trained before making predictions")
        
        try:
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Scale features using fitted scaler
            X_scaled = self.scaler.transform(X)
            
            # Get predictions and scores
            predictions = self.model.predict(X_scaled)
            anomaly_scores = self.model.decision_function(X_scaled)
            
            # Convert predictions to binary (1 for anomaly, 0 for normal)
            binary_predictions = (predictions == -1).astype(int)
            
            # Calculate confidence scores (normalize decision function scores)
            # Higher absolute scores indicate higher confidence
            confidence_scores = np.abs(anomaly_scores)
            confidence_scores = (confidence_scores - confidence_scores.min()) / (
                confidence_scores.max() - confidence_scores.min() + 1e-8
            )
            
            result = {
                'predictions': binary_predictions.tolist(),
                'anomaly_scores': anomaly_scores.tolist(),
                'confidence_scores': confidence_scores.tolist(),
                'n_anomalies': int(np.sum(binary_predictions)),
                'anomaly_rate': float(np.mean(binary_predictions)),
                'score_statistics': {
                    'mean': float(np.mean(anomaly_scores)),
                    'std': float(np.std(anomaly_scores)),
                    'min': float(np.min(anomaly_scores)),
                    'max': float(np.max(anomaly_scores))
                }
            }
            
            return result
            
        except Exception as e:
            logger.error(f"Error making predictions: {str(e)}")
            raise
    
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        try:
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            if not isinstance(X, np.ndarray):
                return False
            
            if len(X.shape) != 2:
                return False
            
            if X.shape[0] == 0 or X.shape[1] == 0:
                return False
            
            # Check for non-finite values
            if not np.all(np.isfinite(X)):
                return False
            
            return True
            
        except Exception:
            return False
    
    def set_hyperparameters(self, contamination: float = 0.1, n_estimators: int = 100):
        """Set model hyperparameters."""
        self.contamination = contamination
        self.n_estimators = n_estimators
        
        # Reset training status if hyperparameters change
        if self.is_trained:
            logger.info("Hyperparameters changed. Model needs to be retrained.")
            self.is_trained = False


class StatisticalAnomalyDetector(BaseModel):
    """Statistical anomaly detection using Z-score and IQR methods."""
    
    def __init__(self, model_name: str = "statistical_detector", model_version: str = "1.0.0"):
        """Initialize statistical anomaly detector."""
        super().__init__(model_name, model_version)
        self.z_threshold = 3.0  # Z-score threshold
        self.iqr_multiplier = 1.5  # IQR multiplier
        self.statistics = {}
        self.method = "combined"  # "zscore", "iqr", or "combined"
    
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """
        Train the statistical model by computing baseline statistics.
        
        Args:
            X: Training features
            y: Optional ground truth labels for evaluation
            
        Returns:
            Training metrics dictionary
        """
        try:
            logger.info(f"Training statistical detector with {len(X)} samples")
            
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Calculate statistics for each feature
            self.statistics = {
                'mean': np.mean(X, axis=0),
                'std': np.std(X, axis=0),
                'median': np.median(X, axis=0),
                'q1': np.percentile(X, 25, axis=0),
                'q3': np.percentile(X, 75, axis=0),
                'iqr': np.percentile(X, 75, axis=0) - np.percentile(X, 25, axis=0),
                'min': np.min(X, axis=0),
                'max': np.max(X, axis=0)
            }
            
            self.is_trained = True
            
            # Test on training data to get baseline metrics
            predictions = self.predict(X)
            
            training_metrics = {
                'training_samples': len(X),
                'features': X.shape[1],
                'z_threshold': self.z_threshold,
                'iqr_multiplier': self.iqr_multiplier,
                'method': self.method,
                'detected_anomalies': predictions['n_anomalies'],
                'anomaly_rate': predictions['anomaly_rate'],
                'feature_statistics': {
                    'mean_values': self.statistics['mean'].tolist(),
                    'std_values': self.statistics['std'].tolist(),
                    'iqr_values': self.statistics['iqr'].tolist()
                }
            }
            
            # If ground truth labels are provided, calculate additional metrics
            if y is not None:
                y_binary = np.array(y)
                pred_binary = np.array(predictions['predictions'])
                
                from sklearn.metrics import precision_score, recall_score, f1_score
                
                training_metrics.update({
                    'precision': float(precision_score(y_binary, pred_binary, zero_division=0)),
                    'recall': float(recall_score(y_binary, pred_binary, zero_division=0)),
                    'f1_score': float(f1_score(y_binary, pred_binary, zero_division=0))
                })
            
            self.training_metadata = training_metrics
            logger.info(f"Training completed. Method: {self.method}")
            
            return training_metrics
            
        except Exception as e:
            logger.error(f"Error training statistical detector: {str(e)}")
            raise
    
    def predict(self, X: Union[np.ndarray, pd.DataFrame]) -> Dict[str, Any]:
        """
        Predict anomalies using statistical methods.
        
        Args:
            X: Input features
            
        Returns:
            Dictionary with predictions and scores
        """
        if not self.is_trained:
            raise ValueError("Model must be trained before making predictions")
        
        try:
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            n_samples, n_features = X.shape
            
            # Initialize anomaly indicators
            zscore_anomalies = np.zeros((n_samples, n_features), dtype=bool)
            iqr_anomalies = np.zeros((n_samples, n_features), dtype=bool)
            
            # Z-score based detection
            z_scores = np.abs((X - self.statistics['mean']) / (self.statistics['std'] + 1e-8))
            zscore_anomalies = z_scores > self.z_threshold
            
            # IQR based detection
            lower_bound = self.statistics['q1'] - self.iqr_multiplier * self.statistics['iqr']
            upper_bound = self.statistics['q3'] + self.iqr_multiplier * self.statistics['iqr']
            iqr_anomalies = (X < lower_bound) | (X > upper_bound)
            
            # Combine methods based on selected approach
            if self.method == "zscore":
                feature_anomalies = zscore_anomalies
                anomaly_scores = np.max(z_scores, axis=1)
            elif self.method == "iqr":
                feature_anomalies = iqr_anomalies
                # Calculate IQR-based scores
                iqr_scores = np.maximum(
                    (lower_bound - X) / (self.statistics['iqr'] + 1e-8),
                    (X - upper_bound) / (self.statistics['iqr'] + 1e-8)
                )
                iqr_scores = np.maximum(iqr_scores, 0)  # Only positive scores
                anomaly_scores = np.max(iqr_scores, axis=1)
            else:  # combined
                feature_anomalies = zscore_anomalies | iqr_anomalies
                # Combine scores (take maximum)
                iqr_scores = np.maximum(
                    (lower_bound - X) / (self.statistics['iqr'] + 1e-8),
                    (X - upper_bound) / (self.statistics['iqr'] + 1e-8)
                )
                iqr_scores = np.maximum(iqr_scores, 0)
                combined_scores = np.maximum(np.max(z_scores, axis=1), np.max(iqr_scores, axis=1))
                anomaly_scores = combined_scores
            
            # Sample-level anomaly detection (any feature anomalous)
            sample_anomalies = np.any(feature_anomalies, axis=1).astype(int)
            
            # Calculate confidence scores
            confidence_scores = anomaly_scores / (np.max(anomaly_scores) + 1e-8)
            
            result = {
                'predictions': sample_anomalies.tolist(),
                'anomaly_scores': anomaly_scores.tolist(),
                'confidence_scores': confidence_scores.tolist(),
                'feature_anomalies': feature_anomalies.tolist(),
                'z_scores': z_scores.tolist(),
                'n_anomalies': int(np.sum(sample_anomalies)),
                'anomaly_rate': float(np.mean(sample_anomalies)),
                'method_used': self.method,
                'score_statistics': {
                    'mean': float(np.mean(anomaly_scores)),
                    'std': float(np.std(anomaly_scores)),
                    'min': float(np.min(anomaly_scores)),
                    'max': float(np.max(anomaly_scores))
                }
            }
            
            return result
            
        except Exception as e:
            logger.error(f"Error making predictions: {str(e)}")
            raise
    
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        try:
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            if not isinstance(X, np.ndarray):
                return False
            
            if len(X.shape) != 2:
                return False
            
            if X.shape[0] == 0 or X.shape[1] == 0:
                return False
            
            # Check for non-finite values
            if not np.all(np.isfinite(X)):
                return False
            
            # Check if feature count matches training data
            if self.is_trained and X.shape[1] != len(self.statistics['mean']):
                return False
            
            return True
            
        except Exception:
            return False
    
    def set_hyperparameters(self, z_threshold: float = 3.0, iqr_multiplier: float = 1.5, method: str = "combined"):
        """Set detector hyperparameters."""
        self.z_threshold = z_threshold
        self.iqr_multiplier = iqr_multiplier
        
        if method not in ["zscore", "iqr", "combined"]:
            raise ValueError("Method must be 'zscore', 'iqr', or 'combined'")
        
        self.method = method
        
        # Reset training status if hyperparameters change
        if self.is_trained:
            logger.info("Hyperparameters changed. Model needs to be retrained.")
            self.is_trained = False


class OneClassSVMAnomalyDetector(BaseModel):
    """One-Class SVM anomaly detection model."""
    
    def __init__(self, model_name: str = "oneclass_svm", model_version: str = "1.0.0"):
        """Initialize One-Class SVM anomaly detector."""
        super().__init__(model_name, model_version)
        self.nu = 0.1  # Upper bound on fraction of training errors
        self.kernel = "rbf"
        self.gamma = "scale"
        self.scaler = StandardScaler()
        self.model = None
    
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """
        Train the One-Class SVM model.
        
        Args:
            X: Training features
            y: Optional ground truth labels for evaluation
            
        Returns:
            Training metrics dictionary
        """
        try:
            logger.info(f"Training One-Class SVM with {len(X)} samples")
            
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Scale features
            X_scaled = self.scaler.fit_transform(X)
            
            # Initialize and train model
            self.model = OneClassSVM(
                nu=self.nu,
                kernel=self.kernel,
                gamma=self.gamma
            )
            
            self.model.fit(X_scaled)
            self.is_trained = True
            
            # Calculate training metrics
            predictions = self.model.predict(X_scaled)
            decision_scores = self.model.decision_function(X_scaled)
            
            # Count anomalies (predictions = -1 for anomalies, 1 for normal)
            n_anomalies = np.sum(predictions == -1)
            anomaly_rate = n_anomalies / len(X)
            
            training_metrics = {
                'training_samples': len(X),
                'features': X.shape[1],
                'nu': self.nu,
                'kernel': self.kernel,
                'gamma': self.gamma,
                'detected_anomalies': int(n_anomalies),
                'anomaly_rate': float(anomaly_rate),
                'score_mean': float(np.mean(decision_scores)),
                'score_std': float(np.std(decision_scores)),
                'score_min': float(np.min(decision_scores)),
                'score_max': float(np.max(decision_scores)),
                'support_vectors': int(self.model.n_support_[0])
            }
            
            # If ground truth labels are provided, calculate additional metrics
            if y is not None:
                y_binary = np.array(y)
                pred_binary = (predictions == -1).astype(int)
                
                from sklearn.metrics import precision_score, recall_score, f1_score
                
                training_metrics.update({
                    'precision': float(precision_score(y_binary, pred_binary, zero_division=0)),
                    'recall': float(recall_score(y_binary, pred_binary, zero_division=0)),
                    'f1_score': float(f1_score(y_binary, pred_binary, zero_division=0))
                })
            
            self.training_metadata = training_metrics
            logger.info(f"Training completed. Detected {n_anomalies} anomalies ({anomaly_rate:.2%})")
            
            return training_metrics
            
        except Exception as e:
            logger.error(f"Error training One-Class SVM: {str(e)}")
            raise
    
    def predict(self, X: Union[np.ndarray, pd.DataFrame]) -> Dict[str, Any]:
        """
        Predict anomalies using One-Class SVM.
        
        Args:
            X: Input features
            
        Returns:
            Dictionary with predictions and scores
        """
        if not self.is_trained:
            raise ValueError("Model must be trained before making predictions")
        
        try:
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Scale features using fitted scaler
            X_scaled = self.scaler.transform(X)
            
            # Get predictions and scores
            predictions = self.model.predict(X_scaled)
            decision_scores = self.model.decision_function(X_scaled)
            
            # Convert predictions to binary (1 for anomaly, 0 for normal)
            binary_predictions = (predictions == -1).astype(int)
            
            # Calculate confidence scores
            # For SVM, decision function gives signed distance to separating hyperplane
            # Convert to confidence scores (0-1 range)
            confidence_scores = np.abs(decision_scores)
            if confidence_scores.max() > confidence_scores.min():
                confidence_scores = (confidence_scores - confidence_scores.min()) / (
                    confidence_scores.max() - confidence_scores.min()
                )
            
            result = {
                'predictions': binary_predictions.tolist(),
                'decision_scores': decision_scores.tolist(),
                'confidence_scores': confidence_scores.tolist(),
                'n_anomalies': int(np.sum(binary_predictions)),
                'anomaly_rate': float(np.mean(binary_predictions)),
                'score_statistics': {
                    'mean': float(np.mean(decision_scores)),
                    'std': float(np.std(decision_scores)),
                    'min': float(np.min(decision_scores)),
                    'max': float(np.max(decision_scores))
                }
            }
            
            return result
            
        except Exception as e:
            logger.error(f"Error making predictions: {str(e)}")
            raise
    
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        try:
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            if not isinstance(X, np.ndarray):
                return False
            
            if len(X.shape) != 2:
                return False
            
            if X.shape[0] == 0 or X.shape[1] == 0:
                return False
            
            # Check for non-finite values
            if not np.all(np.isfinite(X)):
                return False
            
            return True
            
        except Exception:
            return False
    
    def set_hyperparameters(self, nu: float = 0.1, kernel: str = "rbf", gamma: str = "scale"):
        """Set model hyperparameters."""
        self.nu = nu
        self.kernel = kernel
        self.gamma = gamma
        
        # Reset training status if hyperparameters change
        if self.is_trained:
            logger.info("Hyperparameters changed. Model needs to be retrained.")
            self.is_trained = False