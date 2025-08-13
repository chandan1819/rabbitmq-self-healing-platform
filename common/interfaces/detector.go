package interfaces

import (
	"context"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// AnomalyDetector defines the interface for detecting anomalies
type AnomalyDetector interface {
	// DetectAnomalies analyzes metrics and returns detected anomalies
	DetectAnomalies(ctx context.Context, metrics []models.Metric) ([]models.Anomaly, error)
	
	// TrainModel trains the anomaly detection model with historical data
	TrainModel(ctx context.Context, trainingData []models.Metric) error
	
	// GetModelHealth returns the health status of the detection model
	GetModelHealth() (bool, error)
}

// FailurePredictor defines the interface for predicting failures
type FailurePredictor interface {
	// PredictFailures analyzes current trends to predict potential failures
	PredictFailures(ctx context.Context, metrics []models.Metric) ([]models.Anomaly, error)
	
	// TrainModel trains the prediction model with historical data
	TrainModel(ctx context.Context, trainingData []models.Metric) error
	
	// GetModelHealth returns the health status of the prediction model
	GetModelHealth() (bool, error)
}