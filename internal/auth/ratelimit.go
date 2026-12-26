package auth

import (
	"sync"
	"time"
)

// RateLimiter implements a sliding-window per-IP failed login limiter.
type RateLimiter struct {
	mu       sync.Mutex
	maxFails int
	window   time.Duration
	attempts map[string][]time.Time
}

func NewRateLimiter(maxFails int, window time.Duration) *RateLimiter {
	if maxFails <= 0 {
		maxFails = 5
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	return &RateLimiter{
		maxFails: maxFails,
		window:   window,
		attempts: make(map[string][]time.Time),
	}
}

// Allow reports whether ip is permitted to attempt login and seconds until unlocked if blocked.
func (rl *RateLimiter) Allow(ip string, now time.Time) (bool, int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	list := rl.prune(ip, now)
	if len(list) >= rl.maxFails {
		retryAfter := int(rl.window.Seconds() - now.Sub(list[0]).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, retryAfter
	}
	return true, 0
}

// RecordFailure appends a failed login timestamp for ip.
func (rl *RateLimiter) RecordFailure(ip string, now time.Time) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	list := rl.prune(ip, now)
	list = append(list, now)
	rl.attempts[ip] = list
}

// Reset clears failures for ip upon successful login.
func (rl *RateLimiter) Reset(ip string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.attempts, ip)
}

func (rl *RateLimiter) prune(ip string, now time.Time) []time.Time {
	cutoff := now.Add(-rl.window)
	src := rl.attempts[ip]
	if len(src) == 0 {
		return nil
	}
	dst := src[:0]
	for _, ts := range src {
		if ts.After(cutoff) {
			dst = append(dst, ts)
		}
	}
	if len(dst) == 0 {
		delete(rl.attempts, ip)
		return nil
	}
	rl.attempts[ip] = dst
	return dst
}
