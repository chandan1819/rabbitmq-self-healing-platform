"""
Unit tests for anomaly detection models.
"""

import unittest
import numpy as np
import pandas as pd
from sklearn.datasets import make_blobs

from models.anomaly_detection import (
    IsolationForestAnomalyDetector,
    StatisticalAnomalyDetector,
    OneClassSVMAnomalyDetector
)


class TestIsolationForestAnomalyDetector(unittest.TestCase):
    """Test cases for IsolationForestAnomalyDetector."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.detector = IsolationForestAnomalyDetector()
        
        # Create synthetic data with some outliers
        np.random.seed(42)
        normal_data = np.random.normal(0, 1, (100, 3))
        outliers = np.random.normal(5, 1, (10, 3))  # Outliers far from normal data
        self.X_train = np.vstack([normal_data, outliers])
        
        # Create labels (1 for anomaly, 0 for normal)
        self.y_train = np.hstack([np.zeros(100), np.ones(10)])
        
        # Test data
        self.X_test = np.random.normal(0, 1, (20, 3))
    
    def test_initialization(self):
        """Test detector initialization."""
        self.assertEqual(self.detector.model_name, "isolation_forest")
        self.assertEqual(self.detector.model_version, "1.0.0")
        self.assertFalse(self.detector.is_trained)
        self.assertEqual(self.detector.contamination, 0.1)
        self.assertEqual(self.detector.n_estimators, 100)
    
    def test_train_without_labels(self):
        """Test training without ground truth labels."""
        metrics = self.detector.train(self.X_train)
        
        self.assertTrue(self.detector.is_trained)
        self.assertIsInstance(metrics, dict)
        
        # Check required metrics
        required_keys = ['training_samples', 'features', 'detected_anomalies', 'anomaly_rate']
        for key in required_keys:
            self.assertIn(key, metrics)
        
        self.assertEqual(metrics['training_samples'], 110)
        self.assertEqual(metrics['features'], 3)
        self.assertGreater(metrics['detected_anomalies'], 0)
    
    def test_train_with_labels(self):
        """Test training with ground truth labels."""
        metrics = self.detector.train(self.X_train, self.y_train)
        
        self.assertTrue(self.detector.is_trained)
        
        # Check additional metrics with labels
        label_metrics = ['precision', 'recall', 'f1_score']
        for key in label_metrics:
            self.assertIn(key, metrics)
        
        # Should have reasonable performance on synthetic data
        self.assertGreaterEqual(metrics['precision'], 0.0)
        self.assertGreaterEqual(metrics['recall'], 0.0)
    
    def test_predict_untrained(self):
        """Test prediction with untrained model."""
        with self.assertRaises(ValueError):
            self.detector.predict(self.X_test)
    
    def test_predict_trained(self):
        """Test prediction with trained model."""
        self.detector.train(self.X_train)
        
        result = self.detector.predict(self.X_test)
        
        self.assertIsInstance(result, dict)
        
        # Check required keys
        required_keys = ['predictions', 'anomaly_scores', 'confidence_scores', 'n_anomalies']
        for key in required_keys:
            self.assertIn(key, result)
        
        # Check data types and shapes
        self.assertEqual(len(result['predictions']), 20)
        self.assertEqual(len(result['anomaly_scores']), 20)
        self.assertEqual(len(result['confidence_scores']), 20)
        
        # Predictions should be binary
        self.assertTrue(all(p in [0, 1] for p in result['predictions']))
        
        # Confidence scores should be in [0, 1]
        self.assertTrue(all(0 <= c <= 1 for c in result['confidence_scores']))
    
    def test_validate_input_valid(self):
        """Test input validation with valid data."""
        valid_data = np.random.rand(10, 5)
        self.assertTrue(self.detector.validate_input(valid_data))
        
        valid_df = pd.DataFrame(valid_data)
        self.assertTrue(self.detector.validate_input(valid_df))
    
    def test_validate_input_invalid(self):
        """Test input validation with invalid data."""
        # Empty array
        self.assertFalse(self.detector.validate_input(np.array([])))
        
        # Wrong dimensions
        self.assertFalse(self.detector.validate_input(np.array([1, 2, 3])))
        
        # Non-finite values
        invalid_data = np.array([[1, 2, np.inf], [4, 5, 6]])
        self.assertFalse(self.detector.validate_input(invalid_data))
        
        # Wrong type
        self.assertFalse(self.detector.validate_input("not an array"))
    
    def test_set_hyperparameters(self):
        """Test hyperparameter setting."""
        # Train model first
        self.detector.train(self.X_train)
        self.assertTrue(self.detector.is_trained)
        
        # Change hyperparameters
        self.detector.set_hyperparameters(contamination=0.2, n_estimators=50)
        
        self.assertEqual(self.detector.contamination, 0.2)
        self.assertEqual(self.detector.n_estimators, 50)
        self.assertFalse(self.detector.is_trained)  # Should reset training status
    
    def test_pandas_dataframe_input(self):
        """Test handling of pandas DataFrame input."""
        df_train = pd.DataFrame(self.X_train, columns=['f1', 'f2', 'f3'])
        df_test = pd.DataFrame(self.X_test, columns=['f1', 'f2', 'f3'])
        
        # Train with DataFrame
        metrics = self.detector.train(df_train)
        self.assertTrue(self.detector.is_trained)
        
        # Predict with DataFrame
        result = self.detector.predict(df_test)
        self.assertEqual(len(result['predictions']), 20)


class TestStatisticalAnomalyDetector(unittest.TestCase):
    """Test cases for StatisticalAnomalyDetector."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.detector = StatisticalAnomalyDetector()
        
        # Create synthetic data
        np.random.seed(42)
        self.X_train = np.random.normal(0, 1, (100, 3))
        
        # Test data with some outliers
        normal_test = np.random.normal(0, 1, (15, 3))
        outliers = np.array([[5, 5, 5], [6, 6, 6], [-5, -5, -5]])  # Clear outliers
        self.X_test = np.vstack([normal_test, outliers])
        
        # Labels for test data
        self.y_test = np.hstack([np.zeros(15), np.ones(3)])
    
    def test_initialization(self):
        """Test detector initialization."""
        self.assertEqual(self.detector.model_name, "statistical_detector")
        self.assertFalse(self.detector.is_trained)
        self.assertEqual(self.detector.z_threshold, 3.0)
        self.assertEqual(self.detector.iqr_multiplier, 1.5)
        self.assertEqual(self.detector.method, "combined")
    
    def test_train(self):
        """Test training the statistical detector."""
        metrics = self.detector.train(self.X_train)
        
        self.assertTrue(self.detector.is_trained)
        self.assertIsInstance(metrics, dict)
        
        # Check statistics are computed
        self.assertIn('mean', self.detector.statistics)
        self.assertIn('std', self.detector.statistics)
        self.assertIn('q1', self.detector.statistics)
        self.assertIn('q3', self.detector.statistics)
        self.assertIn('iqr', self.detector.statistics)
        
        # Check metrics
        required_keys = ['training_samples', 'features', 'method', 'detected_anomalies']
        for key in required_keys:
            self.assertIn(key, metrics)
    
    def test_predict_zscore_method(self):
        """Test prediction using Z-score method."""
        self.detector.set_hyperparameters(method="zscore")
        self.detector.train(self.X_train)
        
        result = self.detector.predict(self.X_test)
        
        self.assertIsInstance(result, dict)
        self.assertEqual(result['method_used'], "zscore")
        self.assertIn('z_scores', result)
        
        # Should detect the clear outliers
        self.assertGreater(result['n_anomalies'], 0)
    
    def test_predict_iqr_method(self):
        """Test prediction using IQR method."""
        self.detector.set_hyperparameters(method="iqr")
        self.detector.train(self.X_train)
        
        result = self.detector.predict(self.X_test)
        
        self.assertEqual(result['method_used'], "iqr")
        self.assertGreater(result['n_anomalies'], 0)
    
    def test_predict_combined_method(self):
        """Test prediction using combined method."""
        self.detector.set_hyperparameters(method="combined")
        self.detector.train(self.X_train)
        
        result = self.detector.predict(self.X_test)
        
        self.assertEqual(result['method_used'], "combined")
        self.assertIn('feature_anomalies', result)
        
        # Should detect outliers
        predictions = np.array(result['predictions'])
        # At least some of the last 3 samples (outliers) should be detected
        self.assertGreater(np.sum(predictions[-3:]), 0)
    
    def test_set_hyperparameters_invalid_method(self):
        """Test setting invalid method."""
        with self.assertRaises(ValueError):
            self.detector.set_hyperparameters(method="invalid_method")
    
    def test_validate_input_feature_mismatch(self):
        """Test validation with feature count mismatch."""
        # Train with 3 features
        self.detector.train(self.X_train)
        
        # Test with different number of features
        wrong_features = np.random.rand(10, 5)
        self.assertFalse(self.detector.validate_input(wrong_features))


