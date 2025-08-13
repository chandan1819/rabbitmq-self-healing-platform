package notifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

func TestEmailNotifier_GetChannelType(t *testing.T) {
	config := types.EmailConfig{
		SMTPHost:    "smtp.example.com",
		SMTPPort:    587,
		FromAddress: "alerts@example.com",
		ToAddresses: []string{"admin@example.com"},
	}
	
	notifier := NewEmailNotifier(config)
	assert.Equal(t, types.ChannelEmail, notifier.GetChannelType())
}

func TestEmailNotifier_formatEmailBody(t *testing.T) {
	config := types.EmailConfig{
		SMTPHost:    "smtp.example.com",
		SMTPPort:    587,
		FromAddress: "alerts@example.com",
		ToAddresses: []string{"admin@example.com"},
	}
	
	notifier := NewEmailNotifier(config)
	
	anomaly := &models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1", "node1"},
		Timestamp:          time.Now(),
	}
	
	alert := &types.Alert{
		ID:        "alert_001",
		Title:     "Queue Depth Spike Detected",
		Message:   "Queue depth has exceeded normal thresholds",
		Priority:  types.PriorityHigh,
		Status:    types.StatusPending,
		Anomaly:   anomaly,
		CreatedAt: time.Now(),
		Metadata: map[string]interface{}{
			"cluster": "production",
			"region":  "us-east-1",
		},
	}
	
	body := notifier.formatEmailBody(alert)
	
	// Verify HTML structure and content
	assert.Contains(t, body, "<!DOCTYPE html>")
	assert.Contains(t, body, alert.Title)
	assert.Contains(t, body, alert.Message)
	assert.Contains(t, body, string(alert.Priority))
	assert.Contains(t, body, anomaly.AnomalyType)
	assert.Contains(t, body, "0.95")
	assert.Contains(t, body, "production")
	assert.Contains(t, body, alert.ID)
}

func TestEmailNotifier_getPriorityColor(t *testing.T) {
	config := types.EmailConfig{}
	notifier := NewEmailNotifier(config)
	
	tests := []struct {
		priority types.AlertPriority
		expected string
	}{
		{types.PriorityCritical, "#dc3545"},
		{types.PriorityHigh, "#fd7e14"},
		{types.PriorityMedium, "#ffc107"},
		{types.PriorityLow, "#28a745"},
		{types.AlertPriority("unknown"), "#6c757d"},
	}
	
	for _, test := range tests {
		t.Run(string(test.priority), func(t *testing.T) {
			color := notifier.getPriorityColor(test.priority)
			assert.Equal(t, test.expected, color)
		})
	}
}

func TestEmailNotifier_formatEmailBody_WithoutAnomaly(t *testing.T) {
	config := types.EmailConfig{}
	notifier := NewEmailNotifier(config)
	
	alert := &types.Alert{
		ID:        "alert_002",
		Title:     "System Alert",
		Message:   "General system alert",
		Priority:  types.PriorityMedium,
		Status:    types.StatusPending,
		CreatedAt: time.Now(),
	}
	
	body := notifier.formatEmailBody(alert)
	
	assert.Contains(t, body, alert.Title)
	assert.Contains(t, body, alert.Message)
	assert.NotContains(t, body, "Anomaly Details")
}

func TestEmailNotifier_formatEmailBody_WithMetadata(t *testing.T) {
	config := types.EmailConfig{}
	notifier := NewEmailNotifier(config)
	
	alert := &types.Alert{
		ID:        "alert_003",
		Title:     "Test Alert",
		Message:   "Test message",
		Priority:  types.PriorityLow,
		Status:    types.StatusPending,
		CreatedAt: time.Now(),
		Metadata: map[string]interface{}{
			"environment": "staging",
			"version":     "1.2.3",
			"count":       42,
		},
	}
	
	body := notifier.formatEmailBody(alert)
	
	assert.Contains(t, body, "Additional Information")
	assert.Contains(t, body, "environment")
	assert.Contains(t, body, "staging")
	assert.Contains(t, body, "version")
	assert.Contains(t, body, "1.2.3")
	assert.Contains(t, body, "count")
	assert.Contains(t, body, "42")
}