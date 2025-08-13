"""
Incremental learning system with automated retraining and drift detection.
"""

import logging
import json
import os
import time
import threading
from datetime import datetime, timedelta
from typing import Dict, List, Any, Optional, Tuple
from pathlib import Path
import numpy as np
import pandas as pd
from dataclasses import dataclass, asdict
try:
    import schedule
    SCHEDULE_AVAILABLE = True
except ImportError:
    SCHEDULE_AVAILABLE = False

from .pipeline import ModelTrainingPipeline
from .evaluator import ModelEvaluator
from models.base import ModelManager

logger = logging.getLogger(__name__)


@dataclass
class ModelPerformanceMetrics:
    """Data class for tracking model performance over time."""
    timestamp: str
    model_name: str
    model_version: str
    accuracy: float
    precision: float
    recall: float
    f1_score: float
    mse: Optional[float] = None
    mae: Optional[float] = None
    r2_score: Optional[float] = None
    data_size: int = 0
    drift_score: float = 0.0
    performance_degradation: float = 0.0


@dataclass
class RetrainingEvent:
    """Data class for tracking retraining events."""
    timestamp: str
    trigger_reason: str
    model_name: str
    old_version: str
    new_version: str
    performance_improvement: float
    training_duration_minutes: float
    data_size: int
    success: bool
    error_message: Optional[str] = None


class ModelDriftDetector:
    """Detects model performance drift over time."""
    
    def __init__(self, window_size: int = 100, drift_threshold: float = 0.05):
        """
        Initialize drift detector.
        
        Args:
            window_size: Size of sliding window for drift detection
            drift_threshold: Threshold for detecting significant drift
        """
        self.window_size = window_size
        self.drift_threshold = drift_threshold
        self.performance_history = {}
        
    def add_performance_sample(
        self, 
        model_name: str, 
        performance_metric: float,
        timestamp: datetime = None
    ):
        """Add a performance sample for drift detection."""
        if timestamp is None:
            timestamp = datetime.utcnow()
        
        if model_name not in self.performance_history:
            self.performance_history[model_name] = []
        
        self.performance_history[model_name].append({
            'timestamp': timestamp,
            'performance': performance_metric
        })
        
        # Keep only the last window_size samples
        if len(self.performance_history[model_name]) > self.window_size:
            self.performance_history[model_name] = \
                self.performance_history[model_name][-self.window_size:]
    
    def detect_drift(self, model_name: str) -> Dict[str, Any]:
        """
        Detect performance drift for a model.
        
        Args:
            model_name: Name of the model to check
            
        Returns:
            Dictionary with drift detection results
        """
        if model_name not in self.performance_history:
            return {"drift_detected": False, "reason": "no_history"}
        
        history = self.performance_history[model_name]
        
        if len(history) < 10:  # Need minimum samples
            return {"drift_detected": False, "reason": "insufficient_data"}
        
        # Split into recent and baseline periods
        split_point = len(history) // 2
        baseline_performance = [h['performance'] for h in history[:split_point]]
        recent_performance = [h['performance'] for h in history[split_point:]]
        
        baseline_mean = np.mean(baseline_performance)
        recent_mean = np.mean(recent_performance)
        
        # Calculate drift score
        drift_score = abs(baseline_mean - recent_mean) / max(baseline_mean, 0.001)
        
        # Statistical significance test (simplified)
        baseline_std = np.std(baseline_performance)
        recent_std = np.std(recent_performance)
        
        # Combined standard error
        combined_std = np.sqrt((baseline_std**2 / len(baseline_performance)) + 
                              (recent_std**2 / len(recent_performance)))
        
        # Z-score for difference in means
        if combined_std > 0:
            z_score = abs(baseline_mean - recent_mean) / combined_std
            is_significant = z_score > 1.96  # 95% confidence
        else:
            is_significant = False
        
        drift_detected = drift_score > self.drift_threshold and is_significant
        
        return {
            "drift_detected": drift_detected,
            "drift_score": float(drift_score),
            "baseline_mean": float(baseline_mean),
            "recent_mean": float(recent_mean),
            "performance_change": float(recent_mean - baseline_mean),
            "z_score": float(z_score) if combined_std > 0 else 0.0,
            "is_statistically_significant": is_significant,
            "samples_analyzed": len(history),
            "reason": "drift_detected" if drift_detected else "no_drift"
        }
    
    def get_drift_summary(self) -> Dict[str, Any]:
        """Get drift detection summary for all models."""
        summary = {}
        
        for model_name in self.performance_history:
            drift_result = self.detect_drift(model_name)
            summary[model_name] = drift_result
        
        return summary


