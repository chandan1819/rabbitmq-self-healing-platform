package circuitbreaker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_InitialState(t *testing.T) {
	cb := NewCircuitBreaker(Config{Name: "test"})
	
	if cb.GetState() != StateClosed {
		t.Errorf("Expected initial state to be Closed, got %v", cb.GetState())
	}
	
	if cb.GetFailureCount() != 0 {
		t.Errorf("Expected initial failure count to be 0, got %d", cb.GetFailureCount())
	}
}

func TestCircuitBreaker_SuccessfulExecution(t *testing.T) {
	cb := NewCircuitBreaker(Config{Name: "test"})
	
	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if cb.GetState() != StateClosed {
		t.Errorf("Expected state to remain Closed, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_FailureTransition(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 3,
	})
	
	testErr := errors.New("test error")
	
	// Execute failures up to threshold
	for i := 0; i < 3; i++ {
		err := cb.Execute(context.Background(), func() error {
			return testErr
		})
		
		if err != testErr {
			t.Errorf("Expected test error, got %v", err)
		}
	}
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected state to be Open after max failures, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_OpenStateBlocking(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected state to be Open, got %v", cb.GetState())
	}
	
	// Next execution should be blocked
	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	
	if err == nil {
		t.Error("Expected error when circuit is open")
	}
}

func TestCircuitBreaker_HalfOpenTransition(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
		Timeout:     100 * time.Millisecond,
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected state to be Open, got %v", cb.GetState())
	}
	
	// Wait for timeout
	time.Sleep(150 * time.Millisecond)
	
	// Next execution should transition to half-open
	err := cb.Execute(context.Background(), func() error {
		return nil
	})
	
	if err != nil {
		t.Errorf("Expected no error in half-open state, got %v", err)
	}
	
	if cb.GetState() != StateClosed {
		t.Errorf("Expected state to be Closed after successful half-open execution, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_HalfOpenFailure(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
		Timeout:     100 * time.Millisecond,
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	// Wait for timeout
	time.Sleep(150 * time.Millisecond)
	
	// Fail in half-open state
	err := cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	if err == nil {
		t.Error("Expected error to be returned")
	}
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected state to be Open after half-open failure, got %v", cb.GetState())
	}
}

func TestCircuitBreaker_ExecuteWithFallback(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	fallbackCalled := false
	err := cb.ExecuteWithFallback(
		context.Background(),
		func() error {
			return nil
		},
		func() error {
			fallbackCalled = true
			return nil
		},
	)
	
	if err != nil {
		t.Errorf("Expected no error with fallback, got %v", err)
	}
	
	if !fallbackCalled {
		t.Error("Expected fallback to be called when circuit is open")
	}
}

func TestCircuitBreaker_StateChangeCallback(t *testing.T) {
	stateChanges := []State{}
	
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
		OnStateChange: func(name string, from State, to State) {
			stateChanges = append(stateChanges, to)
		},
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	if len(stateChanges) != 1 || stateChanges[0] != StateOpen {
		t.Errorf("Expected one state change to Open, got %v", stateChanges)
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := NewCircuitBreaker(Config{
		Name:        "test",
		MaxFailures: 1,
	})
	
	// Trigger failure to open circuit
	cb.Execute(context.Background(), func() error {
		return errors.New("test error")
	})
	
	if cb.GetState() != StateOpen {
		t.Errorf("Expected state to be Open, got %v", cb.GetState())
	}
	
	// Reset circuit breaker
	cb.Reset()
	
	if cb.GetState() != StateClosed {
		t.Errorf("Expected state to be Closed after reset, got %v", cb.GetState())
	}
	
	if cb.GetFailureCount() != 0 {
		t.Errorf("Expected failure count to be 0 after reset, got %d", cb.GetFailureCount())
	}
}