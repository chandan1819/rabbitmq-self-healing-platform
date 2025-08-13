"""
Failure prediction models for RabbitMQ metrics using time series analysis.
"""

import logging
from typing import Dict, List, Any, Optional, Union, Tuple
import numpy as np
import pandas as pd
from sklearn.preprocessing import MinMaxScaler
from sklearn.metrics import mean_squared_error, mean_absolute_error
import warnings

from .base import BaseModel

logger = logging.getLogger(__name__)

# Try to import optional dependencies
try:
    import tensorflow as tf
    from tensorflow.keras.models import Sequential
    from tensorflow.keras.layers import LSTM, Dense, Dropout
    from tensorflow.keras.optimizers import Adam
    from tensorflow.keras.callbacks import EarlyStopping
    TENSORFLOW_AVAILABLE = True
except ImportError:
    TENSORFLOW_AVAILABLE = False
    logger.warning("TensorFlow not available. LSTM models will not work.")

try:
    from statsmodels.tsa.arima.model import ARIMA
    from statsmodels.tsa.stattools import adfuller
    from statsmodels.tsa.seasonal import seasonal_decompose
    STATSMODELS_AVAILABLE = True
except ImportError:
    STATSMODELS_AVAILABLE = False
    logger.warning("Statsmodels not available. ARIMA models will not work.")


