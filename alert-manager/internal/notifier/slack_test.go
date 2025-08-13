package notifier

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

func TestSlackNotifier_GetChannelType(t *testing.T) {
	config := types.SlackConfig{
		Token:    "xoxb-test-token",
		Channels: []string{"#alerts"},
	}
	
	notifier := NewSlackNotifier(config)
	assert.Equal(t, types.ChannelSlack, notifier.GetChannelType())
}

func TestSlackNotifier_createAttachment(t *testing.T) {
	config := types.SlackConfig{
		Token:    "xoxb-test-token",
		Channels: []string{"#alerts"},
	}
	
	notifier := NewSlackNotifier(config)
	
	anomaly := &models.Anomaly{
		ID:                 "anom_001",
		AnomalyType:        "memory_leak",
		Severity:           "critical",
		ConfidenceScore:    0.98,
		AffectedComponents: []string{"node1", "node2"},
		Timestamp:          time.Now(),
	}
	
	alert := &types.Alert{
		ID:        "alert_001",
		Title:     "Memory Leak Detected",
		Message:   "Critical memory leak detected in RabbitMQ nodes",
		Priority:  types.PriorityCritical,
		Status:    types.StatusPending,
		Anomaly:   anomaly,
		CreatedAt: time.Now(),
		Metadata: map[string]interface{}{
			"cluster":     "production",
			"memory_used": "85%",
		},
	}
	
	attachment := notifier.createAttachment(alert)
	
	// Verify attachment structure
	assert.Equal(t, "danger", attachment.Color)
	assert.Equal(t, alert.Title, attachment.Title)
	assert.Equal(t, alert.Message, attachment.Text)
	
	// Verify fields
	fieldMap := make(map[string]string)
	for _, field := range attachment.Fields {
		fieldMap[field.Title] = field.Value
	}
	
	assert.Equal(t, string(alert.Priority), fieldMap["Priority"])
	assert.Equal(t, string(alert.Status), fieldMap["Status"])
	assert.Equal(t, alert.ID, fieldMap["Alert ID"])
	assert.Equal(t, anomaly.AnomalyType, fieldMap["Anomaly Type"])
	assert.Equal(t, anomaly.Severity, fieldMap["Severity"])
	assert.Equal(t, "0.98", fieldMap["Confidence"])
	assert.Equal(t, "production", fieldMap["cluster"])
	assert.Equal(t, "85%", fieldMap["memory_used"])
}

func TestSlackNotifier_getPriorityColor(t *testing.T) {
	config := types.SlackConfig{}
	notifier := NewSlackNotifier(config)
	
	tests := []struct {
		priority types.AlertPriority
		expected string
	}{
		{types.PriorityCritical, "danger"},
		{types.PriorityHigh, "warning"},
		{types.PriorityMedium, "#ffc107"},
		{types.PriorityLow, "good"},
		{types.AlertPriority("unknown"), "#36a64f"},
	}
	
	for _, test := range tests {
		t.Run(string(test.priority), func(t *testing.T) {
			color := notifier.getPriorityColor(test.priority)
			assert.Equal(t, test.expected, color)
		})
	}
}

func TestSlackNotifier_createAttachment_WithoutAnomaly(t *testing.T) {
	config := types.SlackConfig{}
	notifier := NewSlackNotifier(config)
	
	alert := &types.Alert{
		ID:        "alert_002",
		Title:     "System Alert",
		Message:   "General system alert",
		Priority:  types.PriorityMedium,
		Status:    types.StatusPending,
		CreatedAt: time.Now(),
		Metadata: map[string]interface{}{
			"source": "monitoring",
		},
	}
	
	attachment := notifier.createAttachment(alert)
	
	// Should have basic fields but no anomaly-specific fields
	fieldMap := make(map[string]string)
	for _, field := range attachment.Fields {
		fieldMap[field.Title] = field.Value
	}
	
	assert.Equal(t, string(alert.Priority), fieldMap["Priority"])
	assert.Equal(t, string(alert.Status), fieldMap["Status"])
	assert.Equal(t, alert.ID, fieldMap["Alert ID"])
	assert.Equal(t, "monitoring", fieldMap["source"])
	
	// Should not have anomaly fields
	assert.Empty(t, fieldMap["Anomaly Type"])
	assert.Empty(t, fieldMap["Severity"])
	assert.Empty(t, fieldMap["Confidence"])
}

func TestSlackNotifier_createAttachment_EmptyMetadata(t *testing.T) {
	config := types.SlackConfig{}
	notifier := NewSlackNotifier(config)
	
	alert := &types.Alert{
		ID:        "alert_003",
		Title:     "Test Alert",
		Message:   "Test message",
		Priority:  types.PriorityLow,
		Status:    types.StatusPending,
		CreatedAt: time.Now(),
	}
	
	attachment := notifier.createAttachment(alert)
	
	// Should have exactly 3 basic fields
	assert.Len(t, attachment.Fields, 3)
	
	fieldTitles := make([]string, len(attachment.Fields))
	for i, field := range attachment.Fields {
		fieldTitles[i] = field.Title
	}
	
	assert.Contains(t, fieldTitles, "Priority")
	assert.Contains(t, fieldTitles, "Status")
	assert.Contains(t, fieldTitles, "Alert ID")
}