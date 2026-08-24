package orchestrator

import (
	"net/url"
	"sync"
	"time"
)

type CircuitState int

const (
    StateClosed CircuitState = iota
    StateOpen
    StateHalfOpen
)

type HostCircuit struct {
    mu               sync.Mutex
    state            CircuitState
    failureCount     int
    failureThreshold int
    lastFailure      time.Time
    timeout          time.Duration
}

type CircuitBreakerManager struct {
    mu    sync.Mutex
    hosts map[string]*HostCircuit
}

func NewCircuitBreakerManager() *CircuitBreakerManager {
    return &CircuitBreakerManager{
        hosts: make(map[string]*HostCircuit),
    }
}

func (m *CircuitBreakerManager) getOrCreate(host string) *HostCircuit {
    m.mu.Lock()
    defer m.mu.Unlock()
    cb, ok := m.hosts[host]
    if !ok {
        cb = &HostCircuit{
            state:            StateClosed,
            failureThreshold: 5,
            timeout:          30 * time.Second,
        }
        m.hosts[host] = cb
    }
    return cb
}

func (m *CircuitBreakerManager) AllowRequest(rawURL string) bool {
    host := getHost(rawURL)
    if host == "" {
        return true
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state == StateOpen {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = StateHalfOpen
            return true // Permite um único pedido de teste
        }
        return false
    }
    if cb.state == StateHalfOpen {
        // Já existe um pedido de teste em andamento
        return false
    }
    return true
}

func (m *CircuitBreakerManager) RecordSuccess(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    if cb.state != StateClosed {
        cb.state = StateClosed
    }
    cb.failureCount = 0
}

func (m *CircuitBreakerManager) RecordFailure(rawURL string) {
    host := getHost(rawURL)
    if host == "" {
        return
    }
    cb := m.getOrCreate(host)
    cb.mu.Lock()
    defer cb.mu.Unlock()

    cb.failureCount++
    cb.lastFailure = time.Now()

    if cb.failureCount >= cb.failureThreshold {
        cb.state = StateOpen
    }
}

func getHost(rawURL string) string {
    u, err := url.Parse(rawURL)
    if err != nil {
        return ""
    }
    return u.Host
}