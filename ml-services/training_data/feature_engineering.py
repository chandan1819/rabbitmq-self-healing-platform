"""
Feature engineering pipeline for ML models.
Transforms raw metrics data into features suitable for anomaly detection and failure prediction.
"""

import logging
from typing import List, Dict, Optional, Tuple
import pandas as pd
import numpy as np
from sklearn.preprocessing import StandardScaler, MinMaxScaler
from sklearn.impute import SimpleImputer

logger = logging.getLogger(__name__)


class FeatureEngineer:
    """Feature engineering pipeline for RabbitMQ metrics data."""
    
    def __init__(self):
        """Initialize the feature engineer."""
        self.scalers = {}
        self.imputers = {}
        self.feature_columns = []
    
    def create_time_features(self, data: pd.DataFrame) -> pd.DataFrame:
        """
        Create time-based features from timestamp.
        
        Args:
            data: DataFrame with timestamp column
            
        Returns:
            DataFrame with additional time features
        """
        if 'timestamp' not in data.columns:
            raise ValueError("DataFrame must contain 'timestamp' column")
        
        df = data.copy()
        
        # Extract time components
        df['hour'] = df['timestamp'].dt.hour
        df['day_of_week'] = df['timestamp'].dt.dayofweek
        df['day_of_month'] = df['timestamp'].dt.day
        df['month'] = df['timestamp'].dt.month
        
        # Create cyclical features for time components
        df['hour_sin'] = np.sin(2 * np.pi * df['hour'] / 24)
        df['hour_cos'] = np.cos(2 * np.pi * df['hour'] / 24)
        df['day_sin'] = np.sin(2 * np.pi * df['day_of_week'] / 7)
        df['day_cos'] = np.cos(2 * np.pi * df['day_of_week'] / 7)
        
        # Business hours indicator
        df['is_business_hours'] = ((df['hour'] >= 9) & (df['hour'] <= 17)).astype(int)
        df['is_weekend'] = (df['day_of_week'] >= 5).astype(int)
        
        logger.info("Created time-based features")
        return df
    
    def create_statistical_features(
        self, 
        data: pd.DataFrame, 
        window_sizes: List[int] = [5, 15, 60]
    ) -> pd.DataFrame:
        """
        Create statistical features using rolling windows.
        
        Args:
            data: DataFrame with metrics data
            window_sizes: List of window sizes in minutes
            
        Returns:
            DataFrame with statistical features
        """
        if 'value' not in data.columns:
            raise ValueError("DataFrame must contain 'value' column")
        
        df = data.copy()
        
        # Sort by timestamp to ensure proper rolling calculations
        df = df.sort_values('timestamp')
        
        for window in window_sizes:
            # Rolling statistics
            df[f'rolling_mean_{window}m'] = df['value'].rolling(
                window=window, min_periods=1
            ).mean()
            
            df[f'rolling_std_{window}m'] = df['value'].rolling(
                window=window, min_periods=1
            ).std()
            
            df[f'rolling_min_{window}m'] = df['value'].rolling(
                window=window, min_periods=1
            ).min()
            
            df[f'rolling_max_{window}m'] = df['value'].rolling(
                window=window, min_periods=1
            ).max()
            
            # Rate of change
            df[f'rate_of_change_{window}m'] = df['value'].pct_change(periods=window)
            
            # Z-score relative to rolling window
            rolling_mean = df[f'rolling_mean_{window}m']
            rolling_std = df[f'rolling_std_{window}m']
            df[f'z_score_{window}m'] = (df['value'] - rolling_mean) / (rolling_std + 1e-8)
        
        logger.info(f"Created statistical features for windows: {window_sizes}")
        return df
    
    def create_lag_features(
        self, 
        data: pd.DataFrame, 
        lag_periods: List[int] = [1, 5, 15, 30]
    ) -> pd.DataFrame:
        """
        Create lag features for time series analysis.
        
        Args:
            data: DataFrame with metrics data
            lag_periods: List of lag periods
            
        Returns:
            DataFrame with lag features
        """
        if 'value' not in data.columns:
            raise ValueError("DataFrame must contain 'value' column")
        
        df = data.copy()
        df = df.sort_values('timestamp')
        
        for lag in lag_periods:
            df[f'lag_{lag}'] = df['value'].shift(lag)
            
            # Difference features
            df[f'diff_{lag}'] = df['value'] - df[f'lag_{lag}']
            df[f'pct_change_{lag}'] = df['value'].pct_change(periods=lag)
        
        logger.info(f"Created lag features for periods: {lag_periods}")
        return df
    
    def create_anomaly_indicators(self, data: pd.DataFrame) -> pd.DataFrame:
        """
        Create basic anomaly indicator features.
        
        Args:
            data: DataFrame with metrics data
            
        Returns:
            DataFrame with anomaly indicators
        """
        df = data.copy()
        
        if 'value' not in df.columns:
            return df
        
        # IQR-based outlier detection
        Q1 = df['value'].quantile(0.25)
        Q3 = df['value'].quantile(0.75)
        IQR = Q3 - Q1
        lower_bound = Q1 - 1.5 * IQR
        upper_bound = Q3 + 1.5 * IQR
        
        df['is_outlier_iqr'] = ((df['value'] < lower_bound) | 
                               (df['value'] > upper_bound)).astype(int)
        
        # Z-score based outlier detection
        mean_val = df['value'].mean()
        std_val = df['value'].std()
        df['z_score_global'] = (df['value'] - mean_val) / (std_val + 1e-8)
        df['is_outlier_zscore'] = (np.abs(df['z_score_global']) > 3).astype(int)
        
        # Sudden change detection
        df['sudden_change'] = (np.abs(df['value'].diff()) > 2 * std_val).astype(int)
        
        logger.info("Created anomaly indicator features")
        return df
    
    def prepare_features_for_training(
        self, 
        data: pd.DataFrame,
        target_column: Optional[str] = None,
        scale_features: bool = True
    ) -> Tuple[pd.DataFrame, Optional[pd.Series]]:
        """
        Prepare features for ML model training.
        
        Args:
            data: DataFrame with engineered features
            target_column: Name of target column (for supervised learning)
            scale_features: Whether to scale features
            
        Returns:
            Tuple of (features DataFrame, target Series)
        """
        df = data.copy()
        
        # Remove non-feature columns
        exclude_columns = ['timestamp', 'node_id', 'metric_type', 'queue_name']
        if target_column:
            exclude_columns.append(target_column)
        
        feature_columns = [col for col in df.columns if col not in exclude_columns]
        features_df = df[feature_columns]
        
        # Handle missing values
        if not hasattr(self, '_imputer_fitted'):
            self.imputer = SimpleImputer(strategy='median')
            features_df = pd.DataFrame(
                self.imputer.fit_transform(features_df),
                columns=features_df.columns,
                index=features_df.index
            )
            self._imputer_fitted = True
        else:
            features_df = pd.DataFrame(
                self.imputer.transform(features_df),
                columns=features_df.columns,
                index=features_df.index
            )
        
        # Scale features if requested
        if scale_features:
            if not hasattr(self, '_scaler_fitted'):
                self.scaler = StandardScaler()
                features_df = pd.DataFrame(
                    self.scaler.fit_transform(features_df),
                    columns=features_df.columns,
                    index=features_df.index
                )
                self._scaler_fitted = True
            else:
                features_df = pd.DataFrame(
                    self.scaler.transform(features_df),
                    columns=features_df.columns,
                    index=features_df.index
                )
        
        # Store feature columns for later use
        self.feature_columns = feature_columns
        
        # Extract target if specified
        target = df[target_column] if target_column and target_column in df.columns else None
        
        logger.info(f"Prepared {len(feature_columns)} features for training")
        return features_df, target
    
    def transform_new_data(self, data: pd.DataFrame) -> pd.DataFrame:
        """
        Transform new data using fitted scalers and imputers.
        
        Args:
            data: New data to transform
            
        Returns:
            Transformed DataFrame
        """
        if not hasattr(self, '_scaler_fitted') or not hasattr(self, '_imputer_fitted'):
            raise ValueError("Feature engineer must be fitted before transforming new data")
        
        # Apply same feature engineering steps
        df = self.create_time_features(data)
        df = self.create_statistical_features(df)
        df = self.create_lag_features(df)
        df = self.create_anomaly_indicators(df)
        
        # Select only the features used during training
        features_df = df[self.feature_columns]
        
        # Apply imputation and scaling
        features_df = pd.DataFrame(
            self.imputer.transform(features_df),
            columns=features_df.columns,
            index=features_df.index
        )
        
        if hasattr(self, 'scaler'):
            features_df = pd.DataFrame(
                self.scaler.transform(features_df),
                columns=features_df.columns,
                index=features_df.index
            )
        
        return features_df
    
    def get_feature_importance_names(self) -> List[str]:
        """Get the names of features used for training."""
        return self.feature_columns.copy() if self.feature_columns else []