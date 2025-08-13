package ingestion

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-storage/internal/influxdb"
)

// Config holds configuration for the ingestion service
type Config struct {
	BatchSize     int
	FlushInterval time.Duration
	MaxRetries    int
	RetryDelay    time.Duration
}

// Service handles batch ingestion of metrics into InfluxDB
type Service struct {
	influxClient *influxdb.Client
	config       Config
	buffer       []models.Metric
	bufferMutex  sync.Mutex
	stopCh       chan struct{}
	wg           sync.WaitGroup
}

// NewService creates a new ingestion service
func NewService(influxClient *influxdb.Client, config Config) *Service {
	if config.BatchSize <= 0 {
		config.BatchSize = 100
	}
	if config.FlushInterval <= 0 {
		config.FlushInterval = 10 * time.Second
	}
	if config.MaxRetries <= 0 {
		config.MaxRetries = 3
	}
	if config.RetryDelay <= 0 {
		config.RetryDelay = time.Second
	}

	return &Service{
		influxClient: influxClient,
		config:       config,
		buffer:       make([]models.Metric, 0, config.BatchSize),
		stopCh:       make(chan struct{}),
	}
}

// Start begins the ingestion service background processes
func (s *Service) Start(ctx context.Context) error {
	s.wg.Add(1)
	go s.flushWorker(ctx)
	
	log.Println("Ingestion service started")
	return nil
}

// Stop gracefully stops the ingestion service
func (s *Service) Stop() error {
	close(s.stopCh)
	s.wg.Wait()
	
	// Flush any remaining data
	s.bufferMutex.Lock()
	if len(s.buffer) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		
		if err := s.flushBuffer(ctx); err != nil {
			log.Printf("Error flushing final buffer: %v", err)
		}
	}
	s.bufferMutex.Unlock()
	
	log.Println("Ingestion service stopped")
	return nil
}

// IngestMetric adds a single metric to the ingestion buffer
func (s *Service) IngestMetric(metric models.Metric) error {
	return s.IngestMetrics([]models.Metric{metric})
}

// IngestMetrics adds multiple metrics to the ingestion buffer
func (s *Service) IngestMetrics(metrics []models.Metric) error {
	if len(metrics) == 0 {
		return nil
	}

	s.bufferMutex.Lock()
	defer s.bufferMutex.Unlock()

	for _, metric := range metrics {
		if err := s.validateMetric(metric); err != nil {
			log.Printf("Invalid metric skipped: %v", err)
			continue
		}
		
		s.buffer = append(s.buffer, metric)
		
		// Flush if buffer is full
		if len(s.buffer) >= s.config.BatchSize {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			err := s.flushBuffer(ctx)
			cancel()
			
			if err != nil {
				return fmt.Errorf("failed to flush buffer: %w", err)
			}
		}
	}

	return nil
}

// flushWorker runs in background to periodically flush the buffer
func (s *Service) flushWorker(ctx context.Context) {
	defer s.wg.Done()
	
	ticker := time.NewTicker(s.config.FlushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.bufferMutex.Lock()
			if len(s.buffer) > 0 {
				flushCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				if err := s.flushBuffer(flushCtx); err != nil {
					log.Printf("Error flushing buffer: %v", err)
				}
				cancel()
			}
			s.bufferMutex.Unlock()
		}
	}
}

// flushBuffer writes buffered metrics to InfluxDB with retry logic
func (s *Service) flushBuffer(ctx context.Context) error {
	if len(s.buffer) == 0 {
		return nil
	}

	metrics := make([]models.Metric, len(s.buffer))
	copy(metrics, s.buffer)
	s.buffer = s.buffer[:0] // Clear buffer

	var lastErr error
	for attempt := 0; attempt < s.config.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(s.config.RetryDelay * time.Duration(attempt)):
			}
		}

		if err := s.influxClient.WriteMetrics(ctx, metrics); err != nil {
			lastErr = err
			log.Printf("Attempt %d failed to write metrics: %v", attempt+1, err)
			continue
		}

		log.Printf("Successfully flushed %d metrics to InfluxDB", len(metrics))
		return nil
	}

	// If all retries failed, put metrics back in buffer
	s.buffer = append(metrics, s.buffer...)
	return fmt.Errorf("failed to write metrics after %d attempts: %w", s.config.MaxRetries, lastErr)
}

// validateMetric validates a metric before ingestion
func (s *Service) validateMetric(metric models.Metric) error {
	if metric.Name == "" {
		return fmt.Errorf("metric name is required")
	}
	if metric.NodeID == "" {
		return fmt.Errorf("node ID is required")
	}
	if metric.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is required")
	}
	if time.Since(metric.Timestamp) > 24*time.Hour {
		return fmt.Errorf("metric timestamp is too old: %v", metric.Timestamp)
	}
	if metric.Timestamp.After(time.Now().Add(time.Hour)) {
		return fmt.Errorf("metric timestamp is in the future: %v", metric.Timestamp)
	}
	return nil
}

// GetBufferSize returns the current buffer size (for monitoring)
func (s *Service) GetBufferSize() int {
	s.bufferMutex.Lock()
	defer s.bufferMutex.Unlock()
	return len(s.buffer)
}