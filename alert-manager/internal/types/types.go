package types

import (
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
)

// AlertPriority represents the priority level of an alert
type AlertPriority string

const (
	PriorityLow      AlertPriority = "low"
	PriorityMedium   AlertPriority = "medium"
	PriorityHigh     AlertPriority = "high"
	PriorityCritical AlertPriority = "critical"
)

// AlertStatus represents the current status of an alert
type AlertStatus string

const (
	StatusPending    AlertStatus = "pending"
	StatusSent       AlertStatus = "sent"
	StatusAcknowledged AlertStatus = "acknowledged"
	StatusResolved   AlertStatus = "resolved"
	StatusFailed     AlertStatus = "failed"
)

// NotificationChannel represents different notification channels
type NotificationChannel string

const (
	ChannelEmail NotificationChannel = "email"
	ChannelSlack NotificationChannel = "slack"
)

// Alert represents an alert to be sent
type Alert struct {
	ID          string                 `json:"id"`
	Title       string                 `json:"title"`
	Message     string                 `json:"message"`
	Priority    AlertPriority          `json:"priority"`
	Status      AlertStatus            `json:"status"`
	Anomaly     *models.Anomaly        `json:"anomaly,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Channels    []NotificationChannel  `json:"channels"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetries  int                    `json:"max_retries"`
	NextRetryAt *time.Time             `json:"next_retry_at,omitempty"`
}

// NotificationConfig holds configuration for notification channels
type NotificationConfig struct {
	Email EmailConfig `json:"email"`
	Slack SlackConfig `json:"slack"`
}

// EmailConfig holds email notification configuration
type EmailConfig struct {
	SMTPHost     string   `json:"smtp_host"`
	SMTPPort     int      `json:"smtp_port"`
	Username     string   `json:"username"`
	Password     string   `json:"password"`
	FromAddress  string   `json:"from_address"`
	ToAddresses  []string `json:"to_addresses"`
	UseTLS       bool     `json:"use_tls"`
}

// SlackConfig holds Slack notification configuration
type SlackConfig struct {
	Token     string   `json:"token"`
	Channels  []string `json:"channels"`
	Username  string   `json:"username"`
	IconEmoji string   `json:"icon_emoji"`
}

// EscalationRule defines when and how to escalate alerts
type EscalationRule struct {
	Priority        AlertPriority         `json:"priority"`
	InitialChannels []NotificationChannel `json:"initial_channels"`
	EscalationDelay time.Duration         `json:"escalation_delay"`
	EscalationChannels []NotificationChannel `json:"escalation_channels"`
	MaxEscalations  int                   `json:"max_escalations"`
}

// NotificationResult represents the result of sending a notification
type NotificationResult struct {
	Channel   NotificationChannel `json:"channel"`
	Success   bool                `json:"success"`
	Error     string              `json:"error,omitempty"`
	SentAt    time.Time           `json:"sent_at"`
	MessageID string              `json:"message_id,omitempty"`
}