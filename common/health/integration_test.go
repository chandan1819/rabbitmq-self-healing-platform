package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthMonitorIntegration(t *testing.T) {
	monitor := NewMonitor(1 * time.Second)
	
	// Register test health checks
	monitor.RegisterCheck("always-healthy", func(ctx context.Context) CheckResult {
		return CheckResult{
			Status:  StatusHealthy,
			Message: "Always healthy",
		}
	})
	
	monitor.RegisterCheck("always-unhealthy", func(ctx context.Context) CheckResult {
		return CheckResult{
			Status:  StatusUnhealthy,
			Message: "Always unhealthy",
		}
	})
	
	// Start monitoring
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go monitor.Start(ctx)
	
	// Wait for initial checks
	time.Sleep(100 * time.Millisecond)
	
	// Test HTTP handler
	handler := monitor.HTTPHandler()
	
	// Test /health endpoint
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handler(w, req)
	
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status 503 due to unhealthy check, got %d", w.Code)
	}
	
	// Test /health/ready endpoint
	req = httptest.NewRequest("GET", "/health/ready", nil)
	w = httptest.NewRecorder()
	handler(w, req)
	
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status 503 for readiness due to unhealthy check, got %d", w.Code)
	}
	
	// Test /health/live endpoint
	req = httptest.NewRequest("GET", "/health/live", nil)
	w = httptest.NewRecorder()
	handler(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for liveness, got %d", w.Code)
	}
}

func TestDependencyMonitorIntegration(t *testing.T) {
	// Create a test HTTP server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}))
	defer server.Close()
	
	// Create dependency monitor
	depMonitor := NewDependencyMonitor(1 * time.Second)
	
	// Add dependency
	depMonitor.AddDependency("test-service", server.URL)
	
	// Start monitoring
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	go depMonitor.Start(ctx)
	
	// Wait for initial checks
	time.Sleep(100 * time.Millisecond)
	
	// Check dependency status
	status := depMonitor.GetDependencyStatus()
	
	if len(status) != 1 {
		t.Errorf("Expected 1 dependency status, got %d", len(status))
	}
	
	if result, exists := status["test-service"]; exists {
		if result.Status != StatusHealthy {
			t.Errorf("Expected healthy status for test service, got %v", result.Status)
		}
	} else {
		t.Error("Expected test-service in dependency status")
	}
	
	// Test HTTP handler
	handler := depMonitor.HTTPHandler()
	
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handler(w, req)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for healthy dependencies, got %d", w.Code)
	}
}