"""
Unit tests for training data service.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
import pandas as pd
import numpy as np
from datetime import datetime

from training_data.service import TrainingDataService


class TestTrainingDataService(unittest.TestCase):
    """Test cases for TrainingDataService."""
    
    def setUp(self):
        """Set up test fixtures."""
        with patch('training_data.service.HistoricalDataExtractor'):
            self.service = TrainingDataService(
                influx_url="http://localhost:8086",
                influx_token="test-token",
                influx_org="test-org",
                influx_bucket="test-bucket"
            )
        
        # Create sample data
        timestamps = pd.date_range(
            start='2024-01-01 00:00:00',
            periods=1000,
            freq='15min'
        )
        
        self.sample_data = pd.DataFrame({
            'timestamp': timestamps,
            'value': np.random.randn(1000) * 10 + 100,
            'node_id': ['node1'] * 500 + ['node2'] * 500,
            'metric_type': ['queue_depth'] * 1000
        })
    
    def test_initialization(self):
        """Test service initialization."""
        with patch('training_data.service.HistoricalDataExtractor') as mock_extractor:
            with patch('training_data.service.FeatureEngineer') as mock_engineer:
                service = TrainingDataService("url", "token", "org", "bucket")
                
                mock_extractor.assert_called_once_with("url", "token", "org", "bucket")
                mock_engineer.assert_called_once()
    
    def test_prepare_training_data_no_data(self):
        """Test preparation with no historical data."""
        # Mock empty data
        self.service.extractor.get_baseline_period_data = Mock(return_value=pd.DataFrame())
        
        with self.assertRaises(ValueError) as context:
            self.service.prepare_training_data()
        
        self.assertIn("No historical data", str(context.exception))
    
    def test_prepare_training_data_success(self):
        """Test successful training data preparation."""
        # Mock data extraction
        self.service.extractor.get_baseline_period_data = Mock(return_value=self.sample_data)
        self.service.extractor.validate_data_completeness = Mock(return_value={
            'data_quality_score': 0.95,
            'completeness_ratio': 0.98
        })
        
        # Mock feature engineering
        self.service._engineer_features = Mock(return_value=self.sample_data)
        
        result = self.service.prepare_training_data(days_of_history=30)
        
        # Check that datasets are created for each metric/node combination
        self.assertIsInstance(result, dict)
        self.assertGreater(len(result), 0)
        
        # Check structure of each dataset
        for key, dataset in result.items():
            self.assertIn('train', dataset)
            self.assertIn('validation', dataset)
            self.assertIn('metadata', dataset)
            
            # Check metadata
            metadata = dataset['metadata']
            self.assertIn('metric_type', metadata)
            self.assertIn('node_id', metadata)
            self.assertIn('train_size', metadata)
            self.assertIn('validation_size', metadata)
    
    def test_prepare_training_data_with_filters(self):
        """Test training data preparation with filters."""
        self.service.extractor.get_baseline_period_data = Mock(return_value=self.sample_data)
        self.service.extractor.validate_data_completeness = Mock(return_value={
            'data_quality_score': 0.95
        })
        self.service._engineer_features = Mock(return_value=self.sample_data)
        
        result = self.service.prepare_training_data(
            metric_types=['queue_depth'],
            node_ids=['node1']
        )
        
        # Should only have data for the filtered combinations
        self.assertIsInstance(result, dict)
        
        # Check that filtering was applied (mock should be called with filtered data)
        self.service.extractor.get_baseline_period_data.assert_called_once()
    
    def test_prepare_training_data_insufficient_data(self):
        """Test preparation with insufficient data per group."""
        # Create small dataset
        small_data = self.sample_data.iloc[:50].copy()  # Only 50 points
        
        self.service.extractor.get_baseline_period_data = Mock(return_value=small_data)
        self.service.extractor.validate_data_completeness = Mock(return_value={
            'data_quality_score': 0.95
        })
        
        result = self.service.prepare_training_data()
        
        # Should skip groups with insufficient data
        # Since we have 50 points split between 2 nodes, each group has 25 points < 100 minimum
        self.assertEqual(len(result), 0)
    
    def test_prepare_anomaly_training_data(self):
        """Test anomaly training data preparation."""
        self.service.extractor.get_baseline_period_data = Mock(return_value=self.sample_data)
        self.service._engineer_features = Mock(return_value=self.sample_data)
        
        # Mock feature preparation
        mock_features = pd.DataFrame(np.random.randn(500, 10))
        self.service.feature_engineer.prepare_features_for_training = Mock(
            return_value=(mock_features, None)
        )
        
        features, labels = self.service.prepare_anomaly_training_data()
        
        # Check results
        self.assertIsInstance(features, pd.DataFrame)
        self.assertIsInstance(labels, pd.Series)
        self.assertEqual(len(features), len(labels))
        
        # Labels should be binary
        self.assertTrue(all(labels.isin([0, 1])))
    
    def test_prepare_anomaly_training_data_no_data(self):
        """Test anomaly training data with no historical data."""
        self.service.extractor.get_baseline_period_data = Mock(return_value=pd.DataFrame())
        
        with self.assertRaises(ValueError) as context:
            self.service.prepare_anomaly_training_data()
        
        self.assertIn("No historical data", str(context.exception))
    
    def test_prepare_time_series_data(self):
        """Test time series data preparation."""
        # Filter sample data for specific metric/node
        filtered_data = self.sample_data[
            (self.sample_data['metric_type'] == 'queue_depth') &
            (self.sample_data['node_id'] == 'node1')
        ]
        
        self.service.extractor.get_baseline_period_data = Mock(return_value=self.sample_data)
        self.service._engineer_features = Mock(return_value=filtered_data)
        
        # Mock feature preparation
        mock_features = pd.DataFrame(np.random.randn(len(filtered_data), 5))
        self.service.feature_engineer.prepare_features_for_training = Mock(
            return_value=(mock_features, None)
        )
        
        result = self.service.prepare_time_series_data(
            metric_type='queue_depth',
            node_id='node1',
            sequence_length=60,
            prediction_horizon=15
        )
        
        # Check result structure
        expected_keys = ['X_train', 'y_train', 'X_val', 'y_val', 'feature_names', 
                        'sequence_length', 'prediction_horizon']
        for key in expected_keys:
            self.assertIn(key, result)
        
        # Check array shapes
        self.assertEqual(result['X_train'].ndim, 3)  # (samples, sequence_length, features)
        self.assertEqual(result['y_train'].ndim, 2)  # (samples, prediction_horizon)
        self.assertEqual(result['sequence_length'], 60)
        self.assertEqual(result['prediction_horizon'], 15)
    
    def test_prepare_time_series_data_insufficient_data(self):
        """Test time series preparation with insufficient data."""
        # Create very small dataset
        small_data = pd.DataFrame({
            'timestamp': pd.date_range('2024-01-01', periods=10, freq='15min'),
            'value': np.random.randn(10),
            'node_id': ['node1'] * 10,
            'metric_type': ['queue_depth'] * 10
        })
        
        self.service.extractor.get_baseline_period_data = Mock(return_value=small_data)
        
        with self.assertRaises(ValueError) as context:
            self.service.prepare_time_series_data(
                'queue_depth', 'node1', sequence_length=60, prediction_horizon=15
            )
        
        self.assertIn("Insufficient data", str(context.exception))
    
    def test_create_sequences(self):
        """Test sequence creation for time series."""
        # Create test data
        data = np.random.randn(100, 3)  # 100 time steps, 3 features
        
        X, y = self.service._create_sequences(data, sequence_length=10, prediction_horizon=5)
        
        # Check shapes
        expected_samples = 100 - 10 - 5 + 1  # 86 samples
        self.assertEqual(X.shape, (expected_samples, 10, 3))
        self.assertEqual(y.shape, (expected_samples, 5))
        
        # Check that sequences are created correctly
        # First sequence should be data[0:10]
        np.testing.assert_array_equal(X[0], data[0:10])
        # First target should be next 5 values of first feature
        np.testing.assert_array_equal(y[0], data[10:15, 0])
    
    def test_get_data_statistics_no_data(self):
        """Test statistics with no data."""
        self.service.extractor.get_baseline_period_data = Mock(return_value=pd.DataFrame())
        
        stats = self.service.get_data_statistics()
        
        self.assertIn('error', stats)
        self.assertEqual(stats['error'], 'No data available')
    
    def test_get_data_statistics_with_data(self):
        """Test statistics with data."""
        self.service.extractor.get_baseline_period_data = Mock(return_value=self.sample_data)
        self.service.extractor.validate_data_completeness = Mock(return_value={
            'completeness_ratio': 0.95,
            'data_quality_score': 0.90
        })
        
        stats = self.service.get_data_statistics()
        
        # Check expected keys
        expected_keys = ['total_records', 'date_range', 'metric_types', 'node_ids', 'data_quality']
        for key in expected_keys:
            self.assertIn(key, stats)
        
        # Check values
        self.assertEqual(stats['total_records'], len(self.sample_data))
        self.assertIn('start', stats['date_range'])
        self.assertIn('end', stats['date_range'])
        self.assertIsInstance(stats['metric_types'], dict)
        self.assertIsInstance(stats['node_ids'], dict)
    
    def test_engineer_features(self):
        """Test feature engineering method."""
        # Mock all feature engineering methods
        self.service.feature_engineer.create_time_features = Mock(return_value=self.sample_data)
        self.service.feature_engineer.create_statistical_features = Mock(return_value=self.sample_data)
        self.service.feature_engineer.create_lag_features = Mock(return_value=self.sample_data)
        self.service.feature_engineer.create_anomaly_indicators = Mock(return_value=self.sample_data)
        
        result = self.service._engineer_features(self.sample_data)
        
        # Check that all feature engineering methods were called
        self.service.feature_engineer.create_time_features.assert_called_once()
        self.service.feature_engineer.create_statistical_features.assert_called_once()
        self.service.feature_engineer.create_lag_features.assert_called_once()
        self.service.feature_engineer.create_anomaly_indicators.assert_called_once()
        
        self.assertEqual(result.shape, self.sample_data.shape)
    
    def test_close(self):
        """Test closing the service."""
        self.service.extractor.close = Mock()
        
        self.service.close()
        
        self.service.extractor.close.assert_called_once()


if __name__ == '__main__':
    unittest.main()