class LSTMFailurePredictionModel(BaseModel):
    """LSTM-based time series prediction model for failure prediction."""
    
    def __init__(self, model_name: str = "lstm_predictor", model_version: str = "1.0.0"):
        """Initialize LSTM failure prediction model."""
        super().__init__(model_name, model_version)
        
        if not TENSORFLOW_AVAILABLE:
            raise ImportError("TensorFlow is required for LSTM models. Install with: pip install tensorflow")
        
        # Model hyperparameters
        self.sequence_length = 60  # Number of time steps to look back
        self.prediction_horizon = 15  # Number of steps to predict ahead
        self.lstm_units = 50
        self.dropout_rate = 0.2
        self.learning_rate = 0.001
        self.epochs = 100
        self.batch_size = 32
        self.validation_split = 0.2
        
        # Model components
        self.model = None
        self.scaler = MinMaxScaler()
        self.feature_scaler = MinMaxScaler()
    
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """
        Train the LSTM model for time series prediction.
        
        Args:
            X: Time series data with shape (samples, features) or (samples, sequence_length, features)
            y: Target values (optional, will use X if not provided)
            
        Returns:
            Training metrics dictionary
        """
        try:
            logger.info(f"Training LSTM model with {len(X)} samples")
            
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # If y is not provided, use X for autoregressive prediction
            if y is None:
                y = X
            elif isinstance(y, pd.Series):
                y = y.values
            
            # Prepare sequences for LSTM
            if len(X.shape) == 2:
                # Assume X is (samples, features), need to create sequences
                X_sequences, y_sequences = self._create_sequences(X, y)
            else:
                # Assume X is already in sequence format
                X_sequences, y_sequences = X, y
            
            # Scale the data
            n_samples, n_timesteps, n_features = X_sequences.shape
            X_reshaped = X_sequences.reshape(-1, n_features)
            X_scaled = self.feature_scaler.fit_transform(X_reshaped)
            X_scaled = X_scaled.reshape(n_samples, n_timesteps, n_features)
            
            # Scale targets
            if len(y_sequences.shape) == 1:
                y_sequences = y_sequences.reshape(-1, 1)
            y_scaled = self.scaler.fit_transform(y_sequences)
            
            # Build LSTM model
            self.model = self._build_lstm_model(n_features)
            
            # Train the model
            early_stopping = EarlyStopping(
                monitor='val_loss',
                patience=10,
                restore_best_weights=True
            )
            
            history = self.model.fit(
                X_scaled, y_scaled,
                epochs=self.epochs,
                batch_size=self.batch_size,
                validation_split=self.validation_split,
                callbacks=[early_stopping],
                verbose=0
            )
            
            self.is_trained = True
            
            # Calculate training metrics
            train_predictions = self.model.predict(X_scaled, verbose=0)
            train_predictions = self.scaler.inverse_transform(train_predictions)
            y_actual = self.scaler.inverse_transform(y_scaled)
            
            # Calculate metrics
            mse = mean_squared_error(y_actual, train_predictions)
            mae = mean_absolute_error(y_actual, train_predictions)
            rmse = np.sqrt(mse)
            
            training_metrics = {
                'training_samples': len(X_sequences),
                'sequence_length': self.sequence_length,
                'prediction_horizon': self.prediction_horizon,
                'features': n_features,
                'lstm_units': self.lstm_units,
                'epochs_trained': len(history.history['loss']),
                'final_train_loss': float(history.history['loss'][-1]),
                'final_val_loss': float(history.history['val_loss'][-1]),
                'mse': float(mse),
                'mae': float(mae),
                'rmse': float(rmse),
                'model_params': int(self.model.count_params())
            }
            
            self.training_metadata = training_metrics
            logger.info(f"LSTM training completed. RMSE: {rmse:.4f}")
            
            return training_metrics
            
        except Exception as e:
            logger.error(f"Error training LSTM model: {str(e)}")
            raise
    
    def predict(self, X: Union[np.ndarray, pd.DataFrame]) -> Dict[str, Any]:
        """
        Predict future values using the trained LSTM model.
        
        Args:
            X: Input sequences for prediction
            
        Returns:
            Dictionary with predictions and metadata
        """
        if not self.is_trained:
            raise ValueError("Model must be trained before making predictions")
        
        try:
            # Convert to numpy array if needed
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            # Ensure proper shape for LSTM
            if len(X.shape) == 2:
                # If 2D, assume it's (samples, features) and create sequences
                if X.shape[0] < self.sequence_length:
                    raise ValueError(f"Need at least {self.sequence_length} samples for prediction")
                
                # Take the last sequence_length samples
                X_seq = X[-self.sequence_length:].reshape(1, self.sequence_length, -1)
            else:
                X_seq = X
            
            # Scale the input
            n_samples, n_timesteps, n_features = X_seq.shape
            X_reshaped = X_seq.reshape(-1, n_features)
            X_scaled = self.feature_scaler.transform(X_reshaped)
            X_scaled = X_scaled.reshape(n_samples, n_timesteps, n_features)
            
            # Make predictions
            predictions_scaled = self.model.predict(X_scaled, verbose=0)
            predictions = self.scaler.inverse_transform(predictions_scaled)
            
            # Calculate prediction confidence (based on model uncertainty)
            # For simplicity, use prediction variance as confidence measure
            confidence_scores = np.ones(predictions.shape[0]) * 0.8  # Placeholder
            
            result = {
                'predictions': predictions.tolist(),
                'confidence_scores': confidence_scores.tolist(),
                'prediction_horizon': self.prediction_horizon,
                'sequence_length': self.sequence_length,
                'input_shape': list(X_seq.shape),
                'prediction_metadata': {
                    'model_type': 'LSTM',
                    'features_used': n_features,
                    'prediction_steps': predictions.shape[1] if len(predictions.shape) > 1 else 1
                }
            }
            
            return result
            
        except Exception as e:
            logger.error(f"Error making LSTM predictions: {str(e)}")
            raise
    
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        try:
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            if not isinstance(X, np.ndarray):
                return False
            
            if len(X.shape) not in [2, 3]:
                return False
            
            if X.shape[0] == 0:
                return False
            
            # Check for non-finite values
            if not np.all(np.isfinite(X)):
                return False
            
            # For 2D input, check minimum length
            if len(X.shape) == 2 and X.shape[0] < self.sequence_length:
                return False
            
            return True
            
        except Exception:
            return False
    
    def _create_sequences(self, X: np.ndarray, y: np.ndarray) -> Tuple[np.ndarray, np.ndarray]:
        """Create sequences for LSTM training."""
        sequences_X = []
        sequences_y = []
        
        for i in range(len(X) - self.sequence_length - self.prediction_horizon + 1):
            # Input sequence
            seq_x = X[i:(i + self.sequence_length)]
            
            # Target sequence (next prediction_horizon steps)
            if len(y.shape) == 1:
                seq_y = y[(i + self.sequence_length):(i + self.sequence_length + self.prediction_horizon)]
            else:
                # If y is multivariate, take the first feature for prediction
                seq_y = y[(i + self.sequence_length):(i + self.sequence_length + self.prediction_horizon), 0]
            
            sequences_X.append(seq_x)
            sequences_y.append(seq_y)
        
        return np.array(sequences_X), np.array(sequences_y)
    
    def _build_lstm_model(self, n_features: int):
        """Build the LSTM model architecture."""
        model = Sequential([
            LSTM(self.lstm_units, return_sequences=True, 
                 input_shape=(self.sequence_length, n_features)),
            Dropout(self.dropout_rate),
            
            LSTM(self.lstm_units // 2, return_sequences=False),
            Dropout(self.dropout_rate),
            
            Dense(self.prediction_horizon, activation='linear')
        ])
        
        model.compile(
            optimizer=Adam(learning_rate=self.learning_rate),
            loss='mse',
            metrics=['mae']
        )
        
        return model
    
    def set_hyperparameters(self, **kwargs):
        """Set model hyperparameters."""
        for key, value in kwargs.items():
            if hasattr(self, key):
                setattr(self, key, value)
        
        # Reset training status if hyperparameters change
        if self.is_trained:
            logger.info("Hyperparameters changed. Model needs to be retrained.")
            self.is_trained = False


class ARIMAFailurePredictionModel(BaseModel):
    """ARIMA-based time series prediction model for failure prediction."""
    
    def __init__(self, model_name: str = "arima_predictor", model_version: str = "1.0.0"):
        """Initialize ARIMA failure prediction model."""
        super().__init__(model_name, model_version)
        
        if not STATSMODELS_AVAILABLE:
            raise ImportError("Statsmodels is required for ARIMA models. Install with: pip install statsmodels")
        
        # ARIMA parameters
        self.order = (1, 1, 1)  # (p, d, q) - will be auto-determined
        self.seasonal_order = (0, 0, 0, 0)  # (P, D, Q, s)
        self.prediction_horizon = 15
        self.auto_arima = True  # Whether to automatically determine order
        
        # Model components
        self.model = None
        self.fitted_model = None
        self.series_stats = {}
    
    def train(self, X: Union[np.ndarray, pd.DataFrame], y: Optional[Union[np.ndarray, pd.Series]] = None) -> Dict[str, Any]:
        """
        Train the ARIMA model.
        
        Args:
            X: Time series data (univariate)
            y: Not used for ARIMA (optional)
            
        Returns:
            Training metrics dictionary
        """
        try:
            logger.info(f"Training ARIMA model with {len(X)} samples")
            
            # Convert to pandas Series for ARIMA
            if isinstance(X, pd.DataFrame):
                if X.shape[1] > 1:
                    logger.warning("ARIMA is univariate. Using first column only.")
                series = X.iloc[:, 0]
            elif isinstance(X, np.ndarray):
                if len(X.shape) > 1 and X.shape[1] > 1:
                    logger.warning("ARIMA is univariate. Using first column only.")
                    series = pd.Series(X[:, 0])
                else:
                    series = pd.Series(X.flatten())
            else:
                series = pd.Series(X)
            
            # Store series statistics
            self.series_stats = {
                'mean': float(series.mean()),
                'std': float(series.std()),
                'min': float(series.min()),
                'max': float(series.max()),
                'length': len(series)
            }
            
            # Check stationarity
            adf_result = adfuller(series.dropna())
            is_stationary = adf_result[1] < 0.05
            
            # Auto-determine ARIMA order if requested
            if self.auto_arima:
                self.order = self._auto_arima_order(series)
            
            # Fit ARIMA model
            with warnings.catch_warnings():
                warnings.simplefilter("ignore")
                self.model = ARIMA(series, order=self.order)
                self.fitted_model = self.model.fit()
            
            self.is_trained = True
            
            # Calculate training metrics
            fitted_values = self.fitted_model.fittedvalues
            residuals = self.fitted_model.resid
            
            # In-sample predictions for evaluation
            predictions = fitted_values
            actual = series[fitted_values.index]
            
            mse = mean_squared_error(actual, predictions)
            mae = mean_absolute_error(actual, predictions)
            rmse = np.sqrt(mse)
            
            training_metrics = {
                'training_samples': len(series),
                'arima_order': self.order,
                'seasonal_order': self.seasonal_order,
                'aic': float(self.fitted_model.aic),
                'bic': float(self.fitted_model.bic),
                'log_likelihood': float(self.fitted_model.llf),
                'is_stationary': is_stationary,
                'adf_pvalue': float(adf_result[1]),
                'mse': float(mse),
                'mae': float(mae),
                'rmse': float(rmse),
                'residual_mean': float(residuals.mean()),
                'residual_std': float(residuals.std()),
                'series_stats': self.series_stats
            }
            
            self.training_metadata = training_metrics
            logger.info(f"ARIMA training completed. Order: {self.order}, AIC: {self.fitted_model.aic:.2f}")
            
            return training_metrics
            
        except Exception as e:
            logger.error(f"Error training ARIMA model: {str(e)}")
            raise
    
    def predict(self, X: Union[np.ndarray, pd.DataFrame] = None) -> Dict[str, Any]:
        """
        Predict future values using the trained ARIMA model.
        
        Args:
            X: Not used for ARIMA predictions (optional)
            
        Returns:
            Dictionary with predictions and metadata
        """
        if not self.is_trained:
            raise ValueError("Model must be trained before making predictions")
        
        try:
            # Make forecast
            forecast_result = self.fitted_model.forecast(steps=self.prediction_horizon)
            
            # Handle different statsmodels versions
            if hasattr(forecast_result, 'predicted_mean'):
                # Newer statsmodels version with forecast result object
                predictions = forecast_result.predicted_mean.values
                if hasattr(forecast_result, 'conf_int'):
                    conf_int = forecast_result.conf_int()
                    lower_bound = conf_int.iloc[:, 0].values
                    upper_bound = conf_int.iloc[:, 1].values
                else:
                    # Fallback confidence intervals
                    std_err = np.std(self.fitted_model.resid)
                    lower_bound = predictions - 1.96 * std_err
                    upper_bound = predictions + 1.96 * std_err
            else:
                # Handle array or scalar results
                if isinstance(forecast_result, (np.ndarray, list)):
                    predictions = np.array(forecast_result)
                else:
                    # Single value - expand to horizon length
                    predictions = np.full(self.prediction_horizon, forecast_result)
                
                std_err = np.std(self.fitted_model.resid)
                lower_bound = predictions - 1.96 * std_err
                upper_bound = predictions + 1.96 * std_err
            
            # Calculate confidence scores based on prediction intervals
            confidence_scores = 1.0 - (upper_bound - lower_bound) / (4 * np.std(predictions) + 1e-8)
            confidence_scores = np.clip(confidence_scores, 0.1, 1.0)
            
            result = {
                'predictions': predictions.tolist(),
                'confidence_scores': confidence_scores.tolist(),
                'lower_bound': lower_bound.tolist(),
                'upper_bound': upper_bound.tolist(),
                'prediction_horizon': self.prediction_horizon,
                'prediction_metadata': {
                    'model_type': 'ARIMA',
                    'arima_order': self.order,
                    'aic': float(self.fitted_model.aic),
                    'prediction_interval_width': float(np.mean(upper_bound - lower_bound))
                }
            }
            
            return result
            
        except Exception as e:
            logger.error(f"Error making ARIMA predictions: {str(e)}")
            raise
    
    def validate_input(self, X: Union[np.ndarray, pd.DataFrame]) -> bool:
        """Validate input data format."""
        try:
            if X is None:
                return True  # ARIMA doesn't need input for prediction
            
            if isinstance(X, pd.DataFrame):
                X = X.values
            
            if not isinstance(X, np.ndarray):
                return False
            
            if len(X) == 0:
                return False
            
            # Check for non-finite values
            if not np.all(np.isfinite(X)):
                return False
            
            # Need sufficient data for ARIMA
            if len(X) < 10:
                return False
            
            return True
            
        except Exception:
            return False
    
    def _auto_arima_order(self, series: pd.Series) -> Tuple[int, int, int]:
        """Automatically determine ARIMA order using AIC."""
        best_aic = np.inf
        best_order = (1, 1, 1)
        
        # Try different combinations of p, d, q
        for p in range(0, 3):
            for d in range(0, 2):
                for q in range(0, 3):
                    try:
                        with warnings.catch_warnings():
                            warnings.simplefilter("ignore")
                            temp_model = ARIMA(series, order=(p, d, q))
                            temp_fitted = temp_model.fit()
                            
                            if temp_fitted.aic < best_aic:
                                best_aic = temp_fitted.aic
                                best_order = (p, d, q)
                    except:
                        continue
        
        logger.info(f"Auto-selected ARIMA order: {best_order} (AIC: {best_aic:.2f})")
        return best_order
    
    def set_hyperparameters(self, order: Tuple[int, int, int] = None, 
                          seasonal_order: Tuple[int, int, int, int] = None,
                          prediction_horizon: int = None,
                          auto_arima: bool = None):
        """Set ARIMA hyperparameters."""
        if order is not None:
            self.order = order
        if seasonal_order is not None:
            self.seasonal_order = seasonal_order
        if prediction_horizon is not None:
            self.prediction_horizon = prediction_horizon
        if auto_arima is not None:
            self.auto_arima = auto_arima
        
        # Reset training status if hyperparameters change
        if self.is_trained:
            logger.info("Hyperparameters changed. Model needs to be retrained.")
            self.is_trained = False