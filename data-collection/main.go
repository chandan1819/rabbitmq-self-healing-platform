package main

import (
	"context"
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
	"github.com/rabbitmq-anomaly-detection/common/health"
	"github.com/rabbitmq-anomaly-detection/common/interfaces"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/collector"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/rabbitmq"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/streaming"
)

type Service struct {
	metricsCollector interfaces.MetricsCollector
	logCollector     interfaces.LogCollector
	streamingService *streaming.StreamingService
	healthMonitor    *health.Monitor
	rmqClient        *rabbitmq.ManagementClient
}

func main() {
	// Load configuration from environment variables
	config := loadConfig()
	
	// Create RabbitMQ Management API client
	rmqClient := rabbitmq.NewManagementClient(
		getEnv("RABBITMQ_MANAGEMENT_URL", "http://localhost:15672"),
		getEnv("RABBITMQ_USERNAME", "guest"),
		getEnv("RABBITMQ_PASSWORD", "guest"),
	)
	
	// Create metrics collector
	metricsCollector := collector.NewMetricsCollector(rmqClient, config)
	
	// Create log collector
	logConfig := loadLogConfig()
	logCollector, err := collector.NewLogCollector(logConfig)
	if err != nil {
		log.Fatalf("Failed to create log collector: %v", err)
	}
	
	// Create streaming service
	streamingConfig := loadStreamingConfig()
	streamingService := streaming.NewStreamingService(streamingConfig)
	
	// Create health monitor
	healthMonitor := health.NewMonitor(30 * time.Second)
	
	service := &Service{
		metricsCollector: metricsCollector,
		logCollector:     logCollector,
		streamingService: streamingService,
		healthMonitor:    healthMonitor,
		rmqClient:        rmqClient,
	}
	
	// Register health checks
	service.registerHealthChecks()
	
	// Set up HTTP routes
	r := mux.NewRouter()
	
	// Health monitoring routes
	healthHandler := service.healthMonitor.HTTPHandler()
	r.PathPrefix("/health").Handler(healthHandler)
	
	// Legacy health route for backward compatibility
	r.HandleFunc("/health-legacy", service.healthHandler).Methods("GET")
	r.HandleFunc("/metrics", service.metricsHandler).Methods("GET")
	r.HandleFunc("/logs", service.logsHandler).Methods("GET")
	r.HandleFunc("/start", service.startHandler).Methods("POST")
	r.HandleFunc("/stop", service.stopHandler).Methods("POST")
	
	// Start HTTP server
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}
	
	go func() {
		log.Println("Data Collection Service starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()
	
	// Start metrics collection
	ctx := context.Background()
	if err := metricsCollector.StartCollection(ctx); err != nil {
		log.Printf("Failed to start metrics collection: %v", err)
	}
	
	// Start log collection
	if err := logCollector.StartCollection(ctx); err != nil {
		log.Printf("Failed to start log collection: %v", err)
	}
	
	// Start streaming service
	if err := streamingService.Start(ctx); err != nil {
		log.Printf("Failed to start streaming service: %v", err)
	}
	
	// Start health monitoring
	go service.healthMonitor.Start(ctx)
	
	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	// Stop metrics collection
	if err := metricsCollector.StopCollection(); err != nil {
		log.Printf("Error stopping metrics collection: %v", err)
	}
	
	// Stop log collection
	if err := logCollector.StopCollection(); err != nil {
		log.Printf("Error stopping log collection: %v", err)
	}
	
	// Stop streaming service
	if err := streamingService.Stop(); err != nil {
		log.Printf("Error stopping streaming service: %v", err)
	}
	
	// Shutdown HTTP server
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server exited")
}

func loadConfig() collector.CollectorConfig {
	collectionInterval, _ := time.ParseDuration(getEnv("COLLECTION_INTERVAL", "15s"))
	bufferSize, _ := strconv.Atoi(getEnv("BUFFER_SIZE", "1000"))
	
	return collector.CollectorConfig{
		CollectionInterval: collectionInterval,
		BufferSize:         bufferSize,
		ClusterName:        getEnv("CLUSTER_NAME", "rabbitmq-cluster"),
		Environment:        getEnv("ENVIRONMENT", "development"),
		Region:             getEnv("REGION", "us-east-1"),
	}
}

func loadLogConfig() collector.LogCollectorConfig {
	bufferSize, _ := strconv.Atoi(getEnv("LOG_BUFFER_SIZE", "1000"))
	
	// Parse log paths from environment variable (comma-separated)
	logPathsStr := getEnv("LOG_PATHS", "/var/log/rabbitmq")
	var logPaths []string
	if logPathsStr != "" {
		logPaths = strings.Split(logPathsStr, ",")
		// Trim whitespace from each path
		for i, path := range logPaths {
			logPaths[i] = strings.TrimSpace(path)
		}
	}
	
	return collector.LogCollectorConfig{
		LogPaths:    logPaths,
		BufferSize:  bufferSize,
		ClusterName: getEnv("CLUSTER_NAME", "rabbitmq-cluster"),
		Environment: getEnv("ENVIRONMENT", "development"),
		Region:      getEnv("REGION", "us-east-1"),
	}
}

func loadStreamingConfig() streaming.StreamingConfig {
	// Parse Kafka brokers from environment variable (comma-separated)
	brokersStr := getEnv("KAFKA_BROKERS", "localhost:9092")
	var brokers []string
	if brokersStr != "" {
		brokers = strings.Split(brokersStr, ",")
		// Trim whitespace from each broker
		for i, broker := range brokers {
			brokers[i] = strings.TrimSpace(broker)
		}
	}
	
	batchSize, _ := strconv.Atoi(getEnv("KAFKA_BATCH_SIZE", "100"))
	batchTimeout, _ := time.ParseDuration(getEnv("KAFKA_BATCH_TIMEOUT", "1s"))
	retryAttempts, _ := strconv.Atoi(getEnv("KAFKA_RETRY_ATTEMPTS", "3"))
	streamInterval, _ := time.ParseDuration(getEnv("STREAM_INTERVAL", "30s"))
	streamBatchSize, _ := strconv.Atoi(getEnv("STREAM_BATCH_SIZE", "50"))
	
	return streaming.StreamingConfig{
		KafkaConfig: streaming.KafkaConfig{
			Brokers:       brokers,
			MetricsTopic:  getEnv("KAFKA_METRICS_TOPIC", "rabbitmq.metrics"),
			LogsTopic:     getEnv("KAFKA_LOGS_TOPIC", "rabbitmq.logs"),
			ClientID:      getEnv("KAFKA_CLIENT_ID", "rabbitmq-data-collection"),
			BatchSize:     batchSize,
			BatchTimeout:  batchTimeout,
			RetryAttempts: retryAttempts,
		},
		StreamInterval: streamInterval,
		BatchSize:      streamBatchSize,
		ClusterName:    getEnv("CLUSTER_NAME", "rabbitmq-cluster"),
		Environment:    getEnv("ENVIRONMENT", "development"),
		Region:         getEnv("REGION", "us-east-1"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (s *Service) healthHandler(w http.ResponseWriter, r *http.Request) {
	metricsHealthy, metricsErr := s.metricsCollector.GetHealth()
	logsHealthy, logsErr := s.logCollector.GetHealth()
	streamingHealthy, streamingErr := s.streamingService.GetHealth()
	
	response := map[string]interface{}{
		"status": "ok",
		"metrics_collector": map[string]interface{}{
			"healthy": metricsHealthy,
			"error":   nil,
		},
		"log_collector": map[string]interface{}{
			"healthy": logsHealthy,
			"error":   nil,
		},
		"streaming_service": map[string]interface{}{
			"healthy": streamingHealthy,
			"error":   nil,
		},
	}
	
	overallHealthy := true
	
	if metricsErr != nil {
		response["metrics_collector"].(map[string]interface{})["error"] = metricsErr.Error()
		overallHealthy = false
	}
	
	if logsErr != nil {
		response["log_collector"].(map[string]interface{})["error"] = logsErr.Error()
		overallHealthy = false
	}
	
	if streamingErr != nil {
		response["streaming_service"].(map[string]interface{})["error"] = streamingErr.Error()
		overallHealthy = false
	}
	
	if !overallHealthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Service) metricsHandler(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	nodeID := r.URL.Query().Get("node_id")
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	
	// Default to last hour if not specified
	endTime := time.Now().Unix()
	startTime := endTime - 3600 // 1 hour ago
	
	if startTimeStr != "" {
		if parsed, err := strconv.ParseInt(startTimeStr, 10, 64); err == nil {
			startTime = parsed
		}
	}
	
	if endTimeStr != "" {
		if parsed, err := strconv.ParseInt(endTimeStr, 10, 64); err == nil {
			endTime = parsed
		}
	}
	
	metrics, err := s.metricsCollector.GetMetrics(nodeID, startTime, endTime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"metrics": metrics,
		"count":   len(metrics),
	})
}

func (s *Service) logsHandler(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	nodeID := r.URL.Query().Get("node_id")
	startTimeStr := r.URL.Query().Get("start_time")
	endTimeStr := r.URL.Query().Get("end_time")
	
	// Default to last hour if not specified
	endTime := time.Now().Unix()
	startTime := endTime - 3600 // 1 hour ago
	
	if startTimeStr != "" {
		if parsed, err := strconv.ParseInt(startTimeStr, 10, 64); err == nil {
			startTime = parsed
		}
	}
	
	if endTimeStr != "" {
		if parsed, err := strconv.ParseInt(endTimeStr, 10, 64); err == nil {
			endTime = parsed
		}
	}
	
	logs, err := s.logCollector.GetLogs(nodeID, startTime, endTime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"logs":  logs,
		"count": len(logs),
	})
}

func (s *Service) startHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	
	var errors []string
	
	if err := s.metricsCollector.StartCollection(ctx); err != nil {
		errors = append(errors, "metrics: "+err.Error())
	}
	
	if err := s.logCollector.StartCollection(ctx); err != nil {
		errors = append(errors, "logs: "+err.Error())
	}
	
	if err := s.streamingService.Start(ctx); err != nil {
		errors = append(errors, "streaming: "+err.Error())
	}
	
	if len(errors) > 0 {
		http.Error(w, strings.Join(errors, "; "), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "started",
	})
}

func (s *Service) stopHandler(w http.ResponseWriter, r *http.Request) {
	var errors []string
	
	if err := s.metricsCollector.StopCollection(); err != nil {
		errors = append(errors, "metrics: "+err.Error())
	}
	
	if err := s.logCollector.StopCollection(); err != nil {
		errors = append(errors, "logs: "+err.Error())
	}
	
	if err := s.streamingService.Stop(); err != nil {
		errors = append(errors, "streaming: "+err.Error())
	}
	
	if len(errors) > 0 {
		http.Error(w, strings.Join(errors, "; "), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "stopped",
	})
}

func (s *Service) registerHealthChecks() {
	// RabbitMQ Management API health check
	s.healthMonitor.RegisterCheck("rabbitmq-api", func(ctx context.Context) health.CheckResult {
		err := s.rmqClient.HealthCheck()
		if err != nil {
			return health.CheckResult{
				Status:  health.StatusUnhealthy,
				Message: "RabbitMQ Management API unreachable",
				Error:   err.Error(),
			}
		}
		
		// Check circuit breaker state
		cbState := s.rmqClient.GetCircuitBreakerState()
		if cbState != 0 { // Not closed
			return health.CheckResult{
				Status:  health.StatusDegraded,
				Message: "RabbitMQ API circuit breaker is open/half-open",
				Details: map[string]interface{}{
					"circuit_breaker_state": cbState,
				},
			}
		}
		
		return health.CheckResult{
			Status:  health.StatusHealthy,
			Message: "RabbitMQ Management API is healthy",
		}
	})
	
	// Metrics collector health check
	s.healthMonitor.RegisterCheck("metrics-collector", func(ctx context.Context) health.CheckResult {
		healthy, err := s.metricsCollector.GetHealth()
		if err != nil || !healthy {
			return health.CheckResult{
				Status:  health.StatusUnhealthy,
				Message: "Metrics collector is unhealthy",
				Error:   func() string { if err != nil { return err.Error() } else { return "collector not healthy" } }(),
			}
		}
		return health.CheckResult{
			Status:  health.StatusHealthy,
			Message: "Metrics collector is healthy",
		}
	})
	
	// Log collector health check
	s.healthMonitor.RegisterCheck("log-collector", func(ctx context.Context) health.CheckResult {
		healthy, err := s.logCollector.GetHealth()
		if err != nil || !healthy {
			return health.CheckResult{
				Status:  health.StatusUnhealthy,
				Message: "Log collector is unhealthy",
				Error:   func() string { if err != nil { return err.Error() } else { return "collector not healthy" } }(),
			}
		}
		return health.CheckResult{
			Status:  health.StatusHealthy,
			Message: "Log collector is healthy",
		}
	})
	
	// Streaming service health check
	s.healthMonitor.RegisterCheck("streaming-service", func(ctx context.Context) health.CheckResult {
		healthy, err := s.streamingService.GetHealth()
		if err != nil || !healthy {
			return health.CheckResult{
				Status:  health.StatusUnhealthy,
				Message: "Streaming service is unhealthy",
				Error:   func() string { if err != nil { return err.Error() } else { return "service not healthy" } }(),
			}
		}
		return health.CheckResult{
			Status:  health.StatusHealthy,
			Message: "Streaming service is healthy",
		}
	})
	
	// Memory usage health check
	s.healthMonitor.RegisterCheck("memory", health.MemoryCheck(512)) // 512MB limit
	
	// Disk space health check
	s.healthMonitor.RegisterCheck("disk", health.DiskSpaceCheck("/", 1)) // 1GB minimum free space
}