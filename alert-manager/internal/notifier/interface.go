package notifier

import "github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"

// Notifier interface defines the contract for notification channels
type Notifier interface {
	Send(alert *types.Alert) (*types.NotificationResult, error)
	GetChannelType() types.NotificationChannel
}