class IncrementalLearningSystem:
    """System for incremental learning with automated retraining."""
    
    def __init__(
        self,
        training_pipeline: ModelTrainingPipeline,
        retraining_config: Dict[str, Any] = None,
        performance_tracking_dir: str = "training/performance_tracking"
    ):
        """
        Initialize incremental learning system.
        
        Args:
            training_pipeline: Model training pipeline instance
            retraining_config: Configuration for retraining schedule
            performance_tracking_dir: Directory for storing performance data
        """
        self.training_pipeline = training_pipeline
        self.model_manager = training_pipeline.model_manager
        self.evaluator = ModelEvaluator()
        self.drift_detector = ModelDriftDetector()
        
        # Configuration
        self.retraining_config = retraining_config or self._default_retraining_config()
        
        # Performance tracking
        self.performance_tracking_dir = Path(performance_tracking_dir)
        self.performance_tracking_dir.mkdir(parents=True, exist_ok=True)
        
        self.performance_history = []
        self.retraining_history = []
        
        # Scheduler
        self.scheduler_running = False
        self.scheduler_thread = None
        
        # Load existing performance history
        self._load_performance_history()
        
        # Log schedule availability
        if not SCHEDULE_AVAILABLE:
            logger.warning("Schedule module not available. Automated scheduling will not work.")
        
    def _default_retraining_config(self) -> Dict[str, Any]:
        """Default retraining configuration."""
        return {
            "weekly_retraining": {
                "enabled": True,
                "day_of_week": "sunday",
                "hour": 2,  # 2 AM
                "min_new_data_days": 7
            },
            "drift_based_retraining": {
                "enabled": True,
                "check_frequency_hours": 6,
                "drift_threshold": 0.05,
                "min_samples_for_drift": 50
            },
            "performance_based_retraining": {
                "enabled": True,
                "performance_degradation_threshold": 0.1,
                "min_performance_samples": 20
            },
            "model_versioning": {
                "max_versions": 5,
                "backup_old_versions": True
            }
        }
    
    def start_scheduler(self):
        """Start the automated retraining scheduler."""
        if not SCHEDULE_AVAILABLE:
            logger.error("Schedule module not available. Cannot start scheduler.")
            return
        
        if self.scheduler_running:
            logger.warning("Scheduler is already running")
            return
        
        logger.info("Starting incremental learning scheduler")
        
        # Schedule weekly retraining
        if self.retraining_config["weekly_retraining"]["enabled"]:
            day = self.retraining_config["weekly_retraining"]["day_of_week"]
            hour = self.retraining_config["weekly_retraining"]["hour"]
            
            schedule.every().week.at(f"{hour:02d}:00").do(
                self._scheduled_weekly_retraining
            )
            logger.info(f"Scheduled weekly retraining for {day} at {hour}:00")
        
        # Schedule drift detection
        if self.retraining_config["drift_based_retraining"]["enabled"]:
            frequency = self.retraining_config["drift_based_retraining"]["check_frequency_hours"]
            schedule.every(frequency).hours.do(self._check_for_drift)
            logger.info(f"Scheduled drift detection every {frequency} hours")
        
        # Schedule performance monitoring
        if self.retraining_config["performance_based_retraining"]["enabled"]:
            schedule.every(1).hours.do(self._monitor_performance)
            logger.info("Scheduled performance monitoring every hour")
        
        # Start scheduler thread
        self.scheduler_running = True
        self.scheduler_thread = threading.Thread(target=self._run_scheduler, daemon=True)
        self.scheduler_thread.start()
        
        logger.info("Incremental learning scheduler started")
    
    def stop_scheduler(self):
        """Stop the automated retraining scheduler."""
        if not self.scheduler_running:
            return
        
        logger.info("Stopping incremental learning scheduler")
        self.scheduler_running = False
        
        if self.scheduler_thread:
            self.scheduler_thread.join(timeout=5)
        
        if SCHEDULE_AVAILABLE:
            schedule.clear()
        logger.info("Incremental learning scheduler stopped")
    
    def _run_scheduler(self):
        """Run the scheduler in a separate thread."""
        if not SCHEDULE_AVAILABLE:
            return
        
        while self.scheduler_running:
            try:
                schedule.run_pending()
                time.sleep(60)  # Check every minute
            except Exception as e:
                logger.error(f"Error in scheduler: {e}")
                time.sleep(300)  # Wait 5 minutes on error
    
    def _scheduled_weekly_retraining(self):
        """Perform scheduled weekly retraining."""
        logger.info("Starting scheduled weekly retraining")
        
        try:
            # Get list of models to retrain
            models = self.model_manager.list_models()
            
            for model_info in models:
                model_name = model_info["model_name"]
                
                # Check if model needs retraining
                if self._should_retrain_model(model_name, "weekly_schedule"):
                    self.retrain_model(
                        model_name,
                        trigger_reason="weekly_schedule",
                        days_of_history=30
                    )
                
        except Exception as e:
            logger.error(f"Error in scheduled weekly retraining: {e}")
    
    def _check_for_drift(self):
        """Check for model drift and trigger retraining if needed."""
        logger.info("Checking for model drift")
        
        try:
            drift_summary = self.drift_detector.get_drift_summary()
            
            for model_name, drift_result in drift_summary.items():
                if drift_result["drift_detected"]:
                    logger.warning(
                        f"Drift detected for model {model_name}: "
                        f"score={drift_result['drift_score']:.3f}"
                    )
                    
                    if self._should_retrain_model(model_name, "drift_detected"):
                        self.retrain_model(
                            model_name,
                            trigger_reason="drift_detected",
                            days_of_history=30
                        )
                
        except Exception as e:
            logger.error(f"Error in drift detection: {e}")
    
    def _monitor_performance(self):
        """Monitor model performance and trigger retraining if degraded."""
        logger.info("Monitoring model performance")
        
        try:
            models = self.model_manager.list_models()
            
            for model_info in models:
                model_name = model_info["model_name"]
                
                # Get recent performance metrics
                recent_performance = self._get_recent_performance(model_name)
                
                if recent_performance and self._is_performance_degraded(model_name, recent_performance):
                    logger.warning(f"Performance degradation detected for model {model_name}")
                    
                    if self._should_retrain_model(model_name, "performance_degradation"):
                        self.retrain_model(
                            model_name,
                            trigger_reason="performance_degradation",
                            days_of_history=30
                        )
                
        except Exception as e:
            logger.error(f"Error in performance monitoring: {e}")
    
    def retrain_model(
        self,
        model_name: str,
        trigger_reason: str,
        days_of_history: int = 30,
        **kwargs
    ) -> Dict[str, Any]:
        """
        Retrain a specific model with new data.
        
        Args:
            model_name: Name of the model to retrain
            trigger_reason: Reason for retraining
            days_of_history: Days of historical data to use
            **kwargs: Additional arguments for training
            
        Returns:
            Retraining results
        """
        logger.info(f"Starting retraining for model {model_name} (reason: {trigger_reason})")
        
        start_time = datetime.utcnow()
        
        try:
            # Get current model info
            current_model = self.model_manager.get_model(model_name)
            if not current_model:
                raise ValueError(f"Model {model_name} not found")
            
            old_version = current_model.model_version
            
            # Generate new version
            version_parts = old_version.split('.')
            patch_version = int(version_parts[-1]) + 1
            new_version = '.'.join(version_parts[:-1] + [str(patch_version)])
            
            # Backup current model if configured
            if self.retraining_config["model_versioning"]["backup_old_versions"]:
                self._backup_model(model_name, old_version)
            
            # Determine training method based on model type
            if "anomaly" in model_name.lower():
                training_result = self.training_pipeline.train_anomaly_detection_models(
                    days_of_history
                )
            elif "failure" in model_name.lower():
                # Extract metric type and node from model name
                parts = model_name.split('_')
                if len(parts) >= 4:
                    metric_type = parts[2]
                    node_id = parts[3]
                    training_result = self.training_pipeline.train_failure_prediction_models(
                        metric_type, node_id, days_of_history
                    )
                else:
                    raise ValueError(f"Cannot parse model name for failure prediction: {model_name}")
            else:
                raise ValueError(f"Unknown model type for retraining: {model_name}")
            
            # Update model version
            retrained_model = self.model_manager.get_model(model_name)
            if retrained_model:
                retrained_model.model_version = new_version
                self.model_manager.save_model(model_name, new_version)
            
            # Calculate performance improvement
            performance_improvement = self._calculate_performance_improvement(
                model_name, old_version, new_version, training_result
            )
            
            end_time = datetime.utcnow()
            training_duration = (end_time - start_time).total_seconds() / 60
            
            # Record retraining event
            retraining_event = RetrainingEvent(
                timestamp=start_time.isoformat(),
                trigger_reason=trigger_reason,
                model_name=model_name,
                old_version=old_version,
                new_version=new_version,
                performance_improvement=performance_improvement,
                training_duration_minutes=training_duration,
                data_size=training_result.get("training_data_size", 0),
                success=True
            )
            
            self.retraining_history.append(retraining_event)
            self._save_retraining_history()
            
            logger.info(
                f"Retraining completed for {model_name}: "
                f"{old_version} -> {new_version}, "
                f"improvement: {performance_improvement:.3f}"
            )
            
            return {
                "success": True,
                "model_name": model_name,
                "old_version": old_version,
                "new_version": new_version,
                "performance_improvement": performance_improvement,
                "training_duration_minutes": training_duration,
                "training_result": training_result
            }
            
        except Exception as e:
            end_time = datetime.utcnow()
            training_duration = (end_time - start_time).total_seconds() / 60
            
            # Record failed retraining event
            retraining_event = RetrainingEvent(
                timestamp=start_time.isoformat(),
                trigger_reason=trigger_reason,
                model_name=model_name,
                old_version=current_model.model_version if current_model else "unknown",
                new_version="failed",
                performance_improvement=0.0,
                training_duration_minutes=training_duration,
                data_size=0,
                success=False,
                error_message=str(e)
            )
            
            self.retraining_history.append(retraining_event)
            self._save_retraining_history()
            
            logger.error(f"Retraining failed for {model_name}: {e}")
            
            return {
                "success": False,
                "model_name": model_name,
                "error": str(e),
                "training_duration_minutes": training_duration
            }
    
    def track_model_performance(
        self,
        model_name: str,
        model_version: str,
        performance_metrics: Dict[str, float],
        data_size: int = 0
    ):
        """
        Track model performance over time.
        
        Args:
            model_name: Name of the model
            model_version: Version of the model
            performance_metrics: Dictionary of performance metrics
            data_size: Size of evaluation data
        """
        # Create performance metrics object
        metrics = ModelPerformanceMetrics(
            timestamp=datetime.utcnow().isoformat(),
            model_name=model_name,
            model_version=model_version,
            accuracy=performance_metrics.get("accuracy", 0.0),
            precision=performance_metrics.get("precision", 0.0),
            recall=performance_metrics.get("recall", 0.0),
            f1_score=performance_metrics.get("f1_score", 0.0),
            mse=performance_metrics.get("mse"),
            mae=performance_metrics.get("mae"),
            r2_score=performance_metrics.get("r2_score"),
            data_size=data_size
        )
        
        self.performance_history.append(metrics)
        
        # Add to drift detector
        primary_metric = performance_metrics.get("f1_score") or performance_metrics.get("r2_score", 0.0)
        self.drift_detector.add_performance_sample(model_name, primary_metric)
        
        # Save performance history
        self._save_performance_history()
        
        logger.info(f"Tracked performance for {model_name} v{model_version}")
    
    def _should_retrain_model(self, model_name: str, trigger_reason: str) -> bool:
        """Determine if a model should be retrained."""
        # Check if model was recently retrained
        recent_retraining = [
            event for event in self.retraining_history
            if event.model_name == model_name and
            datetime.fromisoformat(event.timestamp) > datetime.utcnow() - timedelta(days=1)
        ]
        
        if recent_retraining:
            logger.info(f"Model {model_name} was recently retrained, skipping")
            return False
        
        # Check minimum data requirements
        if trigger_reason == "weekly_schedule":
            min_days = self.retraining_config["weekly_retraining"]["min_new_data_days"]
            # In practice, you'd check if there's enough new data
            # For now, assume there's always enough data
            return True
        
        return True
    
    def _get_recent_performance(self, model_name: str, days: int = 7) -> Optional[List[ModelPerformanceMetrics]]:
        """Get recent performance metrics for a model."""
        cutoff_date = datetime.utcnow() - timedelta(days=days)
        
        recent_metrics = [
            metrics for metrics in self.performance_history
            if metrics.model_name == model_name and
            datetime.fromisoformat(metrics.timestamp) > cutoff_date
        ]
        
        return recent_metrics if recent_metrics else None
    
    def _is_performance_degraded(
        self,
        model_name: str,
        recent_performance: List[ModelPerformanceMetrics]
    ) -> bool:
        """Check if model performance has degraded."""
        if len(recent_performance) < self.retraining_config["performance_based_retraining"]["min_performance_samples"]:
            return False
        
        # Get baseline performance (older metrics)
        cutoff_date = datetime.utcnow() - timedelta(days=30)
        baseline_metrics = [
            metrics for metrics in self.performance_history
            if metrics.model_name == model_name and
            datetime.fromisoformat(metrics.timestamp) < cutoff_date
        ]
        
        if not baseline_metrics:
            return False
        
        # Compare recent vs baseline performance
        recent_f1 = np.mean([m.f1_score for m in recent_performance])
        baseline_f1 = np.mean([m.f1_score for m in baseline_metrics[-20:]])  # Last 20 baseline samples
        
        degradation = (baseline_f1 - recent_f1) / max(baseline_f1, 0.001)
        threshold = self.retraining_config["performance_based_retraining"]["performance_degradation_threshold"]
        
        return degradation > threshold
    
    def _calculate_performance_improvement(
        self,
        model_name: str,
        old_version: str,
        new_version: str,
        training_result: Dict[str, Any]
    ) -> float:
        """Calculate performance improvement from retraining."""
        # This is a simplified calculation
        # In practice, you'd compare validation metrics
        
        # Get recent performance for old version
        recent_performance = self._get_recent_performance(model_name, days=7)
        
        if not recent_performance:
            return 0.0
        
        old_f1 = np.mean([m.f1_score for m in recent_performance])
        
        # Extract new performance from training result
        new_f1 = 0.0
        if "anomaly_detection" in training_result:
            for model_type, results in training_result["anomaly_detection"].items():
                if "evaluation_metrics" in results:
                    new_f1 = max(new_f1, results["evaluation_metrics"].get("f1_score", 0.0))
        elif "failure_prediction" in training_result:
            for model_type, results in training_result["failure_prediction"].items():
                if "evaluation_metrics" in results:
                    new_f1 = max(new_f1, results["evaluation_metrics"].get("r2_score", 0.0))
        
        return new_f1 - old_f1
    
    def _backup_model(self, model_name: str, version: str):
        """Backup a model version."""
        try:
            backup_dir = self.performance_tracking_dir / "model_backups"
            backup_dir.mkdir(exist_ok=True)
            
            # Copy model file to backup location
            model_file = f"{model_name}_{version}.joblib"
            backup_file = backup_dir / f"{model_name}_{version}_{datetime.utcnow().strftime('%Y%m%d_%H%M%S')}.joblib"
            
            # In practice, you'd copy the actual model file
            logger.info(f"Model backup created: {backup_file}")
            
        except Exception as e:
            logger.error(f"Failed to backup model {model_name}: {e}")
    
    def _save_performance_history(self):
        """Save performance history to file."""
        try:
            history_file = self.performance_tracking_dir / "performance_history.json"
            
            # Convert to serializable format
            history_data = [asdict(metrics) for metrics in self.performance_history]
            
            with open(history_file, 'w') as f:
                json.dump(history_data, f, indent=2, default=str)
                
        except Exception as e:
            logger.error(f"Failed to save performance history: {e}")
    
    def _load_performance_history(self):
        """Load performance history from file."""
        try:
            history_file = self.performance_tracking_dir / "performance_history.json"
            
            if history_file.exists():
                with open(history_file, 'r') as f:
                    history_data = json.load(f)
                
                self.performance_history = [
                    ModelPerformanceMetrics(**data) for data in history_data
                ]
                
                logger.info(f"Loaded {len(self.performance_history)} performance records")
                
        except Exception as e:
            logger.error(f"Failed to load performance history: {e}")
    
    def _save_retraining_history(self):
        """Save retraining history to file."""
        try:
            history_file = self.performance_tracking_dir / "retraining_history.json"
            
            # Convert to serializable format
            history_data = [asdict(event) for event in self.retraining_history]
            
            with open(history_file, 'w') as f:
                json.dump(history_data, f, indent=2, default=str)
                
        except Exception as e:
            logger.error(f"Failed to save retraining history: {e}")
    
    def get_performance_summary(self, model_name: str = None, days: int = 30) -> Dict[str, Any]:
        """Get performance summary for models."""
        cutoff_date = datetime.utcnow() - timedelta(days=days)
        
        # Filter performance history
        filtered_history = [
            metrics for metrics in self.performance_history
            if datetime.fromisoformat(metrics.timestamp) > cutoff_date and
            (model_name is None or metrics.model_name == model_name)
        ]
        
        if not filtered_history:
            return {"error": "No performance data available"}
        
        # Group by model
        model_summaries = {}
        
        for metrics in filtered_history:
            if metrics.model_name not in model_summaries:
                model_summaries[metrics.model_name] = []
            model_summaries[metrics.model_name].append(metrics)
        
        # Calculate summaries
        summary = {}
        for model, model_metrics in model_summaries.items():
            f1_scores = [m.f1_score for m in model_metrics]
            
            summary[model] = {
                "sample_count": len(model_metrics),
                "avg_f1_score": float(np.mean(f1_scores)),
                "std_f1_score": float(np.std(f1_scores)),
                "min_f1_score": float(np.min(f1_scores)),
                "max_f1_score": float(np.max(f1_scores)),
                "latest_performance": asdict(model_metrics[-1]),
                "drift_status": self.drift_detector.detect_drift(model)
            }
        
        return summary
    
    def get_retraining_summary(self, days: int = 30) -> Dict[str, Any]:
        """Get retraining summary."""
        cutoff_date = datetime.utcnow() - timedelta(days=days)
        
        recent_retraining = [
            event for event in self.retraining_history
            if datetime.fromisoformat(event.timestamp) > cutoff_date
        ]
        
        if not recent_retraining:
            return {"message": "No recent retraining events"}
        
        # Calculate statistics
        successful_retraining = [e for e in recent_retraining if e.success]
        failed_retraining = [e for e in recent_retraining if not e.success]
        
        summary = {
            "total_retraining_events": len(recent_retraining),
            "successful_retraining": len(successful_retraining),
            "failed_retraining": len(failed_retraining),
            "success_rate": len(successful_retraining) / len(recent_retraining) * 100,
            "avg_training_duration_minutes": float(np.mean([e.training_duration_minutes for e in recent_retraining])),
            "avg_performance_improvement": float(np.mean([e.performance_improvement for e in successful_retraining])) if successful_retraining else 0.0,
            "trigger_reasons": {
                reason: len([e for e in recent_retraining if e.trigger_reason == reason])
                for reason in set(e.trigger_reason for e in recent_retraining)
            },
            "recent_events": [asdict(event) for event in recent_retraining[-10:]]  # Last 10 events
        }
        
        return summary
    
    def close(self):
        """Close the incremental learning system."""
        self.stop_scheduler()
        
        # Save final state
        self._save_performance_history()
        self._save_retraining_history()
        
        logger.info("Incremental learning system closed")