"""
Unit tests for historical data extractor.
"""

import unittest
from unittest.mock import Mock, patch, MagicMock
from datetime import datetime, timedelta
import pandas as pd
import numpy as np

from training_data.extractor import HistoricalDataExtractor


class TestHistoricalDataExtractor(unittest.TestCase):
    """Test cases for HistoricalDataExtractor."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.extractor = HistoricalDataExtractor(
            influx_url="http://localhost:8086",
            token="test-token",
            org="test-org",
            bucket="test-bucket"
        )
    
    @patch('training_data.extractor.InfluxDBClient')
    def test_initialization(self, mock_client):
        """Test extractor initialization."""
        extractor = HistoricalDataExtractor(
            "http://test:8086", "token", "org", "bucket"
        )
        
        mock_client.assert_called_once_with(
            url="http://test:8086", 
            token="token", 
            org="org"
        )
        self.assertEqual(extractor.bucket, "bucket")
        self.assertEqual(extractor.org, "org")
    
    def test_extract_metrics_data_empty_result(self):
        """Test extraction with empty result."""
        # Mock empty DataFrame result
        self.extractor.query_api = Mock()
        self.extractor.query_api.query_data_frame.return_value = pd.DataFrame()
        
        start_time = datetime(2024, 1, 1)
        end_time = datetime(2024, 1, 2)
        
        result = self.extractor.extract_metrics_data(start_time, end_time)
        
        self.assertTrue(result.empty)
        self.extractor.query_api.query_data_frame.assert_called_once()
    
    def test_extract_metrics_data_with_filters(self):
        """Test extraction with metric type and node filters."""
        # Mock DataFrame result
        mock_data = pd.DataFrame({
            '_time': [datetime(2024, 1, 1, 10, 0), datetime(2024, 1, 1, 10, 1)],
            'node_id': ['node1', 'node1'],
            'metric_type': ['queue_depth', 'queue_depth'],
            'value': [100, 105]
        })
        
        self.extractor.query_api = Mock()
        self.extractor.query_api.query_data_frame.return_value = mock_data
        
        start_time = datetime(2024, 1, 1)
        end_time = datetime(2024, 1, 2)
        
        result = self.extractor.extract_metrics_data(
            start_time, end_time,
            metric_types=['queue_depth'],
            node_ids=['node1']
        )
        
        self.assertFalse(result.empty)
        self.assertEqual(len(result), 2)
        self.assertIn('timestamp', result.columns)
        self.assertIn('value', result.columns)
    
    def test_validate_data_completeness_empty_data(self):
        """Test validation with empty data."""
        empty_df = pd.DataFrame()
        
        metrics = self.extractor.validate_data_completeness(empty_df)
        
        expected = {
            'completeness_ratio': 0.0,
            'missing_data_points': 0,
            'data_quality_score': 0.0
        }
        
        for key, value in expected.items():
            self.assertEqual(metrics[key], value)
    
    def test_validate_data_completeness_complete_data(self):
        """Test validation with complete data."""
        # Create data with 15-second intervals for 1 hour
        timestamps = pd.date_range(
            start='2024-01-01 10:00:00',
            end='2024-01-01 11:00:00',
            freq='15s'
        )
        
        data = pd.DataFrame({
            'timestamp': timestamps,
            'value': np.random.randn(len(timestamps))
        })
        
        metrics = self.extractor.validate_data_completeness(data, expected_interval_seconds=15)
        
        # Should have perfect completeness
        self.assertAlmostEqual(metrics['completeness_ratio'], 1.0, places=2)
        self.assertLessEqual(abs(metrics['missing_data_points']), 1)  # Allow for small rounding differences
        self.assertEqual(metrics['data_quality_score'], 1.0)
    
    def test_validate_data_completeness_missing_data(self):
        """Test validation with missing data points."""
        # Create data with some missing points
        timestamps = pd.date_range(
            start='2024-01-01 10:00:00',
            periods=100,
            freq='15s'
        )
        
        # Remove every 5th point to simulate missing data
        timestamps = timestamps[::2]  # Take every other point
        
        data = pd.DataFrame({
            'timestamp': timestamps,
            'value': np.random.randn(len(timestamps))
        })
        
        metrics = self.extractor.validate_data_completeness(data, expected_interval_seconds=15)
        
        # Should have ~50% completeness
        self.assertLess(metrics['completeness_ratio'], 1.0)
        self.assertGreater(metrics['missing_data_points'], 0)
    
    def test_get_baseline_period_data(self):
        """Test baseline data extraction."""
        mock_data = pd.DataFrame({
            'timestamp': [datetime.now()],
            'value': [100]
        })
        
        # Mock the extract_metrics_data method
        self.extractor.extract_metrics_data = Mock(return_value=mock_data)
        
        result = self.extractor.get_baseline_period_data(days=7)
        
        self.assertFalse(result.empty)
        self.extractor.extract_metrics_data.assert_called_once()
        
        # Check that the time range is approximately correct
        call_args = self.extractor.extract_metrics_data.call_args[0]
        start_time, end_time = call_args
        
        time_diff = end_time - start_time
        self.assertAlmostEqual(time_diff.days, 7, delta=1)
    
    def test_standardize_dataframe(self):
        """Test DataFrame standardization."""
        # Create test DataFrame with various column names
        df = pd.DataFrame({
            '_time': ['2024-01-01T10:00:00Z', '2024-01-01T10:01:00Z'],
            'node_id': ['node1', 'node1'],
            'metric_type': ['queue_depth', 'queue_depth'],
            'value': ['100', '105'],  # String values to test conversion
            'extra_column': ['a', 'b']
        })
        
        result = self.extractor._standardize_dataframe(df)
        
        # Check column renaming
        self.assertIn('timestamp', result.columns)
        self.assertIn('value', result.columns)
        
        # Check data type conversion
        self.assertTrue(pd.api.types.is_datetime64_any_dtype(result['timestamp']))
        self.assertTrue(pd.api.types.is_numeric_dtype(result['value']))
        
        # Check sorting
        self.assertTrue(result['timestamp'].is_monotonic_increasing)
    
    def test_standardize_dataframe_missing_columns(self):
        """Test standardization with missing expected columns."""
        df = pd.DataFrame({
            'some_column': [1, 2, 3],
            'another_column': ['a', 'b', 'c']
        })
        
        result = self.extractor._standardize_dataframe(df)
        
        # Should return DataFrame unchanged if expected columns are missing
        self.assertEqual(len(result.columns), 2)
        self.assertIn('some_column', result.columns)
    
    @patch('training_data.extractor.InfluxDBClient')
    def test_close(self, mock_client_class):
        """Test closing the client connection."""
        mock_client = Mock()
        mock_client_class.return_value = mock_client
        
        extractor = HistoricalDataExtractor("url", "token", "org", "bucket")
        extractor.close()
        
        mock_client.close.assert_called_once()
    
    def test_extract_metrics_data_exception_handling(self):
        """Test exception handling during data extraction."""
        self.extractor.query_api = Mock()
        self.extractor.query_api.query_data_frame.side_effect = Exception("Database error")
        
        start_time = datetime(2024, 1, 1)
        end_time = datetime(2024, 1, 2)
        
        with self.assertRaises(Exception) as context:
            self.extractor.extract_metrics_data(start_time, end_time)
        
        self.assertIn("Database error", str(context.exception))


if __name__ == '__main__':
    unittest.main()