package manager

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/notifier"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/recommendation"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
	"github.com/rabbitmq-anomaly-detection/common/models"
)

// AlertManager manages alerts, notifications, and escalations
type AlertManager struct {
	notifiers           map[types.NotificationChannel]notifier.Notifier
	escalationRules     []types.EscalationRule
	alerts              map[string]*types.Alert
	alertsMutex         sync.RWMutex
	config              types.NotificationConfig
	recommendationEngine *recommendation.RecommendationEngine
	stopChan            chan struct{}
	wg                  sync.WaitGroup
}

// NewAlertManager creates a new alert manager
func NewAlertManager(config types.NotificationConfig, escalationRules []types.EscalationRule) *AlertManager {
	am := &AlertManager{
		notifiers:       make(map[types.NotificationChannel]notifier.Notifier),
		escalationRules: escalationRules,
		alerts:          make(map[string]*types.Alert),
		config:          config,
		stopChan:        make(chan struct{}),
	}

	// Initialize notifiers
	am.initializeNotifiers()

	// Initialize recommendation engine
	am.initializeRecommendationEngine()

	return am
}

// initializeNotifiers sets up notification channels
func (am *AlertManager) initializeNotifiers() {
	// Initialize email notifier
	if am.config.Email.SMTPHost != "" {
		emailNotifier := notifier.NewEmailNotifier(am.config.Email)
		am.notifiers[types.ChannelEmail] = emailNotifier
	}

	// Initialize Slack notifier
	if am.config.Slack.Token != "" {
		slackNotifier := notifier.NewSlackNotifier(am.config.Slack)
		am.notifiers[types.ChannelSlack] = slackNotifier
	}
}

// Start starts the alert manager background processes
func (am *AlertManager) Start() {
	am.wg.Add(1)
	go am.processAlerts()
}

// Stop stops the alert manager
func (am *AlertManager) Stop() {
	close(am.stopChan)
	am.wg.Wait()
}

// CreateAlert creates a new alert from an anomaly
func (am *AlertManager) CreateAlert(anomaly *models.Anomaly) (*types.Alert, error) {
	priority := am.determinePriority(anomaly)
	channels := am.getChannelsForPriority(priority)

	alert := &types.Alert{
		ID:         fmt.Sprintf("alert_%s_%d", anomaly.ID, time.Now().Unix()),
		Title:      am.generateAlertTitle(anomaly),
		Message:    am.generateAlertMessage(anomaly),
		Priority:   priority,
		Status:     types.StatusPending,
		Anomaly:    anomaly,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Channels:   channels,
		Metadata:   am.extractMetadata(anomaly),
		RetryCount: 0,
		MaxRetries: 3,
	}

	am.alertsMutex.Lock()
	am.alerts[alert.ID] = alert
	am.alertsMutex.Unlock()

	log.Printf("Created alert %s for anomaly %s with priority %s", alert.ID, anomaly.ID, priority)
	return alert, nil
}

// SendAlert sends an alert through configured channels
func (am *AlertManager) SendAlert(alertID string) error {
	am.alertsMutex.RLock()
	alert, exists := am.alerts[alertID]
	am.alertsMutex.RUnlock()

	if !exists {
		return fmt.Errorf("alert %s not found", alertID)
	}

	results := make([]types.NotificationResult, 0)
	var lastError error

	// Send through all configured channels
	for _, channel := range alert.Channels {
		notifierInstance, exists := am.notifiers[channel]
		if !exists {
			log.Printf("Notifier for channel %s not configured", channel)
			continue
		}

		result, err := notifierInstance.Send(alert)
		if err != nil {
			log.Printf("Failed to send alert %s via %s: %v", alertID, channel, err)
			lastError = err
			result.Success = false
			result.Error = err.Error()
		}

		results = append(results, *result)
	}

	// Update alert status based on results
	am.updateAlertStatus(alert, results)

	if lastError != nil && !am.hasSuccessfulResult(results) {
		return fmt.Errorf("failed to send alert via any channel: %v", lastError)
	}

	return nil
}

// processAlerts runs the background alert processing loop
func (am *AlertManager) processAlerts() {
	defer am.wg.Done()
	
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-am.stopChan:
			return
		case <-ticker.C:
			am.processRetries()
			am.processEscalations()
		}
	}
}