class TestOneClassSVMAnomalyDetector(unittest.TestCase):
    """Test cases for OneClassSVMAnomalyDetector."""
    
    def setUp(self):
        """Set up test fixtures."""
        self.detector = OneClassSVMAnomalyDetector()
        
        # Create synthetic data
        np.random.seed(42)
        self.X_train = np.random.normal(0, 1, (50, 2))  # Smaller dataset for SVM
        self.X_test = np.random.normal(0, 1, (10, 2))
    
    def test_initialization(self):
        """Test detector initialization."""
        self.assertEqual(self.detector.model_name, "oneclass_svm")
        self.assertFalse(self.detector.is_trained)
        self.assertEqual(self.detector.nu, 0.1)
        self.assertEqual(self.detector.kernel, "rbf")
    
    def test_train(self):
        """Test training the One-Class SVM."""
        metrics = self.detector.train(self.X_train)
        
        self.assertTrue(self.detector.is_trained)
        self.assertIsInstance(metrics, dict)
        
        # Check required metrics
        required_keys = ['training_samples', 'features', 'nu', 'kernel', 'support_vectors']
        for key in required_keys:
            self.assertIn(key, metrics)
        
        self.assertEqual(metrics['training_samples'], 50)
        self.assertEqual(metrics['features'], 2)
        self.assertGreater(metrics['support_vectors'], 0)
    
    def test_predict(self):
        """Test prediction with One-Class SVM."""
        self.detector.train(self.X_train)
        
        result = self.detector.predict(self.X_test)
        
        self.assertIsInstance(result, dict)
        
        # Check required keys
        required_keys = ['predictions', 'decision_scores', 'confidence_scores']
        for key in required_keys:
            self.assertIn(key, result)
        
        # Check shapes
        self.assertEqual(len(result['predictions']), 10)
        self.assertEqual(len(result['decision_scores']), 10)
        self.assertEqual(len(result['confidence_scores']), 10)
        
        # Predictions should be binary
        self.assertTrue(all(p in [0, 1] for p in result['predictions']))
    
    def test_set_hyperparameters(self):
        """Test hyperparameter setting."""
        self.detector.set_hyperparameters(nu=0.2, kernel="linear")
        
        self.assertEqual(self.detector.nu, 0.2)
        self.assertEqual(self.detector.kernel, "linear")


