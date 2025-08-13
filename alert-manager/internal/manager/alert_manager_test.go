package manager

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

func TestAlertManager_CreateAlert(t *testing.T) {
	config := types.NotificationConfig{
		Email: types.EmailConfig{
			SMTPHost:    "smtp.example.com",
			SMTPPort:    587,
			FromAddress: "alerts@example.com",
			ToAddresses: []string{"admin@example.com"},
		},
	}
	
	escalationRules := []types.EscalationRule{
		{
			Priority:        types.PriorityHigh,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail},
			EscalationDelay: 5 * time.Minute,
		},
	}
	
	am := NewAlertManager(config, escalationRules)
	
	anomaly := &models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1"},
		Timestamp:          time.Now(),
		Context: map[string]interface{}{
			"queue_name": "orders.processing",
		},
	}
	
	alert, err := am.CreateAlert(anomaly)
	require.NoError(t, err)
	require.NotNil(t, alert)
	
	assert.NotEmpty(t, alert.ID)
	assert.Equal(t, types.PriorityHigh, alert.Priority)
	assert.Equal(t, types.StatusPending, alert.Status)
	assert.Equal(t, anomaly, alert.Anomaly)
	assert.Contains(t, alert.Channels, types.ChannelEmail)
	assert.Equal(t, "orders.processing", alert.Metadata["queue_name"])
	assert.Equal(t, anomaly.ID, alert.Metadata["anomaly_id"])
}

func TestAlertManager_determinePriority(t *testing.T) {
	am := &AlertManager{}
	
	tests := []struct {
		severity string
		expected types.AlertPriority
	}{
		{"critical", types.PriorityCritical},
		{"high", types.PriorityHigh},
		{"medium", types.PriorityMedium},
		{"low", types.PriorityLow},
		{"unknown", types.PriorityMedium},
	}
	
	for _, test := range tests {
		t.Run(test.severity, func(t *testing.T) {
			anomaly := &models.Anomaly{Severity: test.severity}
			priority := am.determinePriority(anomaly)
			assert.Equal(t, test.expected, priority)
		})
	}
}

func TestAlertManager_generateAlertTitle(t *testing.T) {
	am := &AlertManager{}
	
	anomaly := &models.Anomaly{
		AnomalyType: "memory_leak",
	}
	
	title := am.generateAlertTitle(anomaly)
	expected := "RabbitMQ Anomaly Detected: memory_leak"
	assert.Equal(t, expected, title)
}

func TestAlertManager_generateAlertMessage(t *testing.T) {
	am := &AlertManager{}
	
	timestamp := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	anomaly := &models.Anomaly{
		AnomalyType:        "queue_depth_spike",
		Severity:           "high",
		ConfidenceScore:    0.95,
		AffectedComponents: []string{"queue1", "node1"},
		Timestamp:          timestamp,
	}
	
	message := am.generateAlertMessage(anomaly)
	
	assert.Contains(t, message, "queue_depth_spike")
	assert.Contains(t, message, "high")
	assert.Contains(t, message, "0.95")
	assert.Contains(t, message, "[queue1 node1]")
	assert.Contains(t, message, "2024-01-15T10:30:00Z")
}

func TestAlertManager_getChannelsForPriority(t *testing.T) {
	config := types.NotificationConfig{
		Email: types.EmailConfig{SMTPHost: "smtp.example.com"},
		Slack: types.SlackConfig{Token: "xoxb-token"},
	}
	
	escalationRules := []types.EscalationRule{
		{
			Priority:        types.PriorityCritical,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail, types.ChannelSlack},
		},
		{
			Priority:        types.PriorityHigh,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail},
		},
	}
	
	am := NewAlertManager(config, escalationRules)
	
	// Test with escalation rule
	channels := am.getChannelsForPriority(types.PriorityCritical)
	assert.Len(t, channels, 2)
	assert.Contains(t, channels, types.ChannelEmail)
	assert.Contains(t, channels, types.ChannelSlack)
	
	// Test with escalation rule
	channels = am.getChannelsForPriority(types.PriorityHigh)
	assert.Len(t, channels, 1)
	assert.Contains(t, channels, types.ChannelEmail)
	
	// Test without escalation rule (should use defaults)
	channels = am.getChannelsForPriority(types.PriorityMedium)
	assert.Len(t, channels, 2) // Both email and slack are configured
}

