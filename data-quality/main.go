package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-quality/internal/monitor"
)

func main() {
	// Create data quality monitor
	qualityMonitor := monitor.NewMonitor()

	// Set up HTTP server for health checks and metrics endpoint
	mux := http.NewServeMux()
	
	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
	})
	
	// Quality metrics endpoint
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		metrics := qualityMonitor.GetQualityMetrics()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metrics)
	})
	
	// Test endpoint for processing sample metrics
	mux.HandleFunc("/process", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		
		var metrics []models.Metric
		if err := json.NewDecoder(r.Body).Decode(&metrics); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		
		report := qualityMonitor.ProcessMetrics(metrics)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	})

	port := getEnv("PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Start HTTP server
	go func() {
		log.Printf("Data quality service starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Simulate periodic quality monitoring (in a real system, this would consume from Kafka)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		
		for {
			select {
			case <-ticker.C:
				// Generate sample metrics for demonstration
				sampleMetrics := generateSampleMetrics()
				report := qualityMonitor.ProcessMetrics(sampleMetrics)
				
				log.Printf("Processed %d metrics, %d valid, %d invalid", 
					report.ProcessedCount, report.ValidCount, report.InvalidCount)
				
				if len(report.Errors) > 0 {
					log.Printf("Quality errors: %v", report.Errors)
				}
				if len(report.Warnings) > 0 {
					log.Printf("Quality warnings: %v", report.Warnings)
				}
			}
		}
	}()

	log.Println("Data quality service started successfully")

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down data quality service...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Error shutting down server: %v", err)
	}

	log.Println("Data quality service stopped")
}

func generateSampleMetrics() []models.Metric {
	now := time.Now()
	
	return []models.Metric{
		{
			Name:      "queue_depth",
			NodeID:    "rabbit@node1",
			Timestamp: now,
			Value:     100,
			QueueName: "orders.processing",
			Tags: map[string]string{
				"cluster": "production",
				"env":     "prod",
			},
		},
		{
			Name:      "memory_usage",
			NodeID:    "rabbit@node1",
			Timestamp: now,
			Value:     75.5,
			Tags: map[string]string{
				"cluster": "production",
				"env":     "prod",
			},
		},
		{
			Name:      "cpu_usage",
			NodeID:    "rabbit@node2",
			Timestamp: now,
			Value:     45.2,
			Tags: map[string]string{
				"cluster": "production",
				"env":     "prod",
			},
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}