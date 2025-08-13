"""
Historical data extraction service for ML model training.
Extracts and validates historical data from time-series database.
"""

import logging
from datetime import datetime, timedelta
from typing import List, Dict, Optional, Tuple
import pandas as pd
import numpy as np
from influxdb_client import InfluxDBClient
from influxdb_client.client.query_api import QueryApi

logger = logging.getLogger(__name__)


class HistoricalDataExtractor:
    """Extracts historical data from InfluxDB for ML model training."""
    
    def __init__(self, influx_url: str, token: str, org: str, bucket: str):
        """Initialize the data extractor with InfluxDB connection parameters."""
        self.client = InfluxDBClient(url=influx_url, token=token, org=org)
        self.query_api = self.client.query_api()
        self.bucket = bucket
        self.org = org
    
    def extract_metrics_data(
        self, 
        start_time: datetime, 
        end_time: datetime,
        metric_types: Optional[List[str]] = None,
        node_ids: Optional[List[str]] = None
    ) -> pd.DataFrame:
        """
        Extract historical metrics data for the specified time range.
        
        Args:
            start_time: Start of the time range
            end_time: End of the time range  
            metric_types: List of metric types to extract (optional)
            node_ids: List of node IDs to extract (optional)
            
        Returns:
            DataFrame with historical metrics data
        """
        try:
            # Build Flux query
            query = f'''
            from(bucket: "{self.bucket}")
                |> range(start: {start_time.isoformat()}Z, stop: {end_time.isoformat()}Z)
                |> filter(fn: (r) => r["_measurement"] == "rabbitmq_metrics")
            '''
            
            if metric_types:
                metric_filter = ' or '.join([f'r["metric_type"] == "{mt}"' for mt in metric_types])
                query += f'|> filter(fn: (r) => {metric_filter})'
            
            if node_ids:
                node_filter = ' or '.join([f'r["node_id"] == "{nid}"' for nid in node_ids])
                query += f'|> filter(fn: (r) => {node_filter})'
            
            query += '|> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")'
            
            logger.info(f"Executing query for time range {start_time} to {end_time}")
            
            # Execute query and convert to DataFrame
            result = self.query_api.query_data_frame(query)
            
            if result.empty:
                logger.warning(f"No data found for time range {start_time} to {end_time}")
                return pd.DataFrame()
            
            # Standardize column names and data types
            result = self._standardize_dataframe(result)
            
            logger.info(f"Extracted {len(result)} records")
            return result
            
        except Exception as e:
            logger.error(f"Error extracting metrics data: {str(e)}")
            raise
    
    def validate_data_completeness(
        self, 
        data: pd.DataFrame, 
        expected_interval_seconds: int = 15
    ) -> Dict[str, float]:
        """
        Validate data completeness and quality.
        
        Args:
            data: DataFrame to validate
            expected_interval_seconds: Expected interval between data points
            
        Returns:
            Dictionary with validation metrics
        """
        if data.empty:
            return {
                'completeness_ratio': 0.0,
                'missing_data_points': 0,
                'data_quality_score': 0.0
            }
        
        # Calculate expected number of data points
        time_range = data['timestamp'].max() - data['timestamp'].min()
        expected_points = int(time_range.total_seconds() / expected_interval_seconds)
        actual_points = len(data)
        
        # Calculate completeness ratio
        completeness_ratio = min(actual_points / expected_points, 1.0) if expected_points > 0 else 0.0
        
        # Check for missing values
        missing_values = data.isnull().sum().sum()
        total_values = data.size
        data_quality_score = 1.0 - (missing_values / total_values) if total_values > 0 else 0.0
        
        validation_metrics = {
            'completeness_ratio': completeness_ratio,
            'missing_data_points': expected_points - actual_points,
            'data_quality_score': data_quality_score,
            'total_records': actual_points,
            'expected_records': expected_points,
            'missing_values': missing_values
        }
        
        logger.info(f"Data validation metrics: {validation_metrics}")
        return validation_metrics
    
    def get_baseline_period_data(self, days: int = 30) -> pd.DataFrame:
        """
        Extract baseline data for the specified number of days.
        
        Args:
            days: Number of days of historical data to extract
            
        Returns:
            DataFrame with baseline data
        """
        end_time = datetime.utcnow()
        start_time = end_time - timedelta(days=days)
        
        logger.info(f"Extracting {days} days of baseline data")
        return self.extract_metrics_data(start_time, end_time)
    
    def _standardize_dataframe(self, df: pd.DataFrame) -> pd.DataFrame:
        """Standardize DataFrame column names and data types."""
        # Rename columns to match expected format
        column_mapping = {
            '_time': 'timestamp',
            'node_id': 'node_id',
            'metric_type': 'metric_type',
            'queue_name': 'queue_name',
            'value': 'value'
        }
        
        # Only rename columns that exist
        existing_columns = {k: v for k, v in column_mapping.items() if k in df.columns}
        df = df.rename(columns=existing_columns)
        
        # Ensure timestamp is datetime
        if 'timestamp' in df.columns:
            df['timestamp'] = pd.to_datetime(df['timestamp'])
        
        # Ensure value is numeric
        if 'value' in df.columns:
            df['value'] = pd.to_numeric(df['value'], errors='coerce')
        
        # Sort by timestamp
        if 'timestamp' in df.columns:
            df = df.sort_values('timestamp')
        
        return df
    
    def close(self):
        """Close the InfluxDB client connection."""
        if self.client:
            self.client.close()