func TestAlertManager_shouldEscalate(t *testing.T) {
	escalationRules := []types.EscalationRule{
		{
			Priority:        types.PriorityHigh,
			EscalationDelay: 5 * time.Minute,
		},
	}
	
	am := &AlertManager{escalationRules: escalationRules}
	
	// Alert that should not escalate (too recent)
	recentAlert := &types.Alert{
		Priority:  types.PriorityHigh,
		Status:    types.StatusSent,
		CreatedAt: time.Now().Add(-2 * time.Minute),
	}
	assert.False(t, am.shouldEscalate(recentAlert))
	
	// Alert that should escalate (old enough)
	oldAlert := &types.Alert{
		Priority:  types.PriorityHigh,
		Status:    types.StatusSent,
		CreatedAt: time.Now().Add(-10 * time.Minute),
	}
	assert.True(t, am.shouldEscalate(oldAlert))
	
	// Acknowledged alert should not escalate
	acknowledgedAlert := &types.Alert{
		Priority:  types.PriorityHigh,
		Status:    types.StatusAcknowledged,
		CreatedAt: time.Now().Add(-10 * time.Minute),
	}
	assert.False(t, am.shouldEscalate(acknowledgedAlert))
	
	// Resolved alert should not escalate
	resolvedAlert := &types.Alert{
		Priority:  types.PriorityHigh,
		Status:    types.StatusResolved,
		CreatedAt: time.Now().Add(-10 * time.Minute),
	}
	assert.False(t, am.shouldEscalate(resolvedAlert))
}

func TestAlertManager_extractMetadata(t *testing.T) {
	am := &AlertManager{}
	
	timestamp := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	anomaly := &models.Anomaly{
		ID:        "anom_001",
		Timestamp: timestamp,
		Context: map[string]interface{}{
			"cluster": "production",
			"region":  "us-east-1",
		},
	}
	
	metadata := am.extractMetadata(anomaly)
	
	assert.Equal(t, "anom_001", metadata["anomaly_id"])
	assert.Equal(t, timestamp, metadata["detection_time"])
	assert.Equal(t, "production", metadata["cluster"])
	assert.Equal(t, "us-east-1", metadata["region"])
}

func TestAlertManager_hasSuccessfulResult(t *testing.T) {
	am := &AlertManager{}
	
	// All failed results
	failedResults := []types.NotificationResult{
		{Success: false, Error: "error1"},
		{Success: false, Error: "error2"},
	}
	assert.False(t, am.hasSuccessfulResult(failedResults))
	
	// Mixed results
	mixedResults := []types.NotificationResult{
		{Success: false, Error: "error1"},
		{Success: true},
	}
	assert.True(t, am.hasSuccessfulResult(mixedResults))
	
	// All successful results
	successResults := []types.NotificationResult{
		{Success: true},
		{Success: true},
	}
	assert.True(t, am.hasSuccessfulResult(successResults))
	
	// Empty results
	assert.False(t, am.hasSuccessfulResult([]types.NotificationResult{}))
}

func TestAlertManager_containsChannel(t *testing.T) {
	am := &AlertManager{}
	
	channels := []types.NotificationChannel{
		types.ChannelEmail,
		types.ChannelSlack,
	}
	
	assert.True(t, am.containsChannel(channels, types.ChannelEmail))
	assert.True(t, am.containsChannel(channels, types.ChannelSlack))
	assert.False(t, am.containsChannel(channels, types.NotificationChannel("webhook")))
	assert.False(t, am.containsChannel([]types.NotificationChannel{}, types.ChannelEmail))
}

func TestAlertManager_AcknowledgeAlert(t *testing.T) {
	am := NewAlertManager(types.NotificationConfig{}, []types.EscalationRule{})
	
	// Create a test alert
	alert := &types.Alert{
		ID:        "alert_001",
		Status:    types.StatusSent,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	am.alerts["alert_001"] = alert
	
	// Acknowledge the alert
	err := am.AcknowledgeAlert("alert_001")
	require.NoError(t, err)
	
	// Verify status changed
	updatedAlert, err := am.GetAlert("alert_001")
	require.NoError(t, err)
	assert.Equal(t, types.StatusAcknowledged, updatedAlert.Status)
	assert.True(t, updatedAlert.UpdatedAt.After(alert.UpdatedAt))
}

func TestAlertManager_ResolveAlert(t *testing.T) {
	am := NewAlertManager(types.NotificationConfig{}, []types.EscalationRule{})
	
	// Create a test alert
	alert := &types.Alert{
		ID:        "alert_001",
		Status:    types.StatusSent,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	am.alerts["alert_001"] = alert
	
	// Resolve the alert
	err := am.ResolveAlert("alert_001")
	require.NoError(t, err)
	
	// Verify status changed
	updatedAlert, err := am.GetAlert("alert_001")
	require.NoError(t, err)
	assert.Equal(t, types.StatusResolved, updatedAlert.Status)
	assert.True(t, updatedAlert.UpdatedAt.After(alert.UpdatedAt))
}

func TestAlertManager_GetAlert_NotFound(t *testing.T) {
	am := NewAlertManager(types.NotificationConfig{}, []types.EscalationRule{})
	
	_, err := am.GetAlert("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}