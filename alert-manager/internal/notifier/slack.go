package notifier

import (
	"fmt"
	"time"

	"github.com/slack-go/slack"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
)

// SlackNotifier handles Slack notifications
type SlackNotifier struct {
	client *slack.Client
	config types.SlackConfig
}

// NewSlackNotifier creates a new Slack notifier
func NewSlackNotifier(config types.SlackConfig) *SlackNotifier {
	client := slack.New(config.Token)
	return &SlackNotifier{
		client: client,
		config: config,
	}
}

// Send sends a Slack notification
func (s *SlackNotifier) Send(alert *types.Alert) (*types.NotificationResult, error) {
	result := &types.NotificationResult{
		Channel: types.ChannelSlack,
		SentAt:  time.Now(),
	}

	// Create message attachment
	attachment := s.createAttachment(alert)
	
	// Send to all configured channels
	var lastError error
	messagesSent := 0
	
	for _, channel := range s.config.Channels {
		msgOptions := []slack.MsgOption{
			slack.MsgOptionText(fmt.Sprintf("🚨 *%s*", alert.Title), false),
			slack.MsgOptionAttachments(attachment),
		}
		
		if s.config.Username != "" {
			msgOptions = append(msgOptions, slack.MsgOptionUsername(s.config.Username))
		}
		
		if s.config.IconEmoji != "" {
			msgOptions = append(msgOptions, slack.MsgOptionIconEmoji(s.config.IconEmoji))
		}

		channelID, timestamp, err := s.client.PostMessage(channel, msgOptions...)
		if err != nil {
			lastError = err
			continue
		}
		
		messagesSent++
		result.MessageID = fmt.Sprintf("%s:%s", channelID, timestamp)
	}

	if messagesSent == 0 {
		result.Success = false
		result.Error = fmt.Sprintf("Failed to send to any channel: %v", lastError)
		return result, lastError
	}

	result.Success = true
	return result, nil
}

// createAttachment creates a Slack message attachment for the alert
func (s *SlackNotifier) createAttachment(alert *types.Alert) slack.Attachment {
	color := s.getPriorityColor(alert.Priority)
	
	attachment := slack.Attachment{
		Color:     color,
		Title:     alert.Title,
		Text:      alert.Message,
		Timestamp: slack.JSONTime(alert.CreatedAt.Unix()),
		Fields: []slack.AttachmentField{
			{
				Title: "Priority",
				Value: string(alert.Priority),
				Short: true,
			},
			{
				Title: "Status",
				Value: string(alert.Status),
				Short: true,
			},
			{
				Title: "Alert ID",
				Value: alert.ID,
				Short: true,
			},
		},
	}

	// Add anomaly details if present
	if alert.Anomaly != nil {
		attachment.Fields = append(attachment.Fields,
			slack.AttachmentField{
				Title: "Anomaly Type",
				Value: alert.Anomaly.AnomalyType,
				Short: true,
			},
			slack.AttachmentField{
				Title: "Severity",
				Value: alert.Anomaly.Severity,
				Short: true,
			},
			slack.AttachmentField{
				Title: "Confidence",
				Value: fmt.Sprintf("%.2f", alert.Anomaly.ConfidenceScore),
				Short: true,
			},
		)

		if len(alert.Anomaly.AffectedComponents) > 0 {
			attachment.Fields = append(attachment.Fields,
				slack.AttachmentField{
					Title: "Affected Components",
					Value: fmt.Sprintf("%v", alert.Anomaly.AffectedComponents),
					Short: false,
				},
			)
		}
	}

	// Add metadata fields
	for key, value := range alert.Metadata {
		attachment.Fields = append(attachment.Fields,
			slack.AttachmentField{
				Title: key,
				Value: fmt.Sprintf("%v", value),
				Short: true,
			},
		)
	}

	return attachment
}

// getPriorityColor returns the color associated with an alert priority for Slack
func (s *SlackNotifier) getPriorityColor(priority types.AlertPriority) string {
	switch priority {
	case types.PriorityCritical:
		return "danger" // Red
	case types.PriorityHigh:
		return "warning" // Orange
	case types.PriorityMedium:
		return "#ffc107" // Yellow
	case types.PriorityLow:
		return "good" // Green
	default:
		return "#36a64f" // Default green
	}
}

// GetChannelType returns the notification channel type
func (s *SlackNotifier) GetChannelType() types.NotificationChannel {
	return types.ChannelSlack
}