// processRetries handles retry logic for failed alerts
func (am *AlertManager) processRetries() {
	am.alertsMutex.RLock()
	alertsToRetry := make([]*types.Alert, 0)
	
	for _, alert := range am.alerts {
		if alert.Status == types.StatusFailed && 
		   alert.RetryCount < alert.MaxRetries &&
		   alert.NextRetryAt != nil &&
		   time.Now().After(*alert.NextRetryAt) {
			alertsToRetry = append(alertsToRetry, alert)
		}
	}
	am.alertsMutex.RUnlock()

	for _, alert := range alertsToRetry {
		log.Printf("Retrying alert %s (attempt %d/%d)", alert.ID, alert.RetryCount+1, alert.MaxRetries)
		if err := am.SendAlert(alert.ID); err != nil {
			log.Printf("Retry failed for alert %s: %v", alert.ID, err)
		}
	}
}

// processEscalations handles alert escalation logic
func (am *AlertManager) processEscalations() {
	am.alertsMutex.RLock()
	alertsToEscalate := make([]*types.Alert, 0)
	
	for _, alert := range am.alerts {
		if am.shouldEscalate(alert) {
			alertsToEscalate = append(alertsToEscalate, alert)
		}
	}
	am.alertsMutex.RUnlock()

	for _, alert := range alertsToEscalate {
		am.escalateAlert(alert)
	}
}

// shouldEscalate determines if an alert should be escalated
func (am *AlertManager) shouldEscalate(alert *types.Alert) bool {
	if alert.Status == types.StatusAcknowledged || alert.Status == types.StatusResolved {
		return false
	}

	rule := am.getEscalationRule(alert.Priority)
	if rule == nil {
		return false
	}

	timeSinceCreated := time.Since(alert.CreatedAt)
	return timeSinceCreated > rule.EscalationDelay
}

// escalateAlert escalates an alert to higher priority channels
func (am *AlertManager) escalateAlert(alert *types.Alert) {
	rule := am.getEscalationRule(alert.Priority)
	if rule == nil {
		return
	}

	log.Printf("Escalating alert %s", alert.ID)
	
	// Add escalation channels
	for _, channel := range rule.EscalationChannels {
		if !am.containsChannel(alert.Channels, channel) {
			alert.Channels = append(alert.Channels, channel)
		}
	}

	// Update alert metadata
	if alert.Metadata == nil {
		alert.Metadata = make(map[string]interface{})
	}
	alert.Metadata["escalated"] = true
	alert.Metadata["escalated_at"] = time.Now()
	alert.UpdatedAt = time.Now()

	// Send through new channels
	am.SendAlert(alert.ID)
}

// Helper methods

func (am *AlertManager) determinePriority(anomaly *models.Anomaly) types.AlertPriority {
	switch anomaly.Severity {
	case "critical":
		return types.PriorityCritical
	case "high":
		return types.PriorityHigh
	case "medium":
		return types.PriorityMedium
	case "low":
		return types.PriorityLow
	default:
		return types.PriorityMedium
	}
}

func (am *AlertManager) getChannelsForPriority(priority types.AlertPriority) []types.NotificationChannel {
	rule := am.getEscalationRule(priority)
	if rule != nil {
		return rule.InitialChannels
	}
	
	// Default channels
	channels := make([]types.NotificationChannel, 0)
	if _, exists := am.notifiers[types.ChannelEmail]; exists {
		channels = append(channels, types.ChannelEmail)
	}
	if _, exists := am.notifiers[types.ChannelSlack]; exists {
		channels = append(channels, types.ChannelSlack)
	}
	
	return channels
}

func (am *AlertManager) getEscalationRule(priority types.AlertPriority) *types.EscalationRule {
	for _, rule := range am.escalationRules {
		if rule.Priority == priority {
			return &rule
		}
	}
	return nil
}

func (am *AlertManager) generateAlertTitle(anomaly *models.Anomaly) string {
	return fmt.Sprintf("RabbitMQ Anomaly Detected: %s", anomaly.AnomalyType)
}

func (am *AlertManager) generateAlertMessage(anomaly *models.Anomaly) string {
	return fmt.Sprintf(
		"An anomaly has been detected in your RabbitMQ cluster.\n\n"+
			"Type: %s\n"+
			"Severity: %s\n"+
			"Confidence: %.2f\n"+
			"Affected Components: %v\n"+
			"Detected at: %s\n\n"+
			"Please investigate and take appropriate action.",
		anomaly.AnomalyType,
		anomaly.Severity,
		anomaly.ConfidenceScore,
		anomaly.AffectedComponents,
		anomaly.Timestamp.Format(time.RFC3339),
	)
}

