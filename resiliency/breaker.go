package resiliency

import (
	"errors"
	"sync"
	"time"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type CircuitBreaker struct {
	mu          sync.RWMutex
	state       State
	failures    int
	maxFailures int
	resetWait   time.Duration
	lastFailure time.Time
}

func NewCircuitBreaker(maxFailures int, resetWait time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:       StateClosed,
		maxFailures: maxFailures,
		resetWait:   resetWait,
	}
}

func (cb *CircuitBreaker) AllowRequest() bool {
	cb.mu.RLock()
	state := cb.state
	lastFailure := cb.lastFailure
	cb.mu.RUnlock()

	if state == StateClosed {
		return true
	}

	if state == StateOpen {
		if time.Since(lastFailure) > cb.resetWait {
			cb.mu.Lock()
			if cb.state == StateOpen { // Double-check locking
				cb.state = StateHalfOpen
			}
			cb.mu.Unlock()
			return true // Allow a single probe request
		}
		return false
	}

	// StateHalfOpen: allow probing
	return true
}

func (cb *CircuitBreaker) RecordResult(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		if cb.failures >= cb.maxFailures {
			cb.state = StateOpen
		}
	} else {
		// Success clears failures and closes the circuit
		if cb.state == StateHalfOpen || cb.failures > 0 {
			cb.state = StateClosed
			cb.failures = 0
		}
	}
}

// Execute wraps a function with the circuit breaker
func (cb *CircuitBreaker) Execute(fn func() error) error {
	if !cb.AllowRequest() {
		return ErrCircuitOpen
	}

	err := fn()
	cb.RecordResult(err)
	return err
}

// Registry manages circuit breakers per shard/node
type Registry struct {
	mu       sync.RWMutex
	breakers map[string]*CircuitBreaker
}

func NewRegistry() *Registry {
	return &Registry{
		breakers: make(map[string]*CircuitBreaker),
	}
}

func (r *Registry) Get(key string) *CircuitBreaker {
	r.mu.RLock()
	cb, exists := r.breakers[key]
	r.mu.RUnlock()

	if exists {
		return cb
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if cb, exists = r.breakers[key]; exists {
		return cb
	}

	// Trip after 3 failures, wait 5 seconds before Half-Open probe
	cb = NewCircuitBreaker(3, 5*time.Second) 
	r.breakers[key] = cb
	return cb
}
