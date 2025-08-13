package health

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// Monitor provides health monitoring capabilities
type Monitor struct {
	checker    *HealthChecker
	mu         sync.RWMutex
	lastResult map[string]CheckResult
	interval   time.Duration
	stopCh     chan struct{}
	running    bool
}

// NewMonitor creates a new health monitor
func NewMonitor(interval time.Duration) *Monitor {
	return &Monitor{
		checker:    NewHealthChecker(),
		lastResult: make(map[string]CheckResult),
		interval:   interval,
		stopCh:     make(chan struct{}),
	}
}

// RegisterCheck registers a health check
func (m *Monitor) RegisterCheck(name string, check Check) {
	m.checker.RegisterCheck(name, check)
}

// UnregisterCheck removes a health check
func (m *Monitor) UnregisterCheck(name string) {
	m.checker.UnregisterCheck(name)
}

// Start begins continuous health monitoring
func (m *Monitor) Start(ctx context.Context) {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	// Initial check
	m.runChecks(ctx)

	for {
		select {
		case <-ctx.Done():
			m.stop()
			return
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.runChecks(ctx)
		}
	}
}

// Stop stops the health monitoring
func (m *Monitor) Stop() {
	m.stop()
}

func (m *Monitor) stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if !m.running {
		return
	}
	
	m.running = false
	close(m.stopCh)
}

// runChecks executes all health checks and stores results
func (m *Monitor) runChecks(ctx context.Context) {
	results := m.checker.CheckAllHealth(ctx)
	
	m.mu.Lock()
	m.lastResult = results
	m.mu.Unlock()
	
	// Log any unhealthy services
	for name, result := range results {
		if result.Status == StatusUnhealthy {
			log.Printf("Health check failed for %s: %s", name, result.Message)
		} else if result.Status == StatusDegraded {
			log.Printf("Health check degraded for %s: %s", name, result.Message)
		}
	}
}

// GetLastResults returns the last health check results
func (m *Monitor) GetLastResults() map[string]CheckResult {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	// Create a copy to avoid race conditions
	results := make(map[string]CheckResult)
	for k, v := range m.lastResult {
		results[k] = v
	}
	return results
}

// GetOverallHealth returns the overall health status
func (m *Monitor) GetOverallHealth(ctx context.Context) CheckResult {
	return m.checker.GetOverallHealth(ctx)
}

// IsHealthy returns true if all checks are healthy
func (m *Monitor) IsHealthy() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	for _, result := range m.lastResult {
		if result.Status != StatusHealthy {
			return false
		}
	}
	return true
}

// HTTPHandler returns an HTTP handler for health checks
func (m *Monitor) HTTPHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		
		switch r.URL.Path {
		case "/health":
			m.handleHealth(w, r, ctx)
		case "/health/ready":
			m.handleReadiness(w, r, ctx)
		case "/health/live":
			m.handleLiveness(w, r, ctx)
		default:
			http.NotFound(w, r)
		}
	}
}

// handleHealth returns detailed health information
func (m *Monitor) handleHealth(w http.ResponseWriter, r *http.Request, ctx context.Context) {
	overall := m.GetOverallHealth(ctx)
	results := m.GetLastResults()
	
	response := map[string]interface{}{
		"status":    overall.Status,
		"message":   overall.Message,
		"timestamp": overall.Timestamp,
		"checks":    results,
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	// Set HTTP status based on health
	switch overall.Status {
	case StatusHealthy:
		w.WriteHeader(http.StatusOK)
	case StatusDegraded:
		w.WriteHeader(http.StatusOK) // Still OK but with warnings
	case StatusUnhealthy:
		w.WriteHeader(http.StatusServiceUnavailable)
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	
	json.NewEncoder(w).Encode(response)
}

// handleReadiness returns readiness status (for Kubernetes readiness probes)
func (m *Monitor) handleReadiness(w http.ResponseWriter, r *http.Request, ctx context.Context) {
	overall := m.GetOverallHealth(ctx)
	
	response := map[string]interface{}{
		"status":    overall.Status,
		"message":   overall.Message,
		"timestamp": overall.Timestamp,
	}
	
	w.Header().Set("Content-Type", "application/json")
	
	// Readiness should fail if service is unhealthy
	if overall.Status == StatusUnhealthy {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	
	json.NewEncoder(w).Encode(response)
}

// handleLiveness returns liveness status (for Kubernetes liveness probes)
func (m *Monitor) handleLiveness(w http.ResponseWriter, r *http.Request, ctx context.Context) {
	// Liveness is simpler - just check if the service is running
	response := map[string]interface{}{
		"status":    "alive",
		"timestamp": time.Now(),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// DependencyMonitor monitors external service dependencies
type DependencyMonitor struct {
	monitor      *Monitor
	dependencies map[string]string // name -> URL
	client       HTTPClient
}

// NewDependencyMonitor creates a new dependency monitor
func NewDependencyMonitor(interval time.Duration) *DependencyMonitor {
	return &DependencyMonitor{
		monitor:      NewMonitor(interval),
		dependencies: make(map[string]string),
		client:       NewDefaultHTTPClient(10 * time.Second),
	}
}

// AddDependency adds a dependency to monitor
func (dm *DependencyMonitor) AddDependency(name, healthURL string) {
	dm.dependencies[name] = healthURL
	dm.monitor.RegisterCheck(name, HTTPCheck(healthURL, dm.client))
}

// RemoveDependency removes a dependency
func (dm *DependencyMonitor) RemoveDependency(name string) {
	delete(dm.dependencies, name)
	dm.monitor.UnregisterCheck(name)
}

// Start starts monitoring dependencies
func (dm *DependencyMonitor) Start(ctx context.Context) {
	dm.monitor.Start(ctx)
}

// Stop stops monitoring dependencies
func (dm *DependencyMonitor) Stop() {
	dm.monitor.Stop()
}

// GetDependencyStatus returns the status of all dependencies
func (dm *DependencyMonitor) GetDependencyStatus() map[string]CheckResult {
	return dm.monitor.GetLastResults()
}

// HTTPHandler returns HTTP handler for dependency health checks
func (dm *DependencyMonitor) HTTPHandler() http.HandlerFunc {
	return dm.monitor.HTTPHandler()
}