func (am *AlertManager) extractMetadata(anomaly *models.Anomaly) map[string]interface{} {
	metadata := make(map[string]interface{})
	metadata["anomaly_id"] = anomaly.ID
	metadata["detection_time"] = anomaly.Timestamp
	
	if anomaly.Context != nil {
		for key, value := range anomaly.Context {
			metadata[key] = value
		}
	}
	
	return metadata
}

func (am *AlertManager) updateAlertStatus(alert *types.Alert, results []types.NotificationResult) {
	am.alertsMutex.Lock()
	defer am.alertsMutex.Unlock()

	hasSuccess := am.hasSuccessfulResult(results)
	
	if hasSuccess {
		alert.Status = types.StatusSent
		alert.RetryCount = 0
		alert.NextRetryAt = nil
	} else {
		alert.Status = types.StatusFailed
		alert.RetryCount++
		
		if alert.RetryCount < alert.MaxRetries {
			// Calculate next retry time with exponential backoff
			backoffDuration := time.Duration(alert.RetryCount*alert.RetryCount) * time.Minute
			nextRetry := time.Now().Add(backoffDuration)
			alert.NextRetryAt = &nextRetry
		}
	}
	
	alert.UpdatedAt = time.Now()
}

func (am *AlertManager) hasSuccessfulResult(results []types.NotificationResult) bool {
	for _, result := range results {
		if result.Success {
			return true
		}
	}
	return false
}

func (am *AlertManager) containsChannel(channels []types.NotificationChannel, channel types.NotificationChannel) bool {
	for _, c := range channels {
		if c == channel {
			return true
		}
	}
	return false
}

// GetAlert retrieves an alert by ID
func (am *AlertManager) GetAlert(alertID string) (*types.Alert, error) {
	am.alertsMutex.RLock()
	defer am.alertsMutex.RUnlock()
	
	alert, exists := am.alerts[alertID]
	if !exists {
		return nil, fmt.Errorf("alert %s not found", alertID)
	}
	
	return alert, nil
}

// AcknowledgeAlert marks an alert as acknowledged
func (am *AlertManager) AcknowledgeAlert(alertID string) error {
	am.alertsMutex.Lock()
	defer am.alertsMutex.Unlock()
	
	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert %s not found", alertID)
	}
	
	alert.Status = types.StatusAcknowledged
	alert.UpdatedAt = time.Now()
	
	log.Printf("Alert %s acknowledged", alertID)
	return nil
}

// ResolveAlert marks an alert as resolved
func (am *AlertManager) ResolveAlert(alertID string) error {
	am.alertsMutex.Lock()
	defer am.alertsMutex.Unlock()
	
	alert, exists := am.alerts[alertID]
	if !exists {
		return fmt.Errorf("alert %s not found", alertID)
	}
	
	alert.Status = types.StatusResolved
	alert.UpdatedAt = time.Now()
	
	log.Printf("Alert %s resolved", alertID)
	return nil
}

// initializeRecommendationEngine sets up the recommendation engine
func (am *AlertManager) initializeRecommendationEngine() {
	rules := recommendation.GetDefaultRules()
	context := recommendation.RecommendationContext{
		ClusterInfo: recommendation.ClusterInfo{
			NodeCount:   3, // Default values - should be updated from actual cluster
			TotalMemory: 8192,
			Version:     "3.8.0",
		},
		CurrentLoad: make(map[string]interface{}),
	}
	
	am.recommendationEngine = recommendation.NewRecommendationEngine(rules, context)
}

// GenerateRecommendations generates recommendations for an anomaly
func (am *AlertManager) GenerateRecommendations(anomaly *models.Anomaly) ([]*recommendation.Recommendation, error) {
	if am.recommendationEngine == nil {
		return nil, fmt.Errorf("recommendation engine not initialized")
	}
	
	return am.recommendationEngine.GenerateRecommendations(anomaly)
}

// UpdateRecommendationContext updates the recommendation engine context
func (am *AlertManager) UpdateRecommendationContext(context recommendation.RecommendationContext) {
	if am.recommendationEngine != nil {
		am.recommendationEngine.UpdateContext(context)
	}
}

// GetRecommendationRules returns the current recommendation rules
func (am *AlertManager) GetRecommendationRules() []recommendation.RecommendationRule {
	if am.recommendationEngine == nil {
		return []recommendation.RecommendationRule{}
	}
	
	return am.recommendationEngine.GetRules()
}

// AddRecommendationRule adds a new recommendation rule
func (am *AlertManager) AddRecommendationRule(rule recommendation.RecommendationRule) {
	if am.recommendationEngine != nil {
		am.recommendationEngine.AddRule(rule)
	}
}