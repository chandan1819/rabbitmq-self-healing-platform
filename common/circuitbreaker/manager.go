package circuitbreaker

import (
	"context"
	"fmt"
	"log"
	"sync"
)

// Manager manages multiple circuit breakers
type Manager struct {
	mu       sync.RWMutex
	breakers map[string]*CircuitBreaker
}

// NewManager creates a new circuit breaker manager
func NewManager() *Manager {
	return &Manager{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// GetOrCreate gets an existing circuit breaker or creates a new one
func (m *Manager) GetOrCreate(name string, config Config) *CircuitBreaker {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cb, exists := m.breakers[name]; exists {
		return cb
	}

	config.Name = name
	if config.OnStateChange == nil {
		config.OnStateChange = m.defaultStateChangeHandler
	}

	cb := NewCircuitBreaker(config)
	m.breakers[name] = cb
	return cb
}

// Get retrieves a circuit breaker by name
func (m *Manager) Get(name string) (*CircuitBreaker, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	cb, exists := m.breakers[name]
	return cb, exists
}

// Execute executes a function with the named circuit breaker
func (m *Manager) Execute(name string, ctx context.Context, fn func() error) error {
	cb, exists := m.Get(name)
	if !exists {
		return fmt.Errorf("circuit breaker %s not found", name)
	}
	
	return cb.Execute(ctx, fn)
}

// ExecuteWithFallback executes a function with fallback using the named circuit breaker
func (m *Manager) ExecuteWithFallback(name string, ctx context.Context, fn func() error, fallback func() error) error {
	cb, exists := m.Get(name)
	if !exists {
		return fmt.Errorf("circuit breaker %s not found", name)
	}
	
	return cb.ExecuteWithFallback(ctx, fn, fallback)
}

// GetStats returns statistics for all circuit breakers
func (m *Manager) GetStats() map[string]CircuitBreakerStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	stats := make(map[string]CircuitBreakerStats)
	for name, cb := range m.breakers {
		stats[name] = CircuitBreakerStats{
			Name:         name,
			State:        cb.GetState(),
			FailureCount: cb.GetFailureCount(),
		}
	}
	
	return stats
}

// Reset resets a specific circuit breaker
func (m *Manager) Reset(name string) error {
	cb, exists := m.Get(name)
	if !exists {
		return fmt.Errorf("circuit breaker %s not found", name)
	}
	
	cb.Reset()
	return nil
}

// ResetAll resets all circuit breakers
func (m *Manager) ResetAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	for _, cb := range m.breakers {
		cb.Reset()
	}
}

// defaultStateChangeHandler logs state changes
func (m *Manager) defaultStateChangeHandler(name string, from State, to State) {
	log.Printf("Circuit breaker %s state changed from %s to %s", name, stateToString(from), stateToString(to))
}

// CircuitBreakerStats holds statistics for a circuit breaker
type CircuitBreakerStats struct {
	Name         string `json:"name"`
	State        State  `json:"state"`
	FailureCount int    `json:"failure_count"`
}

// stateToString converts state to string representation
func stateToString(state State) string {
	switch state {
	case StateClosed:
		return "CLOSED"
	case StateHalfOpen:
		return "HALF_OPEN"
	case StateOpen:
		return "OPEN"
	default:
		return "UNKNOWN"
	}
}