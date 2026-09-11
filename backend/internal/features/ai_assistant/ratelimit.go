package ai_assistant

import (
	"sync"
	"time"
)

// rateLimiter is a per-key sliding window limiter protecting the copilot endpoint.
//
// One copilot request can cost several model calls (repair rounds plus tool turns), so the limit
// is expressed in requests per minute and applied before any provider call happens.
type rateLimiter struct {
	mu       sync.Mutex
	window   time.Duration
	limit    int
	counters map[string][]time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	if limit <= 0 {
		return nil
	}
	return &rateLimiter{
		window:   window,
		limit:    limit,
		counters: make(map[string][]time.Time),
	}
}

// Allow records an attempt for the key and reports whether it is within the limit.
func (rl *rateLimiter) Allow(key string, now time.Time) bool {
	if rl == nil {
		return true
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := now.Add(-rl.window)
	timestamps := rl.counters[key]

	// Drop entries outside the window.
	kept := timestamps[:0]
	for _, timestamp := range timestamps {
		if timestamp.After(cutoff) {
			kept = append(kept, timestamp)
		}
	}

	if len(kept) >= rl.limit {
		rl.counters[key] = kept
		return false
	}

	rl.counters[key] = append(kept, now)
	return true
}

// Remaining reports how many requests are still allowed in the current window.
func (rl *rateLimiter) Remaining(key string, now time.Time) int {
	if rl == nil {
		return -1
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := now.Add(-rl.window)
	active := 0
	for _, timestamp := range rl.counters[key] {
		if timestamp.After(cutoff) {
			active++
		}
	}

	remaining := rl.limit - active
	if remaining < 0 {
		return 0
	}
	return remaining
}
