package collector

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/interfaces"
	"github.com/rabbitmq-anomaly-detection/data-collection/internal/logs"
)

// LogCollectorImpl implements the LogCollector interface
type LogCollectorImpl struct {
	watcher       *logs.FileWatcher
	parser        *logs.LogParser
	logBuffer     []*logs.LogEntry
	bufferMutex   sync.RWMutex
	isRunning     bool
	runningMutex  sync.RWMutex
	config        LogCollectorConfig
	stopChan      chan struct{}
}

// LogCollectorConfig holds configuration for the log collector
type LogCollectorConfig struct {
	LogPaths    []string
	BufferSize  int
	ClusterName string
	Environment string
	Region      string
}

// NewLogCollector creates a new log collector instance
func NewLogCollector(config LogCollectorConfig) (interfaces.LogCollector, error) {
	watcher, err := logs.NewFileWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	parser := logs.NewLogParser()

	return &LogCollectorImpl{
		watcher:     watcher,
		parser:      parser,
		logBuffer:   make([]*logs.LogEntry, 0, config.BufferSize),
		config:      config,
		stopChan:    make(chan struct{}),
	}, nil
}

// StartCollection begins the log collection process
func (lc *LogCollectorImpl) StartCollection(ctx context.Context) error {
	lc.runningMutex.Lock()
	defer lc.runningMutex.Unlock()

	if lc.isRunning {
		return fmt.Errorf("log collection is already running")
	}

	// Start the file watcher
	if err := lc.watcher.Start(ctx, lc.config.LogPaths); err != nil {
		return fmt.Errorf("failed to start file watcher: %w", err)
	}

	lc.isRunning = true

	// Start the log processing goroutine
	go lc.processLogEvents(ctx)

	log.Printf("Log collection started, monitoring %d paths", len(lc.config.LogPaths))
	return nil
}

// StopCollection stops the log collection process
func (lc *LogCollectorImpl) StopCollection() error {
	lc.runningMutex.Lock()
	defer lc.runningMutex.Unlock()

	if !lc.isRunning {
		return fmt.Errorf("log collection is not running")
	}

	// Stop the file watcher
	if err := lc.watcher.Stop(); err != nil {
		log.Printf("Error stopping file watcher: %v", err)
	}

	close(lc.stopChan)
	lc.isRunning = false

	log.Println("Log collection stopped")
	return nil
}

// GetLogs retrieves collected logs for a given time range
func (lc *LogCollectorImpl) GetLogs(nodeID string, startTime, endTime int64) ([]string, error) {
	lc.bufferMutex.RLock()
	defer lc.bufferMutex.RUnlock()

	var filteredLogs []string
	start := time.Unix(startTime, 0)
	end := time.Unix(endTime, 0)

	for _, entry := range lc.logBuffer {
		// Filter by time range
		if entry.Timestamp.Before(start) || entry.Timestamp.After(end) {
			continue
		}

		// Filter by node ID if specified
		if nodeID != "" {
			// Check if the log entry is related to the specified node
			if !lc.isLogFromNode(entry, nodeID) {
				continue
			}
		}

		filteredLogs = append(filteredLogs, entry.Raw)
	}

	return filteredLogs, nil
}

// GetHealth returns the health status of the collector
func (lc *LogCollectorImpl) GetHealth() (bool, error) {
	lc.runningMutex.RLock()
	isRunning := lc.isRunning
	lc.runningMutex.RUnlock()

	if !isRunning {
		return false, fmt.Errorf("log collector is not running")
	}

	// Check if file watcher is running
	if !lc.watcher.IsRunning() {
		return false, fmt.Errorf("file watcher is not running")
	}

	return true, nil
}

// GetLogEntries retrieves parsed log entries for a given time range
func (lc *LogCollectorImpl) GetLogEntries(nodeID string, startTime, endTime int64) ([]*logs.LogEntry, error) {
	lc.bufferMutex.RLock()
	defer lc.bufferMutex.RUnlock()

	var filteredEntries []*logs.LogEntry
	start := time.Unix(startTime, 0)
	end := time.Unix(endTime, 0)

	for _, entry := range lc.logBuffer {
		// Filter by time range
		if entry.Timestamp.Before(start) || entry.Timestamp.After(end) {
			continue
		}

		// Filter by node ID if specified
		if nodeID != "" && !lc.isLogFromNode(entry, nodeID) {
			continue
		}

		filteredEntries = append(filteredEntries, entry)
	}

	return filteredEntries, nil
}

// GetLogsByEventType retrieves logs filtered by event type
func (lc *LogCollectorImpl) GetLogsByEventType(eventType string, startTime, endTime int64) ([]*logs.LogEntry, error) {
	lc.bufferMutex.RLock()
	defer lc.bufferMutex.RUnlock()

	var filteredEntries []*logs.LogEntry
	start := time.Unix(startTime, 0)
	end := time.Unix(endTime, 0)

	for _, entry := range lc.logBuffer {
		// Filter by time range
		if entry.Timestamp.Before(start) || entry.Timestamp.After(end) {
			continue
		}

		// Filter by event type
		if entry.EventType == eventType {
			filteredEntries = append(filteredEntries, entry)
		}
	}

	return filteredEntries, nil
}

