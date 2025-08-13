package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/rabbitmq-anomaly-detection/stream-processor/internal/processor"
)

func main() {
	// Load configuration from environment variables
	kafkaConfig := kafka.ConfigMap{
		"bootstrap.servers": getEnv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"),
		"group.id":          getEnv("KAFKA_CONSUMER_GROUP", "stream-processor"),
		"auto.offset.reset": "earliest",
	}

	config := processor.Config{
		KafkaConfig:    kafkaConfig,
		InputTopic:     getEnv("INPUT_TOPIC", "raw-metrics"),
		OutputTopic:    getEnv("OUTPUT_TOPIC", "processed-metrics"),
		ConsumerGroup:  getEnv("KAFKA_CONSUMER_GROUP", "stream-processor"),
		WindowSize:     time.Duration(getEnvInt("WINDOW_SIZE_MINUTES", 5)) * time.Minute,
		ProcessingMode: getEnv("PROCESSING_MODE", "realtime"),
	}

	// Create stream processor
	streamProcessor, err := processor.NewStreamProcessor(config)
	if err != nil {
		log.Fatalf("Failed to create stream processor: %v", err)
	}
	defer streamProcessor.Stop()

	// Start the processor
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := streamProcessor.Start(ctx); err != nil {
		log.Fatalf("Failed to start stream processor: %v", err)
	}

	log.Println("Stream processor started successfully")

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down stream processor...")

	// Graceful shutdown
	cancel()
	if err := streamProcessor.Stop(); err != nil {
		log.Printf("Error stopping stream processor: %v", err)
	}

	log.Println("Stream processor stopped")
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