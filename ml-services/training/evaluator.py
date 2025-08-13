"""
Model performance evaluation and validation utilities.
"""

import logging
import numpy as np
import pandas as pd
from typing import Dict, List, Any, Tuple, Optional
from sklearn.metrics import (
    accuracy_score, precision_score, recall_score, f1_score,
    roc_auc_score, confusion_matrix, classification_report,
    mean_squared_error, mean_absolute_error, r2_score
)
from sklearn.model_selection import cross_val_score, TimeSeriesSplit
# Optional plotting imports
try:
    import matplotlib.pyplot as plt
    import seaborn as sns
    PLOTTING_AVAILABLE = True
except ImportError:
    PLOTTING_AVAILABLE = False
from datetime import datetime, timedelta

logger = logging.getLogger(__name__)


class ModelEvaluator:
    """Comprehensive model evaluation and validation."""
    
    def __init__(self):
        """Initialize the model evaluator."""
        self.evaluation_history = []
    
    def evaluate_anomaly_detection_model(
        self,
        model,
        X_test: np.ndarray,
        y_test: np.ndarray,
        threshold_percentile: float = 95.0
    ) -> Dict[str, Any]:
        """
        Comprehensive evaluation of anomaly detection models.
        
        Args:
            model: Trained anomaly detection model
            X_test: Test features
            y_test: True anomaly labels
            threshold_percentile: Percentile for anomaly threshold
            
        Returns:
            Dictionary with evaluation metrics and analysis
        """
        logger.info(f"Evaluating anomaly detection model: {model.model_name}")
        
        # Get predictions
        predictions = model.predict(X_test)
        anomaly_scores = predictions.get("anomaly_scores", predictions.get("scores", []))
        
        if len(anomaly_scores) == 0:
            raise ValueError("No anomaly scores returned from model")
        
        # Convert scores to binary predictions
        threshold = np.percentile(anomaly_scores, threshold_percentile)
        y_pred = (anomaly_scores > threshold).astype(int)
        
        # Basic metrics
        basic_metrics = {
            "accuracy": accuracy_score(y_test, y_pred),
            "precision": precision_score(y_test, y_pred, zero_division=0),
            "recall": recall_score(y_test, y_pred, zero_division=0),
            "f1_score": f1_score(y_test, y_pred, zero_division=0),
            "specificity": self._calculate_specificity(y_test, y_pred)
        }
        
        # Advanced metrics
        try:
            basic_metrics["auc_roc"] = roc_auc_score(y_test, anomaly_scores)
        except ValueError:
            basic_metrics["auc_roc"] = None
        
        # Confusion matrix
        cm = confusion_matrix(y_test, y_pred)
        confusion_metrics = {
            "true_negatives": int(cm[0, 0]) if cm.shape == (2, 2) else 0,
            "false_positives": int(cm[0, 1]) if cm.shape == (2, 2) else 0,
            "false_negatives": int(cm[1, 0]) if cm.shape == (2, 2) else 0,
            "true_positives": int(cm[1, 1]) if cm.shape == (2, 2) else 0
        }
        
        # Calculate rates
        total_normal = np.sum(y_test == 0)
        total_anomalies = np.sum(y_test == 1)
        
        rates = {
            "false_positive_rate": confusion_metrics["false_positives"] / max(total_normal, 1),
            "false_negative_rate": confusion_metrics["false_negatives"] / max(total_anomalies, 1),
            "true_positive_rate": basic_metrics["recall"],
            "true_negative_rate": basic_metrics["specificity"]
        }
        
        # Threshold analysis
        threshold_analysis = self._analyze_threshold_sensitivity(
            y_test, anomaly_scores
        )
        
        # Score distribution analysis
        score_analysis = {
            "anomaly_scores_stats": {
                "mean": float(np.mean(anomaly_scores)),
                "std": float(np.std(anomaly_scores)),
                "min": float(np.min(anomaly_scores)),
                "max": float(np.max(anomaly_scores)),
                "median": float(np.median(anomaly_scores))
            },
            "threshold_used": float(threshold),
            "threshold_percentile": threshold_percentile
        }
        
        evaluation_result = {
            "model_name": model.model_name,
            "model_version": model.model_version,
            "evaluation_timestamp": datetime.utcnow().isoformat(),
            "test_data_size": len(X_test),
            "anomaly_ratio": float(np.mean(y_test)),
            "basic_metrics": basic_metrics,
            "confusion_metrics": confusion_metrics,
            "rates": rates,
            "threshold_analysis": threshold_analysis,
            "score_analysis": score_analysis,
            "classification_report": classification_report(y_test, y_pred, output_dict=True)
        }
        
        self.evaluation_history.append(evaluation_result)
        return evaluation_result
    
    def evaluate_failure_prediction_model(
        self,
        model,
        X_test: np.ndarray,
        y_test: np.ndarray,
        time_horizon: int = 15
    ) -> Dict[str, Any]:
        """
        Comprehensive evaluation of failure prediction models.
        
        Args:
            model: Trained failure prediction model
            X_test: Test features
            y_test: True values
            time_horizon: Prediction time horizon in minutes
            
        Returns:
            Dictionary with evaluation metrics and analysis
        """
        logger.info(f"Evaluating failure prediction model: {model.model_name}")
        
        # Get predictions
        if hasattr(model, 'predict'):
            y_pred = model.predict(X_test)
        else:
            raise ValueError("Model does not have predict method")
        
        # Ensure predictions and targets have same shape
        if len(y_pred.shape) > 1 and y_pred.shape[1] == 1:
            y_pred = y_pred.flatten()
        if len(y_test.shape) > 1 and y_test.shape[1] == 1:
            y_test = y_test.flatten()
        
        # Basic regression metrics
        basic_metrics = {
            "mse": float(mean_squared_error(y_test, y_pred)),
            "mae": float(mean_absolute_error(y_test, y_pred)),
            "rmse": float(np.sqrt(mean_squared_error(y_test, y_pred))),
            "r2_score": float(r2_score(y_test, y_pred))
        }
        
        # Additional metrics
        residuals = y_test - y_pred
        basic_metrics.update({
            "mape": float(np.mean(np.abs(residuals / np.maximum(np.abs(y_test), 1e-8))) * 100),
            "max_error": float(np.max(np.abs(residuals))),
            "mean_residual": float(np.mean(residuals)),
            "std_residual": float(np.std(residuals))
        })
        
        # Prediction accuracy within tolerance bands
        tolerance_analysis = {}
        for tolerance in [0.05, 0.1, 0.2]:  # 5%, 10%, 20% tolerance
            within_tolerance = np.abs(residuals) <= (tolerance * np.abs(y_test))
            tolerance_analysis[f"accuracy_within_{int(tolerance*100)}pct"] = float(np.mean(within_tolerance))
        
        # Time-based analysis (if applicable)
        time_analysis = self._analyze_prediction_timing(y_test, y_pred, time_horizon)
        
        # Residual analysis
        residual_analysis = {
            "residuals_stats": {
                "mean": float(np.mean(residuals)),
                "std": float(np.std(residuals)),
                "min": float(np.min(residuals)),
                "max": float(np.max(residuals)),
                "skewness": float(self._calculate_skewness(residuals)),
                "kurtosis": float(self._calculate_kurtosis(residuals))
            },
            "normality_test": self._test_residual_normality(residuals)
        }
        
        # Prediction vs actual analysis
        prediction_analysis = {
            "prediction_stats": {
                "mean": float(np.mean(y_pred)),
                "std": float(np.std(y_pred)),
                "min": float(np.min(y_pred)),
                "max": float(np.max(y_pred))
            },
            "actual_stats": {
                "mean": float(np.mean(y_test)),
                "std": float(np.std(y_test)),
                "min": float(np.min(y_test)),
                "max": float(np.max(y_test))
            },
            "correlation": float(np.corrcoef(y_test, y_pred)[0, 1])
        }
        
        evaluation_result = {
            "model_name": model.model_name,
            "model_version": model.model_version,
            "evaluation_timestamp": datetime.utcnow().isoformat(),
            "test_data_size": len(X_test),
            "time_horizon": time_horizon,
            "basic_metrics": basic_metrics,
            "tolerance_analysis": tolerance_analysis,
            "time_analysis": time_analysis,
            "residual_analysis": residual_analysis,
            "prediction_analysis": prediction_analysis
        }
        
        self.evaluation_history.append(evaluation_result)
        return evaluation_result
    
    def cross_validate_model(
        self,
        model,
        X: np.ndarray,
        y: np.ndarray,
        cv_folds: int = 5,
        scoring: str = 'f1'
    ) -> Dict[str, Any]:
        """
        Perform cross-validation on the model.
        
        Args:
            model: Model to validate
            X: Features
            y: Target values
            cv_folds: Number of CV folds
            scoring: Scoring metric
            
        Returns:
            Cross-validation results
        """
        logger.info(f"Performing {cv_folds}-fold cross-validation")
        
        try:
            # Use TimeSeriesSplit for time series data
            if hasattr(model, 'predict_proba') or 'anomaly' in model.model_name.lower():
                cv_splitter = TimeSeriesSplit(n_splits=cv_folds)
            else:
                cv_splitter = cv_folds
            
            # Perform cross-validation
            cv_scores = cross_val_score(
                model.model if hasattr(model, 'model') else model,
                X, y,
                cv=cv_splitter,
                scoring=scoring,
                n_jobs=-1
            )
            
            cv_results = {
                "cv_scores": cv_scores.tolist(),
                "mean_score": float(np.mean(cv_scores)),
                "std_score": float(np.std(cv_scores)),
                "min_score": float(np.min(cv_scores)),
                "max_score": float(np.max(cv_scores)),
                "scoring_metric": scoring,
                "cv_folds": cv_folds
            }
            
            return cv_results
            
        except Exception as e:
            logger.error(f"Cross-validation failed: {e}")
            return {"error": str(e)}
    
    def _calculate_specificity(self, y_true: np.ndarray, y_pred: np.ndarray) -> float:
        """Calculate specificity (true negative rate)."""
        cm = confusion_matrix(y_true, y_pred)
        if cm.shape == (2, 2):
            tn, fp = cm[0, 0], cm[0, 1]
            return tn / (tn + fp) if (tn + fp) > 0 else 0.0
        return 0.0
    
    def _analyze_threshold_sensitivity(
        self,
        y_true: np.ndarray,
        scores: np.ndarray,
        n_thresholds: int = 20
    ) -> Dict[str, Any]:
        """Analyze model sensitivity to different thresholds."""
        thresholds = np.linspace(np.min(scores), np.max(scores), n_thresholds)
        
        threshold_metrics = []
        for threshold in thresholds:
            y_pred = (scores > threshold).astype(int)
            
            metrics = {
                "threshold": float(threshold),
                "precision": precision_score(y_true, y_pred, zero_division=0),
                "recall": recall_score(y_true, y_pred, zero_division=0),
                "f1_score": f1_score(y_true, y_pred, zero_division=0),
                "false_positive_rate": np.sum((y_pred == 1) & (y_true == 0)) / max(np.sum(y_true == 0), 1)
            }
            threshold_metrics.append(metrics)
        
        # Find optimal threshold (max F1 score)
        f1_scores = [m["f1_score"] for m in threshold_metrics]
        optimal_idx = np.argmax(f1_scores)
        
        return {
            "threshold_metrics": threshold_metrics,
            "optimal_threshold": threshold_metrics[optimal_idx]["threshold"],
            "optimal_f1_score": threshold_metrics[optimal_idx]["f1_score"]
        }
    
    def _analyze_prediction_timing(
        self,
        y_true: np.ndarray,
        y_pred: np.ndarray,
        time_horizon: int
    ) -> Dict[str, Any]:
        """Analyze prediction timing accuracy."""
        # Calculate prediction lead time accuracy
        # This is a simplified analysis - in practice, you'd need actual timestamps
        
        prediction_errors = np.abs(y_true - y_pred)
        
        # Categorize predictions by accuracy
        excellent_predictions = np.sum(prediction_errors <= 0.05 * np.abs(y_true))
        good_predictions = np.sum(prediction_errors <= 0.1 * np.abs(y_true))
        acceptable_predictions = np.sum(prediction_errors <= 0.2 * np.abs(y_true))
        
        total_predictions = len(y_true)
        
        return {
            "time_horizon_minutes": time_horizon,
            "excellent_predictions_pct": float(excellent_predictions / total_predictions * 100),
            "good_predictions_pct": float(good_predictions / total_predictions * 100),
            "acceptable_predictions_pct": float(acceptable_predictions / total_predictions * 100),
            "average_prediction_error": float(np.mean(prediction_errors)),
            "median_prediction_error": float(np.median(prediction_errors))
        }
    
    def _calculate_skewness(self, data: np.ndarray) -> float:
        """Calculate skewness of data."""
        mean = np.mean(data)
        std = np.std(data)
        if std == 0:
            return 0.0
        return np.mean(((data - mean) / std) ** 3)
    
    def _calculate_kurtosis(self, data: np.ndarray) -> float:
        """Calculate kurtosis of data."""
        mean = np.mean(data)
        std = np.std(data)
        if std == 0:
            return 0.0
        return np.mean(((data - mean) / std) ** 4) - 3
    
    def _test_residual_normality(self, residuals: np.ndarray) -> Dict[str, Any]:
        """Test if residuals follow normal distribution."""
        try:
            from scipy import stats
            
            # Shapiro-Wilk test (for small samples)
            if len(residuals) <= 5000:
                stat, p_value = stats.shapiro(residuals)
                test_name = "shapiro_wilk"
            else:
                # Kolmogorov-Smirnov test (for larger samples)
                stat, p_value = stats.kstest(residuals, 'norm')
                test_name = "kolmogorov_smirnov"
            
            return {
                "test_name": test_name,
                "statistic": float(stat),
                "p_value": float(p_value),
                "is_normal": p_value > 0.05
            }
            
        except ImportError:
            logger.warning("scipy not available for normality testing")
            return {"error": "scipy not available"}
        except Exception as e:
            logger.error(f"Normality test failed: {e}")
            return {"error": str(e)}
    
    def compare_models(
        self,
        evaluation_results: List[Dict[str, Any]],
        metric: str = "f1_score"
    ) -> Dict[str, Any]:
        """
        Compare multiple model evaluation results.
        
        Args:
            evaluation_results: List of evaluation result dictionaries
            metric: Metric to use for comparison
            
        Returns:
            Model comparison results
        """
        if not evaluation_results:
            return {"error": "No evaluation results provided"}
        
        comparison = {
            "comparison_metric": metric,
            "models": [],
            "best_model": None,
            "ranking": []
        }
        
        for result in evaluation_results:
            model_info = {
                "model_name": result["model_name"],
                "model_version": result["model_version"]
            }
            
            # Extract the comparison metric
            if "basic_metrics" in result and metric in result["basic_metrics"]:
                model_info["metric_value"] = result["basic_metrics"][metric]
            else:
                model_info["metric_value"] = None
            
            comparison["models"].append(model_info)
        
        # Rank models by the comparison metric
        valid_models = [m for m in comparison["models"] if m["metric_value"] is not None]
        
        if valid_models:
            # Sort by metric value (higher is better for most metrics)
            if metric in ["mse", "mae", "rmse"]:  # Lower is better for these metrics
                valid_models.sort(key=lambda x: x["metric_value"])
            else:  # Higher is better
                valid_models.sort(key=lambda x: x["metric_value"], reverse=True)
            
            comparison["ranking"] = valid_models
            comparison["best_model"] = valid_models[0]
        
        return comparison
    
    def generate_evaluation_report(
        self,
        evaluation_result: Dict[str, Any],
        save_path: Optional[str] = None
    ) -> str:
        """
        Generate a comprehensive evaluation report.
        
        Args:
            evaluation_result: Evaluation result dictionary
            save_path: Optional path to save the report
            
        Returns:
            Report as string
        """
        model_name = evaluation_result.get("model_name", "Unknown")
        model_version = evaluation_result.get("model_version", "Unknown")
        
        report_lines = [
            f"# Model Evaluation Report",
            f"",
            f"**Model:** {model_name} v{model_version}",
            f"**Evaluation Date:** {evaluation_result.get('evaluation_timestamp', 'Unknown')}",
            f"**Test Data Size:** {evaluation_result.get('test_data_size', 'Unknown')}",
            f"",
            f"## Performance Metrics",
            f""
        ]
        
        # Add basic metrics
        if "basic_metrics" in evaluation_result:
            report_lines.append("### Basic Metrics")
            for metric, value in evaluation_result["basic_metrics"].items():
                if value is not None:
                    report_lines.append(f"- **{metric.replace('_', ' ').title()}:** {value:.4f}")
            report_lines.append("")
        
        # Add confusion matrix for classification models
        if "confusion_metrics" in evaluation_result:
            report_lines.extend([
                "### Confusion Matrix",
                f"- True Positives: {evaluation_result['confusion_metrics']['true_positives']}",
                f"- False Positives: {evaluation_result['confusion_metrics']['false_positives']}",
                f"- True Negatives: {evaluation_result['confusion_metrics']['true_negatives']}",
                f"- False Negatives: {evaluation_result['confusion_metrics']['false_negatives']}",
                ""
            ])
        
        # Add threshold analysis for anomaly detection
        if "threshold_analysis" in evaluation_result:
            optimal_threshold = evaluation_result["threshold_analysis"].get("optimal_threshold")
            optimal_f1 = evaluation_result["threshold_analysis"].get("optimal_f1_score")
            if optimal_threshold is not None:
                report_lines.extend([
                    "### Threshold Analysis",
                    f"- Optimal Threshold: {optimal_threshold:.4f}",
                    f"- Optimal F1 Score: {optimal_f1:.4f}",
                    ""
                ])
        
        # Add tolerance analysis for regression models
        if "tolerance_analysis" in evaluation_result:
            report_lines.append("### Prediction Accuracy")
            for tolerance, accuracy in evaluation_result["tolerance_analysis"].items():
                report_lines.append(f"- {tolerance.replace('_', ' ').title()}: {accuracy:.2%}")
            report_lines.append("")
        
        report_text = "\n".join(report_lines)
        
        if save_path:
            try:
                with open(save_path, 'w') as f:
                    f.write(report_text)
                logger.info(f"Evaluation report saved to {save_path}")
            except Exception as e:
                logger.error(f"Failed to save report: {e}")
        
        return report_text
    
    def get_evaluation_history(self) -> List[Dict[str, Any]]:
        """Get evaluation history."""
        return self.evaluation_history.copy()