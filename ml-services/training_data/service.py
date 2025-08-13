"""
Training data service that orchestrates data extraction and feature engineering.
"""

import logging
from datetime import datetime, timedelta
from typing import Dict, List, Optional, Tuple
import pandas as pd
import numpy as np
from .extractor import HistoricalDataExtractor
from .feature_engineering import FeatureEngineer

logger = logging.getLogger(__name__)


class TrainingDataService:
    """Service for preparing training data for ML models."""
    
    def __init__(
        self, 
        influx_url: str, 
        influx_token: str, 
        influx_org: str, 
        influx_bucket: str
    ):
        """Initialize the training data service."""
        self.extractor = HistoricalDataExtractor(
            influx_url, influx_token, influx_org, influx_bucket
        )
        self.feature_engineer = FeatureEngineer()
    
    def prepare_training_data(
        self,
        days_of_history: int = 30,
        metric_types: Optional[List[str]] = None,
        node_ids: Optional[List[str]] = None,
        validation_split: float = 0.2
    ) -> Dict[str, pd.DataFrame]:
        """
        Prepare complete training dataset with features.
        
        Args:
            days_of_history: Number of days of historical data to use
            metric_types: Specific metric types to include
            node_ids: Specific node IDs to include
            validation_split: Fraction of data to use for validation
            
        Returns:
            Dictionary containing train and validation datasets
        """
        logger.info(f"Preparing training data with {days_of_history} days of history")
        
        # Extract historical data
        raw_data = self.extractor.get_baseline_period_data(days_of_history)
        
        if raw_data.empty:
            raise ValueError("No historical data available for training")
        
        # Validate data quality
        validation_metrics = self.extractor.validate_data_completeness(raw_data)
        
        if validation_metrics['data_quality_score'] < 0.8:
            logger.warning(
                f"Data quality score is low: {validation_metrics['data_quality_score']:.2f}"
            )
        
        # Filter by metric types and nodes if specified
        if metric_types:
            raw_data = raw_data[raw_data['metric_type'].isin(metric_types)]
        
        if node_ids:
            raw_data = raw_data[raw_data['node_id'].isin(node_ids)]
        
        # Group by metric type and node for feature engineering
        datasets = {}
        
        for (metric_type, node_id), group_data in raw_data.groupby(['metric_type', 'node_id']):
            if len(group_data) < 100:  # Skip groups with insufficient data
                logger.warning(
                    f"Skipping {metric_type}/{node_id} - insufficient data ({len(group_data)} points)"
                )
                continue
            
            # Apply feature engineering
            engineered_data = self._engineer_features(group_data)
            
            # Split into train and validation
            split_idx = int(len(engineered_data) * (1 - validation_split))
            
            train_data = engineered_data.iloc[:split_idx]
            val_data = engineered_data.iloc[split_idx:]
            
            key = f"{metric_type}_{node_id}"
            datasets[key] = {
                'train': train_data,
                'validation': val_data,
                'metadata': {
                    'metric_type': metric_type,
                    'node_id': node_id,
                    'train_size': len(train_data),
                    'validation_size': len(val_data),
                    'data_quality_score': validation_metrics['data_quality_score']
                }
            }
        
        logger.info(f"Prepared training data for {len(datasets)} metric/node combinations")
        return datasets
    
    def prepare_anomaly_training_data(
        self,
        days_of_history: int = 30,
        anomaly_threshold_percentile: float = 95.0
    ) -> Tuple[pd.DataFrame, pd.Series]:
        """
        Prepare training data specifically for anomaly detection models.
        
        Args:
            days_of_history: Number of days of historical data
            anomaly_threshold_percentile: Percentile threshold for labeling anomalies
            
        Returns:
            Tuple of (features DataFrame, anomaly labels Series)
        """
        logger.info("Preparing anomaly detection training data")
        
        # Get raw data
        raw_data = self.extractor.get_baseline_period_data(days_of_history)
        
        if raw_data.empty:
            raise ValueError("No historical data available for anomaly training")
        
        # Combine all metrics for anomaly detection
        all_features = []
        all_labels = []
        
        for (metric_type, node_id), group_data in raw_data.groupby(['metric_type', 'node_id']):
            if len(group_data) < 100:
                continue
            
            # Engineer features
            engineered_data = self._engineer_features(group_data)
            
            # Create anomaly labels based on statistical thresholds
            threshold = np.percentile(group_data['value'], anomaly_threshold_percentile)
            labels = (group_data['value'] > threshold).astype(int)
            
            # Prepare features for training
            features, _ = self.feature_engineer.prepare_features_for_training(
                engineered_data, scale_features=True
            )
            
            all_features.append(features)
            all_labels.append(labels)
        
        # Combine all data
        combined_features = pd.concat(all_features, ignore_index=True)
        combined_labels = pd.concat(all_labels, ignore_index=True)
        
        logger.info(
            f"Prepared anomaly training data: {len(combined_features)} samples, "
            f"{combined_labels.sum()} anomalies ({combined_labels.mean():.2%})"
        )
        
        return combined_features, combined_labels
    
    def prepare_time_series_data(
        self,
        metric_type: str,
        node_id: str,
        days_of_history: int = 30,
        sequence_length: int = 60,
        prediction_horizon: int = 15
    ) -> Dict[str, np.ndarray]:
        """
        Prepare time series data for LSTM models.
        
        Args:
            metric_type: Type of metric to prepare
            node_id: Node ID to prepare data for
            days_of_history: Number of days of historical data
            sequence_length: Length of input sequences
            prediction_horizon: Number of steps to predict ahead
            
        Returns:
            Dictionary with X_train, y_train, X_val, y_val arrays
        """
        logger.info(f"Preparing time series data for {metric_type}/{node_id}")
        
        # Get data for specific metric and node
        raw_data = self.extractor.get_baseline_period_data(days_of_history)
        
        if raw_data.empty:
            raise ValueError("No historical data available")
        
        # Filter for specific metric and node
        filtered_data = raw_data[
            (raw_data['metric_type'] == metric_type) & 
            (raw_data['node_id'] == node_id)
        ].sort_values('timestamp')
        
        if len(filtered_data) < sequence_length + prediction_horizon:
            raise ValueError(f"Insufficient data for time series preparation")
        
        # Engineer features
        engineered_data = self._engineer_features(filtered_data)
        
        # Prepare features
        features, _ = self.feature_engineer.prepare_features_for_training(
            engineered_data, scale_features=True
        )
        
        # Create sequences
        X, y = self._create_sequences(
            features.values, 
            sequence_length, 
            prediction_horizon
        )
        
        # Split into train and validation
        split_idx = int(len(X) * 0.8)
        
        return {
            'X_train': X[:split_idx],
            'y_train': y[:split_idx],
            'X_val': X[split_idx:],
            'y_val': y[split_idx:],
            'feature_names': features.columns.tolist(),
            'sequence_length': sequence_length,
            'prediction_horizon': prediction_horizon
        }
    
    def _engineer_features(self, data: pd.DataFrame) -> pd.DataFrame:
        """Apply feature engineering to raw data."""
        # Apply all feature engineering steps
        engineered = self.feature_engineer.create_time_features(data)
        engineered = self.feature_engineer.create_statistical_features(engineered)
        engineered = self.feature_engineer.create_lag_features(engineered)
        engineered = self.feature_engineer.create_anomaly_indicators(engineered)
        
        return engineered
    
    def _create_sequences(
        self, 
        data: np.ndarray, 
        sequence_length: int, 
        prediction_horizon: int
    ) -> Tuple[np.ndarray, np.ndarray]:
        """Create sequences for time series models."""
        X, y = [], []
        
        for i in range(len(data) - sequence_length - prediction_horizon + 1):
            # Input sequence
            X.append(data[i:(i + sequence_length)])
            
            # Target (next prediction_horizon steps of the first feature - value)
            y.append(data[(i + sequence_length):(i + sequence_length + prediction_horizon), 0])
        
        return np.array(X), np.array(y)
    
    def get_data_statistics(self, days_of_history: int = 30) -> Dict:
        """Get statistics about available training data."""
        raw_data = self.extractor.get_baseline_period_data(days_of_history)
        
        if raw_data.empty:
            return {'error': 'No data available'}
        
        stats = {
            'total_records': len(raw_data),
            'date_range': {
                'start': raw_data['timestamp'].min().isoformat(),
                'end': raw_data['timestamp'].max().isoformat()
            },
            'metric_types': raw_data['metric_type'].value_counts().to_dict(),
            'node_ids': raw_data['node_id'].value_counts().to_dict(),
            'data_quality': self.extractor.validate_data_completeness(raw_data)
        }
        
        return stats
    
    def close(self):
        """Close connections and cleanup resources."""
        if self.extractor:
            self.extractor.close()