class TestAnomalyDetectionIntegration(unittest.TestCase):
    """Integration tests for anomaly detection models."""
    
    def test_model_comparison(self):
        """Test comparing different anomaly detection models."""
        # Create synthetic dataset with clear anomalies
        np.random.seed(42)
        normal_data = np.random.normal(0, 1, (80, 2))
        anomalies = np.random.normal(4, 0.5, (20, 2))
        X = np.vstack([normal_data, anomalies])
        y = np.hstack([np.zeros(80), np.ones(20)])
        
        # Test all models
        models = [
            IsolationForestAnomalyDetector("iso_forest_test"),
            StatisticalAnomalyDetector("stat_test"),
            OneClassSVMAnomalyDetector("svm_test")
        ]
        
        results = {}
        
        for model in models:
            # Train model
            train_metrics = model.train(X, y)
            
            # Make predictions
            predictions = model.predict(X)
            
            results[model.model_name] = {
                'train_metrics': train_metrics,
                'predictions': predictions
            }
            
            # Basic checks
            self.assertTrue(model.is_trained)
            self.assertGreater(predictions['n_anomalies'], 0)
            self.assertLessEqual(predictions['anomaly_rate'], 1.0)
        
        # All models should detect some anomalies
        for model_name, result in results.items():
            self.assertGreater(result['predictions']['n_anomalies'], 0, 
                             f"{model_name} should detect some anomalies")
    
    def test_model_persistence(self):
        """Test saving and loading anomaly detection models."""
        import tempfile
        import os
        
        detector = IsolationForestAnomalyDetector("test_persistence")
        
        # Train model
        X_train = np.random.normal(0, 1, (50, 3))
        detector.train(X_train)
        
        with tempfile.TemporaryDirectory() as temp_dir:
            filepath = os.path.join(temp_dir, "test_model.joblib")
            
            # Save model
            save_success = detector.save_model(filepath)
            self.assertTrue(save_success)
            
            # Create new instance and load
            new_detector = IsolationForestAnomalyDetector("loaded_model")
            load_success = new_detector.load_model(filepath)
            
            self.assertTrue(load_success)
            self.assertTrue(new_detector.is_trained)
            
            # Test predictions are consistent
            X_test = np.random.normal(0, 1, (10, 3))
            
            original_pred = detector.predict(X_test)
            loaded_pred = new_detector.predict(X_test)
            
            # Predictions should be identical
            np.testing.assert_array_equal(
                original_pred['predictions'], 
                loaded_pred['predictions']
            )


if __name__ == '__main__':
    unittest.main()