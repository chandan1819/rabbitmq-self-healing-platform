package health

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestHealthChecker_RegisterAndCheck(t *testing.T) {
	hc := NewHealthChecker()
	
	// Register a simple health check
	hc.RegisterCheck("test", func(ctx context.Context) CheckResult {
		return CheckResult{
			Status:  StatusHealthy,
			Message: "Test check passed",
		}
	})
	
	// Check the registered health check
	result, err := hc.CheckHealth(context.Background(), "test")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if result.Status != StatusHealthy {
		t.Errorf("Expected status %v, got %v", StatusHealthy, result.Status)
	}
	
	if result.Message != "Test check passed" {
		t.Errorf("Expected message 'Test check passed', got %v", result.Message)
	}
}

func TestHealthChecker_CheckNonExistent(t *testing.T) {
	hc := NewHealthChecker()
	
	_, err := hc.CheckHealth(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent check")
	}
}

func TestHealthChecker_CheckAllHealth(t *testing.T) {
	hc := NewHealthChecker()
	
	// Register multiple health checks
	hc.RegisterCheck("healthy", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusHealthy, Message: "OK"}
	})
	
	hc.RegisterCheck("unhealthy", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusUnhealthy, Message: "Failed"}
	})
	
	results := hc.CheckAllHealth(context.Background())
	
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}
	
	if results["healthy"].Status != StatusHealthy {
		t.Errorf("Expected healthy status for 'healthy' check")
	}
	
	if results["unhealthy"].Status != StatusUnhealthy {
		t.Errorf("Expected unhealthy status for 'unhealthy' check")
	}
}

func TestHealthChecker_GetOverallHealth(t *testing.T) {
	hc := NewHealthChecker()
	
	// Test with all healthy checks
	hc.RegisterCheck("check1", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusHealthy, Message: "OK"}
	})
	
	hc.RegisterCheck("check2", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusHealthy, Message: "OK"}
	})
	
	overall := hc.GetOverallHealth(context.Background())
	if overall.Status != StatusHealthy {
		t.Errorf("Expected overall status to be healthy, got %v", overall.Status)
	}
	
	// Add an unhealthy check
	hc.RegisterCheck("check3", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusUnhealthy, Message: "Failed"}
	})
	
	overall = hc.GetOverallHealth(context.Background())
	if overall.Status != StatusUnhealthy {
		t.Errorf("Expected overall status to be unhealthy, got %v", overall.Status)
	}
}

func TestHealthChecker_UnregisterCheck(t *testing.T) {
	hc := NewHealthChecker()
	
	hc.RegisterCheck("test", func(ctx context.Context) CheckResult {
		return CheckResult{Status: StatusHealthy, Message: "OK"}
	})
	
	// Check exists
	_, err := hc.CheckHealth(context.Background(), "test")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Unregister
	hc.UnregisterCheck("test")
	
	// Check no longer exists
	_, err = hc.CheckHealth(context.Background(), "test")
	if err == nil {
		t.Error("Expected error after unregistering check")
	}
}

func TestDatabaseCheck(t *testing.T) {
	// Test successful database check
	successPing := func(ctx context.Context) error {
		return nil
	}
	
	check := DatabaseCheck(successPing)
	result := check(context.Background())
	
	if result.Status != StatusHealthy {
		t.Errorf("Expected healthy status, got %v", result.Status)
	}
	
	// Test failed database check
	failPing := func(ctx context.Context) error {
		return errors.New("connection failed")
	}
	
	check = DatabaseCheck(failPing)
	result = check(context.Background())
	
	if result.Status != StatusUnhealthy {
		t.Errorf("Expected unhealthy status, got %v", result.Status)
	}
	
	if result.Error != "connection failed" {
		t.Errorf("Expected error message 'connection failed', got %v", result.Error)
	}
}

// Mock HTTP client for testing
type mockHTTPClient struct {
	statusCode int
	err        error
}

func (m *mockHTTPClient) NewRequest(ctx context.Context, method, url string, body interface{}) (*http.Request, error) {
	if m.err != nil {
		return nil, m.err
	}
	req, _ := http.NewRequestWithContext(ctx, method, url, nil)
	return req, nil
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &http.Response{
		StatusCode: m.statusCode,
		Body:       http.NoBody,
	}, nil
}

func TestHTTPCheck(t *testing.T) {
	// Test successful HTTP check
	client := &mockHTTPClient{statusCode: 200}
	check := HTTPCheck("http://example.com/health", client)
	result := check(context.Background())
	
	if result.Status != StatusHealthy {
		t.Errorf("Expected healthy status, got %v", result.Status)
	}
	
	// Test failed HTTP check
	client = &mockHTTPClient{statusCode: 500}
	check = HTTPCheck("http://example.com/health", client)
	result = check(context.Background())
	
	if result.Status != StatusUnhealthy {
		t.Errorf("Expected unhealthy status, got %v", result.Status)
	}
	
	// Test HTTP error
	client = &mockHTTPClient{err: errors.New("network error")}
	check = HTTPCheck("http://example.com/health", client)
	result = check(context.Background())
	
	if result.Status != StatusUnhealthy {
		t.Errorf("Expected unhealthy status, got %v", result.Status)
	}
}

func TestMemoryCheck(t *testing.T) {
	// Test with very high limit (should be healthy)
	check := MemoryCheck(10000) // 10GB limit
	result := check(context.Background())
	
	if result.Status != StatusHealthy {
		t.Errorf("Expected healthy status with high limit, got %v", result.Status)
	}
	
	// Test with very low limit (should be degraded)
	check = MemoryCheck(1) // 1MB limit
	result = check(context.Background())
	
	if result.Status != StatusDegraded {
		t.Errorf("Expected degraded status with low limit, got %v", result.Status)
	}
}