"""
Unit tests for feature engineering pipeline.
"""

import unittest
import pandas as pd
import numpy as np
from datetime import datetime, timedelta

from training_data.feature_engineering import FeatureEngineer


class TestFeatureEngineer(unittest.TestCase):
    """Test cases for FeatureEngineer."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.feature_engineer = FeatureEngineer()
        
        # Create sample data
        timestamps = pd.date_range(
            start='2024-01-01 00:00:00',
            periods=100,
            freq='15min'
        )
        
        self.sample_data = pd.DataFrame({
            'timestamp': timestamps,
            'value': np.random.randn(100) * 10 + 100,  # Random values around 100
            'node_id': ['node1'] * 100,
            'metric_type': ['queue_depth'] * 100
        })
    
    def test_create_time_features(self):
        """Test time-based feature creation."""
        result = self.feature_engineer.create_time_features(self.sample_data)
        
        # Check that time features are created
        expected_features = [
            'hour', 'day_of_week', 'day_of_month', 'month',
            'hour_sin', 'hour_cos', 'day_sin', 'day_cos',
            'is_business_hours', 'is_weekend'
        ]
        
        for feature in expected_features:
            self.assertIn(feature, result.columns)
        
        # Check value ranges
        self.assertTrue(all(0 <= result['hour']) and all(result['hour'] <= 23))
        self.assertTrue(all(0 <= result['day_of_week']) and all(result['day_of_week'] <= 6))
        self.assertTrue(all(-1 <= result['hour_sin']) and all(result['hour_sin'] <= 1))
        self.assertTrue(all(-1 <= result['hour_cos']) and all(result['hour_cos'] <= 1))
        self.assertTrue(all(result['is_business_hours'].isin([0, 1])))
        self.assertTrue(all(result['is_weekend'].isin([0, 1])))
    
    def test_create_time_features_missing_timestamp(self):
        """Test time features with missing timestamp column."""
        data_no_timestamp = self.sample_data.drop('timestamp', axis=1)
        
        with self.assertRaises(ValueError) as context:
            self.feature_engineer.create_time_features(data_no_timestamp)
        
        self.assertIn("timestamp", str(context.exception))
    
    def test_create_statistical_features(self):
        """Test statistical feature creation."""
        window_sizes = [5, 15]
        result = self.feature_engineer.create_statistical_features(
            self.sample_data, window_sizes=window_sizes
        )
        
        # Check that statistical features are created for each window
        for window in window_sizes:
            expected_features = [
                f'rolling_mean_{window}m',
                f'rolling_std_{window}m',
                f'rolling_min_{window}m',
                f'rolling_max_{window}m',
                f'rate_of_change_{window}m',
                f'z_score_{window}m'
            ]
            
            for feature in expected_features:
                self.assertIn(feature, result.columns)
        
        # Check that rolling statistics make sense
        self.assertTrue(all(result['rolling_min_5m'] <= result['rolling_max_5m']))
        self.assertFalse(result['rolling_mean_5m'].isna().all())
    
    def test_create_statistical_features_missing_value(self):
        """Test statistical features with missing value column."""
        data_no_value = self.sample_data.drop('value', axis=1)
        
        with self.assertRaises(ValueError) as context:
            self.feature_engineer.create_statistical_features(data_no_value)
        
        self.assertIn("value", str(context.exception))
    
    def test_create_lag_features(self):
        """Test lag feature creation."""
        lag_periods = [1, 5, 10]
        result = self.feature_engineer.create_lag_features(
            self.sample_data, lag_periods=lag_periods
        )
        
        # Check that lag features are created
        for lag in lag_periods:
            expected_features = [
                f'lag_{lag}',
                f'diff_{lag}',
                f'pct_change_{lag}'
            ]
            
            for feature in expected_features:
                self.assertIn(feature, result.columns)
        
        # Check that lag features have expected NaN values at the beginning
        self.assertTrue(result['lag_1'].iloc[0] != result['lag_1'].iloc[0])  # NaN check
        self.assertFalse(result['lag_1'].iloc[-1] != result['lag_1'].iloc[-1])  # Not NaN
    
    def test_create_anomaly_indicators(self):
        """Test anomaly indicator creation."""
        result = self.feature_engineer.create_anomaly_indicators(self.sample_data)
        
        expected_features = [
            'is_outlier_iqr',
            'z_score_global',
            'is_outlier_zscore',
            'sudden_change'
        ]
        
        for feature in expected_features:
            self.assertIn(feature, result.columns)
        
        # Check that binary indicators are actually binary
        self.assertTrue(all(result['is_outlier_iqr'].isin([0, 1])))
        self.assertTrue(all(result['is_outlier_zscore'].isin([0, 1])))
        self.assertTrue(all(result['sudden_change'].isin([0, 1])))
    
    def test_create_anomaly_indicators_no_value_column(self):
        """Test anomaly indicators with no value column."""
        data_no_value = self.sample_data.drop('value', axis=1)
        
        result = self.feature_engineer.create_anomaly_indicators(data_no_value)
        
        # Should return original DataFrame if no value column
        self.assertEqual(len(result.columns), len(data_no_value.columns))
    
    def test_prepare_features_for_training(self):
        """Test feature preparation for training."""
        # Add some engineered features first
        data_with_features = self.feature_engineer.create_time_features(self.sample_data)
        data_with_features = self.feature_engineer.create_statistical_features(data_with_features)
        
        features, target = self.feature_engineer.prepare_features_for_training(
            data_with_features, scale_features=True
        )
        
        # Check that non-feature columns are excluded
        excluded_columns = ['timestamp', 'node_id', 'metric_type', 'queue_name']
        for col in excluded_columns:
            if col in data_with_features.columns:
                self.assertNotIn(col, features.columns)
        
        # Check that features are scaled (mean should be close to 0)
        for col in features.columns:
            if not features[col].isna().all():
                self.assertAlmostEqual(features[col].mean(), 0, places=1)
        
        # Target should be None since no target column specified
        self.assertIsNone(target)
    
    def test_prepare_features_for_training_with_target(self):
        """Test feature preparation with target column."""
        # Add a target column
        data_with_target = self.sample_data.copy()
        data_with_target['is_anomaly'] = np.random.choice([0, 1], size=len(data_with_target))
        
        # Add some features
        data_with_features = self.feature_engineer.create_time_features(data_with_target)
        
        features, target = self.feature_engineer.prepare_features_for_training(
            data_with_features, target_column='is_anomaly', scale_features=False
        )
        
        # Check that target is extracted correctly
        self.assertIsNotNone(target)
        self.assertEqual(len(target), len(data_with_features))
        self.assertNotIn('is_anomaly', features.columns)
    
    def test_transform_new_data_not_fitted(self):
        """Test transforming new data without fitting first."""
        with self.assertRaises(ValueError) as context:
            self.feature_engineer.transform_new_data(self.sample_data)
        
        self.assertIn("fitted", str(context.exception))
    
    def test_transform_new_data_after_fitting(self):
        """Test transforming new data after fitting."""
        # First fit the feature engineer
        data_with_features = self.feature_engineer.create_time_features(self.sample_data)
        data_with_features = self.feature_engineer.create_statistical_features(data_with_features)
        data_with_features = self.feature_engineer.create_lag_features(data_with_features)
        data_with_features = self.feature_engineer.create_anomaly_indicators(data_with_features)
        
        # Fit the scaler and imputer
        self.feature_engineer.prepare_features_for_training(data_with_features, scale_features=True)
        
        # Now transform new data
        new_data = self.sample_data.iloc[:10].copy()  # Use first 10 rows as "new" data
        
        transformed = self.feature_engineer.transform_new_data(new_data)
        
        # Check that transformation worked
        self.assertIsInstance(transformed, pd.DataFrame)
        self.assertEqual(len(transformed), len(new_data))
        
        # Check that features are scaled
        for col in transformed.columns:
            if not transformed[col].isna().all():
                # Scaled features should have reasonable range
                self.assertTrue(abs(transformed[col].mean()) < 5)
    
    def test_get_feature_importance_names(self):
        """Test getting feature names."""
        # Initially should be empty
        self.assertEqual(self.feature_engineer.get_feature_importance_names(), [])
        
        # After fitting, should have feature names
        data_with_features = self.feature_engineer.create_time_features(self.sample_data)
        self.feature_engineer.prepare_features_for_training(data_with_features)
        
        feature_names = self.feature_engineer.get_feature_importance_names()
        self.assertIsInstance(feature_names, list)
        self.assertGreater(len(feature_names), 0)
    
    def test_feature_engineering_pipeline_integration(self):
        """Test the complete feature engineering pipeline."""
        # Apply all feature engineering steps
        data = self.sample_data.copy()
        
        # Step 1: Time features
        data = self.feature_engineer.create_time_features(data)
        initial_columns = len(data.columns)
        
        # Step 2: Statistical features
        data = self.feature_engineer.create_statistical_features(data)
        self.assertGreater(len(data.columns), initial_columns)
        
        # Step 3: Lag features
        data = self.feature_engineer.create_lag_features(data)
        
        # Step 4: Anomaly indicators
        data = self.feature_engineer.create_anomaly_indicators(data)
        
        # Step 5: Prepare for training
        features, _ = self.feature_engineer.prepare_features_for_training(data)
        
        # Check final result
        self.assertIsInstance(features, pd.DataFrame)
        self.assertGreater(len(features.columns), 10)  # Should have many features
        self.assertEqual(len(features), len(self.sample_data))
    
    def test_handling_missing_values(self):
        """Test handling of missing values in feature engineering."""
        # Create data with missing values
        data_with_missing = self.sample_data.copy()
        data_with_missing.loc[10:20, 'value'] = np.nan
        
        # Apply feature engineering
        data = self.feature_engineer.create_time_features(data_with_missing)
        data = self.feature_engineer.create_statistical_features(data)
        
        # Prepare for training (should handle missing values)
        features, _ = self.feature_engineer.prepare_features_for_training(data)
        
        # Check that missing values are handled
        self.assertFalse(features.isna().all().any())  # No column should be all NaN


if __name__ == '__main__':
    unittest.main()