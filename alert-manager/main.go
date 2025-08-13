package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/handlers"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/manager"
	"github.com/rabbitmq-anomaly-detection/alert-manager/internal/types"
)

func main() {
	// Load configuration
	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Load escalation rules
	escalationRules, err := loadEscalationRules()
	if err != nil {
		log.Fatalf("Failed to load escalation rules: %v", err)
	}

	// Create alert manager
	alertManager := manager.NewAlertManager(config, escalationRules)
	alertManager.Start()

	// Create HTTP handlers
	alertHandler := handlers.NewAlertHandler(alertManager)

	// Setup routes
	router := mux.NewRouter()
	
	// Alert management endpoints
	router.HandleFunc("/health", alertHandler.HealthCheck).Methods("GET")
	router.HandleFunc("/alerts", alertHandler.CreateAlertFromAnomaly).Methods("POST")
	router.HandleFunc("/alerts/manual", alertHandler.CreateManualAlert).Methods("POST")
	router.HandleFunc("/alerts/{id}", alertHandler.GetAlert).Methods("GET")
	router.HandleFunc("/alerts/{id}/acknowledge", alertHandler.AcknowledgeAlert).Methods("POST")
	router.HandleFunc("/alerts/{id}/resolve", alertHandler.ResolveAlert).Methods("POST")
	router.HandleFunc("/alerts/{id}/send", alertHandler.SendAlert).Methods("POST")
	
	// Recommendation endpoints
	router.HandleFunc("/recommendations", alertHandler.GenerateRecommendations).Methods("POST")
	router.HandleFunc("/recommendations/rules", alertHandler.GetRecommendationRules).Methods("GET")
	router.HandleFunc("/recommendations/rules", alertHandler.AddRecommendationRule).Methods("POST")
	router.HandleFunc("/recommendations/context", alertHandler.UpdateRecommendationContext).Methods("PUT")

	// Start HTTP server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	log.Println("Alert Manager starting on :8080")
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Alert Manager...")
	alertManager.Stop()
	log.Println("Alert Manager stopped")
}

// loadConfig loads the notification configuration from environment variables
func loadConfig() (types.NotificationConfig, error) {
	config := types.NotificationConfig{}

	// Email configuration
	if smtpHost := os.Getenv("SMTP_HOST"); smtpHost != "" {
		config.Email = types.EmailConfig{
			SMTPHost:    smtpHost,
			SMTPPort:    getEnvInt("SMTP_PORT", 587),
			Username:    os.Getenv("SMTP_USERNAME"),
			Password:    os.Getenv("SMTP_PASSWORD"),
			FromAddress: os.Getenv("SMTP_FROM_ADDRESS"),
			ToAddresses: getEnvStringSlice("SMTP_TO_ADDRESSES"),
			UseTLS:      getEnvBool("SMTP_USE_TLS", true),
		}
	}

	// Slack configuration
	if slackToken := os.Getenv("SLACK_TOKEN"); slackToken != "" {
		config.Slack = types.SlackConfig{
			Token:     slackToken,
			Channels:  getEnvStringSlice("SLACK_CHANNELS"),
			Username:  getEnvString("SLACK_USERNAME", "RabbitMQ Alert Bot"),
			IconEmoji: getEnvString("SLACK_ICON_EMOJI", ":warning:"),
		}
	}

	return config, nil
}

// loadEscalationRules loads escalation rules from configuration
func loadEscalationRules() ([]types.EscalationRule, error) {
	// Default escalation rules
	rules := []types.EscalationRule{
		{
			Priority:        types.PriorityCritical,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail, types.ChannelSlack},
			EscalationDelay: 5 * time.Minute,
			EscalationChannels: []types.NotificationChannel{types.ChannelSlack},
			MaxEscalations:  2,
		},
		{
			Priority:        types.PriorityHigh,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail},
			EscalationDelay: 10 * time.Minute,
			EscalationChannels: []types.NotificationChannel{types.ChannelSlack},
			MaxEscalations:  1,
		},
		{
			Priority:        types.PriorityMedium,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail},
			EscalationDelay: 30 * time.Minute,
			EscalationChannels: []types.NotificationChannel{},
			MaxEscalations:  0,
		},
		{
			Priority:        types.PriorityLow,
			InitialChannels: []types.NotificationChannel{types.ChannelEmail},
			EscalationDelay: 60 * time.Minute,
			EscalationChannels: []types.NotificationChannel{},
			MaxEscalations:  0,
		},
	}

	// Check for custom escalation rules from environment
	if rulesJSON := os.Getenv("ESCALATION_RULES"); rulesJSON != "" {
		var customRules []types.EscalationRule
		if err := json.Unmarshal([]byte(rulesJSON), &customRules); err != nil {
			log.Printf("Warning: Failed to parse custom escalation rules: %v", err)
			return rules, nil
		}
		return customRules, nil
	}

	return rules, nil
}

// Helper functions for environment variable parsing

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvStringSlice(key string) []string {
	value := os.Getenv(key)
	if value == "" {
		return []string{}
	}
	
	var slice []string
	if err := json.Unmarshal([]byte(value), &slice); err != nil {
		// Fallback to comma-separated values
		return strings.Split(value, ",")
	}
	
	return slice
}