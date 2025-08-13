package health

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"syscall"
	"time"
)

// Status represents the health status of a component
type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusUnhealthy Status = "unhealthy"
	StatusDegraded  Status = "degraded"
	StatusUnknown   Status = "unknown"
)

// CheckResult represents the result of a health check
type CheckResult struct {
	Name        string                 `json:"name"`
	Status      Status                 `json:"status"`
	Message     string                 `json:"message,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Duration    time.Duration          `json:"duration"`
	Error       string                 `json:"error,omitempty"`
}

// Check represents a health check function
type Check func(ctx context.Context) CheckResult

// HTTPClient interface for HTTP health checks
type HTTPClient interface {
	NewRequest(ctx context.Context, method, url string, body interface{}) (*http.Request, error)
	Do(req *http.Request) (*http.Response, error)
}

// HealthChecker manages and executes health checks
type HealthChecker struct {
	mu     sync.RWMutex
	checks map[string]Check
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		checks: make(map[string]Check),
	}
}

// RegisterCheck registers a health check with a given name
func (hc *HealthChecker) RegisterCheck(name string, check Check) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	hc.checks[name] = check
}

// UnregisterCheck removes a health check
func (hc *HealthChecker) UnregisterCheck(name string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()
	delete(hc.checks, name)
}

// CheckHealth executes a specific health check
func (hc *HealthChecker) CheckHealth(ctx context.Context, name string) (*CheckResult, error) {
	hc.mu.RLock()
	check, exists := hc.checks[name]
	hc.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("health check %s not found", name)
	}

	start := time.Now()
	result := check(ctx)
	result.Duration = time.Since(start)
	result.Timestamp = time.Now()

	return &result, nil
}

// CheckAllHealth executes all registered health checks
func (hc *HealthChecker) CheckAllHealth(ctx context.Context) map[string]CheckResult {
	hc.mu.RLock()
	checks := make(map[string]Check)
	for name, check := range hc.checks {
		checks[name] = check
	}
	hc.mu.RUnlock()

	results := make(map[string]CheckResult)
	var wg sync.WaitGroup

	for name, check := range checks {
		wg.Add(1)
		go func(name string, check Check) {
			defer wg.Done()
			start := time.Now()
			result := check(ctx)
			result.Name = name
			result.Duration = time.Since(start)
			result.Timestamp = time.Now()
			
			hc.mu.Lock()
			results[name] = result
			hc.mu.Unlock()
		}(name, check)
	}

	wg.Wait()
	return results
}

// GetOverallHealth determines overall health status from individual checks
func (hc *HealthChecker) GetOverallHealth(ctx context.Context) CheckResult {
	results := hc.CheckAllHealth(ctx)
	
	if len(results) == 0 {
		return CheckResult{
			Name:      "overall",
			Status:    StatusUnknown,
			Message:   "No health checks registered",
			Timestamp: time.Now(),
		}
	}

	overallStatus := StatusHealthy
	unhealthyCount := 0
	degradedCount := 0
	details := make(map[string]interface{})

	for name, result := range results {
		details[name] = map[string]interface{}{
			"status":  result.Status,
			"message": result.Message,
		}

		switch result.Status {
		case StatusUnhealthy:
			unhealthyCount++
			overallStatus = StatusUnhealthy
		case StatusDegraded:
			degradedCount++
			if overallStatus == StatusHealthy {
				overallStatus = StatusDegraded
			}
		case StatusUnknown:
			if overallStatus == StatusHealthy {
				overallStatus = StatusDegraded
			}
		}
	}

	message := fmt.Sprintf("Checked %d components", len(results))
	if unhealthyCount > 0 {
		message += fmt.Sprintf(", %d unhealthy", unhealthyCount)
	}
	if degradedCount > 0 {
		message += fmt.Sprintf(", %d degraded", degradedCount)
	}

	return CheckResult{
		Name:      "overall",
		Status:    overallStatus,
		Message:   message,
		Details:   details,
		Timestamp: time.Now(),
	}
}

// Common health check implementations

// DatabaseCheck creates a health check for database connectivity
func DatabaseCheck(pingFunc func(ctx context.Context) error) Check {
	return func(ctx context.Context) CheckResult {
		err := pingFunc(ctx)
		if err != nil {
			return CheckResult{
				Status:  StatusUnhealthy,
				Message: "Database connection failed",
				Error:   err.Error(),
			}
		}
		return CheckResult{
			Status:  StatusHealthy,
			Message: "Database connection successful",
		}
	}
}

// HTTPCheck creates a health check for HTTP endpoints
func HTTPCheck(url string, client HTTPClient) Check {
	return func(ctx context.Context) CheckResult {
		req, err := client.NewRequest(ctx, "GET", url, nil)
		if err != nil {
			return CheckResult{
				Status:  StatusUnhealthy,
				Message: "Failed to create HTTP request",
				Error:   err.Error(),
			}
		}

		resp, err := client.Do(req)
		if err != nil {
			return CheckResult{
				Status:  StatusUnhealthy,
				Message: "HTTP request failed",
				Error:   err.Error(),
			}
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return CheckResult{
				Status:  StatusHealthy,
				Message: fmt.Sprintf("HTTP endpoint responded with status %d", resp.StatusCode),
				Details: map[string]interface{}{
					"status_code": resp.StatusCode,
					"url":         url,
				},
			}
		}

		return CheckResult{
			Status:  StatusUnhealthy,
			Message: fmt.Sprintf("HTTP endpoint returned status %d", resp.StatusCode),
			Details: map[string]interface{}{
				"status_code": resp.StatusCode,
				"url":         url,
			},
		}
	}
}

// MemoryCheck creates a health check for memory usage
func MemoryCheck(maxMemoryMB int64) Check {
	return func(ctx context.Context) CheckResult {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		
		currentMemoryMB := int64(m.Alloc / 1024 / 1024)
		
		if currentMemoryMB > maxMemoryMB {
			return CheckResult{
				Status:  StatusDegraded,
				Message: fmt.Sprintf("Memory usage high: %d MB (limit: %d MB)", currentMemoryMB, maxMemoryMB),
				Details: map[string]interface{}{
					"current_mb": currentMemoryMB,
					"limit_mb":   maxMemoryMB,
					"usage_pct":  float64(currentMemoryMB) / float64(maxMemoryMB) * 100,
				},
			}
		}
		
		return CheckResult{
			Status:  StatusHealthy,
			Message: fmt.Sprintf("Memory usage normal: %d MB", currentMemoryMB),
			Details: map[string]interface{}{
				"current_mb": currentMemoryMB,
				"limit_mb":   maxMemoryMB,
				"usage_pct":  float64(currentMemoryMB) / float64(maxMemoryMB) * 100,
			},
		}
	}
}

// DiskSpaceCheck creates a health check for disk space
func DiskSpaceCheck(path string, minFreeGB int64) Check {
	return func(ctx context.Context) CheckResult {
		var stat syscall.Statfs_t
		err := syscall.Statfs(path, &stat)
		if err != nil {
			return CheckResult{
				Status:  StatusUnhealthy,
				Message: "Failed to check disk space",
				Error:   err.Error(),
			}
		}
		
		freeGB := int64(stat.Bavail * uint64(stat.Bsize) / 1024 / 1024 / 1024)
		
		if freeGB < minFreeGB {
			return CheckResult{
				Status:  StatusDegraded,
				Message: fmt.Sprintf("Low disk space: %d GB free (minimum: %d GB)", freeGB, minFreeGB),
				Details: map[string]interface{}{
					"free_gb":    freeGB,
					"min_gb":     minFreeGB,
					"path":       path,
				},
			}
		}
		
		return CheckResult{
			Status:  StatusHealthy,
			Message: fmt.Sprintf("Disk space sufficient: %d GB free", freeGB),
			Details: map[string]interface{}{
				"free_gb": freeGB,
				"min_gb":  minFreeGB,
				"path":    path,
			},
		}
	}
}