// GetLogsByLevel retrieves logs filtered by log level
func (lc *LogCollectorImpl) GetLogsByLevel(level string, startTime, endTime int64) ([]*logs.LogEntry, error) {
	lc.bufferMutex.RLock()
	defer lc.bufferMutex.RUnlock()

	var filteredEntries []*logs.LogEntry
	start := time.Unix(startTime, 0)
	end := time.Unix(endTime, 0)

	for _, entry := range lc.logBuffer {
		// Filter by time range
		if entry.Timestamp.Before(start) || entry.Timestamp.After(end) {
			continue
		}

		// Filter by log level
		if entry.Level == level {
			filteredEntries = append(filteredEntries, entry)
		}
	}

	return filteredEntries, nil
}

// processLogEvents processes log events from the file watcher
func (lc *LogCollectorImpl) processLogEvents(ctx context.Context) {
	eventChan := lc.watcher.GetEvents()

	for {
		select {
		case <-ctx.Done():
			log.Println("Log processing stopped due to context cancellation")
			return
		case <-lc.stopChan:
			log.Println("Log processing stopped")
			return
		case event, ok := <-eventChan:
			if !ok {
				log.Println("Log event channel closed")
				return
			}
			lc.handleLogEvent(event)
		}
	}
}

// handleLogEvent processes a single log event
func (lc *LogCollectorImpl) handleLogEvent(event logs.LogEvent) {
	// Parse the log lines
	entries, err := lc.parser.ParseLines(event.Lines)
	if err != nil {
		log.Printf("Failed to parse log lines from %s: %v", event.FilePath, err)
		return
	}

	// Add entries to buffer
	lc.bufferMutex.Lock()
	defer lc.bufferMutex.Unlock()

	// Add parsed entries to buffer
	lc.logBuffer = append(lc.logBuffer, entries...)

	// Trim buffer if it exceeds the configured size
	if len(lc.logBuffer) > lc.config.BufferSize {
		excess := len(lc.logBuffer) - lc.config.BufferSize
		lc.logBuffer = lc.logBuffer[excess:]
	}

	log.Printf("Processed %d log entries from %s", len(entries), event.FilePath)
}

// isLogFromNode checks if a log entry is from a specific node
func (lc *LogCollectorImpl) isLogFromNode(entry *logs.LogEntry, nodeID string) bool {
	// Check if the node ID is mentioned in the log entry
	if entry.Node == nodeID {
		return true
	}

	// Check in details
	if nodeName, exists := entry.Details["node_name"]; exists && nodeName == nodeID {
		return true
	}

	// Check in the message content
	if entry.Message != "" {
		return containsNodeReference(entry.Message, nodeID)
	}

	return false
}

// containsNodeReference checks if a message contains a reference to a specific node
func containsNodeReference(message, nodeID string) bool {
	// Simple string matching - could be enhanced with more sophisticated logic
	return message != "" && 
		   (message == nodeID || 
		    fmt.Sprintf("rabbit@%s", nodeID) == nodeID ||
		    fmt.Sprintf("<%s>", nodeID) == nodeID)
}

// GetBufferStats returns statistics about the log buffer
func (lc *LogCollectorImpl) GetBufferStats() map[string]interface{} {
	lc.bufferMutex.RLock()
	defer lc.bufferMutex.RUnlock()

	stats := make(map[string]interface{})
	stats["total_entries"] = len(lc.logBuffer)
	stats["buffer_capacity"] = lc.config.BufferSize
	stats["buffer_usage_percent"] = float64(len(lc.logBuffer)) / float64(lc.config.BufferSize) * 100

	// Count entries by level
	levelCounts := make(map[string]int)
	eventTypeCounts := make(map[string]int)

	for _, entry := range lc.logBuffer {
		levelCounts[entry.Level]++
		eventTypeCounts[entry.EventType]++
	}

	stats["level_counts"] = levelCounts
	stats["event_type_counts"] = eventTypeCounts

	// Get time range of buffered logs
	if len(lc.logBuffer) > 0 {
		oldest := lc.logBuffer[0].Timestamp
		newest := lc.logBuffer[len(lc.logBuffer)-1].Timestamp

		for _, entry := range lc.logBuffer {
			if entry.Timestamp.Before(oldest) {
				oldest = entry.Timestamp
			}
			if entry.Timestamp.After(newest) {
				newest = entry.Timestamp
			}
		}

		stats["oldest_entry"] = oldest.Format(time.RFC3339)
		stats["newest_entry"] = newest.Format(time.RFC3339)
		stats["time_span_minutes"] = newest.Sub(oldest).Minutes()
	}

	return stats
}