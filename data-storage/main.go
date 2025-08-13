package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rabbitmq-anomaly-detection/data-storage/internal/influxdb"
	"github.com/rabbitmq-anomaly-detection/data-storage/internal/ingestion"
)

func main() {
	// Load configuration from environment variables
	config := influxdb.Config{
		URL:    getEnv("INFLUXDB_URL", "http://localhost:8086"),
		Token:  getEnv("INFLUXDB_TOKEN", ""),
		Org:    getEnv("INFLUXDB_ORG", "rabbitmq-monitoring"),
		Bucket: getEnv("INFLUXDB_BUCKET", "metrics"),
	}

	// Create InfluxDB client
	client, err := influxdb.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create InfluxDB client: %v", err)
	}
	defer client.Close()

	// Create ingestion service
	ingestionConfig := ingestion.Config{
		BatchSize:     getEnvInt("BATCH_SIZE", 100),
		FlushInterval: time.Duration(getEnvInt("FLUSH_INTERVAL_SECONDS", 10)) * time.Second,
		MaxRetries:    getEnvInt("MAX_RETRIES", 3),
		RetryDelay:    time.Duration(getEnvInt("RETRY_DELAY_SECONDS", 1)) * time.Second,
	}

	ingestionService := ingestion.NewService(client, ingestionConfig)

	// Start the service
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := ingestionService.Start(ctx); err != nil {
		log.Fatalf("Failed to start ingestion service: %v", err)
	}

	log.Println("Data storage service started successfully")

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down data storage service...")

	// Graceful shutdown
	cancel()
	if err := ingestionService.Stop(); err != nil {
		log.Printf("Error stopping ingestion service: %v", err)
	}

	log.Println("Data storage service stopped")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		// Simple conversion, in production you'd want proper error handling
		if parsed := parseInt(value); parsed > 0 {
			return parsed
		}
	}
	return defaultValue
}

func parseInt(s string) int {
	result := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		} else {
			return 0
		}
	}
	return result
}