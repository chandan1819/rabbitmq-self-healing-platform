package notifier

import (
	"fmt"
	"time"

	"gopkg.in/gomail.v2"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
)

// EmailNotifier handles email notifications
type EmailNotifier struct {
	config types.EmailConfig
}

// NewEmailNotifier creates a new email notifier
func NewEmailNotifier(config types.EmailConfig) *EmailNotifier {
	return &EmailNotifier{
		config: config,
	}
}

// Send sends an email notification
func (e *EmailNotifier) Send(alert *types.Alert) (*types.NotificationResult, error) {
	result := &types.NotificationResult{
		Channel: types.ChannelEmail,
		SentAt:  time.Now(),
	}

	// Create email message
	m := gomail.NewMessage()
	m.SetHeader("From", e.config.FromAddress)
	m.SetHeader("To", e.config.ToAddresses...)
	m.SetHeader("Subject", fmt.Sprintf("[%s] %s", string(alert.Priority), alert.Title))
	
	// Format email body
	body := e.formatEmailBody(alert)
	m.SetBody("text/html", body)

	// Create dialer
	d := gomail.NewDialer(e.config.SMTPHost, e.config.SMTPPort, e.config.Username, e.config.Password)
	if e.config.UseTLS {
		d.TLSConfig = nil // Use default TLS config
	}

	// Send email
	if err := d.DialAndSend(m); err != nil {
		result.Success = false
		result.Error = err.Error()
		return result, err
	}

	result.Success = true
	result.MessageID = fmt.Sprintf("email-%s-%d", alert.ID, time.Now().Unix())
	return result, nil
}

// formatEmailBody formats the alert into an HTML email body
func (e *EmailNotifier) formatEmailBody(alert *types.Alert) string {
	priorityColor := e.getPriorityColor(alert.Priority)
	
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .header { background-color: %s; color: white; padding: 15px; border-radius: 5px; }
        .content { margin: 20px 0; }
        .metadata { background-color: #f5f5f5; padding: 10px; border-radius: 5px; margin: 10px 0; }
        .anomaly-details { border-left: 4px solid %s; padding-left: 15px; margin: 15px 0; }
        .footer { font-size: 12px; color: #666; margin-top: 30px; }
    </style>
</head>
<body>
    <div class="header">
        <h2>RabbitMQ Alert: %s</h2>
        <p>Priority: %s | Status: %s</p>
    </div>
    
    <div class="content">
        <p><strong>Message:</strong></p>
        <p>%s</p>
    </div>`, priorityColor, priorityColor, alert.Title, string(alert.Priority), string(alert.Status), alert.Message)

	// Add anomaly details if present
	if alert.Anomaly != nil {
		html += fmt.Sprintf(`
    <div class="anomaly-details">
        <h3>Anomaly Details</h3>
        <p><strong>Type:</strong> %s</p>
        <p><strong>Severity:</strong> %s</p>
        <p><strong>Confidence:</strong> %.2f</p>
        <p><strong>Affected Components:</strong> %v</p>
        <p><strong>Detected At:</strong> %s</p>
    </div>`, alert.Anomaly.AnomalyType, alert.Anomaly.Severity, alert.Anomaly.ConfidenceScore, 
			alert.Anomaly.AffectedComponents, alert.Anomaly.Timestamp.Format(time.RFC3339))
	}

	// Add metadata if present
	if len(alert.Metadata) > 0 {
		html += `<div class="metadata"><h3>Additional Information</h3>`
		for key, value := range alert.Metadata {
			html += fmt.Sprintf("<p><strong>%s:</strong> %v</p>", key, value)
		}
		html += `</div>`
	}

	html += fmt.Sprintf(`
    <div class="footer">
        <p>Alert ID: %s</p>
        <p>Generated at: %s</p>
        <p>This is an automated message from the RabbitMQ Anomaly Detection System.</p>
    </div>
</body>
</html>`, alert.ID, alert.CreatedAt.Format(time.RFC3339))

	return html
}

// getPriorityColor returns the color associated with an alert priority
func (e *EmailNotifier) getPriorityColor(priority types.AlertPriority) string {
	switch priority {
	case types.PriorityCritical:
		return "#dc3545" // Red
	case types.PriorityHigh:
		return "#fd7e14" // Orange
	case types.PriorityMedium:
		return "#ffc107" // Yellow
	case types.PriorityLow:
		return "#28a745" // Green
	default:
		return "#6c757d" // Gray
	}
}

// GetChannelType returns the notification channel type
func (e *EmailNotifier) GetChannelType() types.NotificationChannel {
	return types.ChannelEmail
}