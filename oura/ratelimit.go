package oura

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Rate limit constants for Oura API.
const (
	// ProductionDailyLimit is the maximum requests per day in production (5000).
	ProductionDailyLimit = 5000

	// SandboxMinuteLimit is the maximum requests per minute in sandbox (100).
	SandboxMinuteLimit = 100

	// DefaultBurst is the default burst size for rate limiting.
	DefaultBurst = 10
)

// RateLimitInfo contains rate limit status from API response headers.
type RateLimitInfo struct {
	Limit     int       // X-RateLimit-Limit: Maximum requests allowed
	Remaining int       // X-RateLimit-Remaining: Requests remaining
	Reset     time.Time // X-RateLimit-Reset: When the limit resets (Unix timestamp)
}

// ParseRateLimitHeaders extracts rate limit information from HTTP response headers.
func ParseRateLimitHeaders(resp *http.Response) *RateLimitInfo {
	if resp == nil {
		return nil
	}

	info := &RateLimitInfo{}

	if limitStr := resp.Header.Get("X-RateLimit-Limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			info.Limit = limit
		}
	}

	if remainingStr := resp.Header.Get("X-RateLimit-Remaining"); remainingStr != "" {
		if remaining, err := strconv.Atoi(remainingStr); err == nil {
			info.Remaining = remaining
		}
	}

	if resetStr := resp.Header.Get("X-RateLimit-Reset"); resetStr != "" {
		if resetUnix, err := strconv.ParseInt(resetStr, 10, 64); err == nil {
			info.Reset = time.Unix(resetUnix, 0)
		}
	}

	return info
}

// RateLimiter manages API rate limiting for the Oura API.
// It is safe for concurrent use.
type RateLimiter struct {
	mu        sync.RWMutex
	limiter   *rate.Limiter
	lastInfo  *RateLimitInfo
	isSandbox bool
}

// NewRateLimiter creates a new rate limiter configured for production or sandbox.
func NewRateLimiter(sandbox bool) *RateLimiter {
	var limiter *rate.Limiter

	if sandbox {
		// Sandbox: 100 requests per minute = ~1.67 requests per second
		limiter = rate.NewLimiter(rate.Limit(float64(SandboxMinuteLimit)/60.0), DefaultBurst)
	} else {
		// Production: 5000 requests per day = ~0.058 requests per second
		// This is very conservative; in practice, requests can burst
		limiter = rate.NewLimiter(rate.Limit(float64(ProductionDailyLimit)/86400.0), DefaultBurst)
	}

	return &RateLimiter{
		limiter:   limiter,
		isSandbox: sandbox,
	}
}

// NewRateLimiterWithLimit creates a rate limiter with a custom rate.
func NewRateLimiterWithLimit(requestsPerSecond float64, burst int) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
	}
}

// Wait blocks until the rate limit allows an event or the context is canceled.
func (r *RateLimiter) Wait(ctx context.Context) error {
	return r.limiter.Wait(ctx)
}

// Allow reports whether an event may happen now.
// Use this for non-blocking rate limit checks.
func (r *RateLimiter) Allow() bool {
	return r.limiter.Allow()
}

// Reserve returns a Reservation that indicates how long the caller must wait
// before the event can happen.
func (r *RateLimiter) Reserve() *rate.Reservation {
	return r.limiter.Reserve()
}

// UpdateFromResponse updates the rate limiter based on response headers.
// This allows dynamic adjustment based on server-reported limits.
func (r *RateLimiter) UpdateFromResponse(resp *http.Response) {
	info := ParseRateLimitHeaders(resp)
	if info == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.lastInfo = info

	// If we're running low on remaining requests, slow down
	if info.Remaining > 0 && info.Limit > 0 {
		// Calculate time until reset
		timeUntilReset := time.Until(info.Reset)
		if timeUntilReset > 0 {
			// Spread remaining requests over time until reset
			newRate := float64(info.Remaining) / timeUntilReset.Seconds()
			// Don't go below a minimum rate
			if newRate < 0.01 {
				newRate = 0.01
			}
			r.limiter.SetLimit(rate.Limit(newRate))
		}
	}
}

// Status returns the last known rate limit status from API headers.
func (r *RateLimiter) Status() *RateLimitInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.lastInfo == nil {
		return nil
	}

	// Return a copy
	return &RateLimitInfo{
		Limit:     r.lastInfo.Limit,
		Remaining: r.lastInfo.Remaining,
		Reset:     r.lastInfo.Reset,
	}
}

// SetLimit dynamically updates the rate limit.
func (r *RateLimiter) SetLimit(requestsPerSecond float64) {
	r.limiter.SetLimit(rate.Limit(requestsPerSecond))
}

// SetBurst dynamically updates the burst size.
func (r *RateLimiter) SetBurst(burst int) {
	r.limiter.SetBurst(burst)
}

// IsSandbox reports whether this rate limiter is configured for sandbox mode.
func (r *RateLimiter) IsSandbox() bool {
	return r.isSandbox
}

// Limit returns the current rate limit (requests per second).
func (r *RateLimiter) Limit() float64 {
	return float64(r.limiter.Limit())
}

// Burst returns the current burst size.
func (r *RateLimiter) Burst() int {
	return r.limiter.Burst()
}
