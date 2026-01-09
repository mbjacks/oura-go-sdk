package oura

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// RetryConfig configures retry behavior for API requests.
type RetryConfig struct {
	// MaxRetries is the maximum number of retry attempts (default: 3).
	MaxRetries int

	// InitialInterval is the initial backoff duration (default: 1 second).
	InitialInterval time.Duration

	// MaxInterval is the maximum backoff duration (default: 30 seconds).
	MaxInterval time.Duration

	// Multiplier is the backoff multiplier (default: 2.0).
	Multiplier float64

	// JitterFraction is the jitter as a fraction of the interval (default: 0.1).
	// A value of 0.1 means ±10% jitter.
	JitterFraction float64
}

// DefaultRetryConfig returns the default retry configuration.
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxRetries:      3,
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
		JitterFraction:  0.1,
	}
}

// Retryer handles retry logic with exponential backoff and jitter.
// It is safe for concurrent use.
type Retryer struct {
	config *RetryConfig
	rng    *rand.Rand
	mu     sync.Mutex
}

// NewRetryer creates a new retryer with the given configuration.
// If config is nil, DefaultRetryConfig() is used.
func NewRetryer(config *RetryConfig) *Retryer {
	if config == nil {
		config = DefaultRetryConfig()
	}

	return &Retryer{
		config: config,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// ShouldRetry determines if an error or response should be retried.
func (r *Retryer) ShouldRetry(resp *http.Response, err error) bool {
	// Network errors are retryable
	if err != nil {
		return isRetryableError(err)
	}

	// Check response status code
	if resp != nil {
		return isRetryableStatusCode(resp.StatusCode)
	}

	return false
}

// isRetryableError checks if an error is retryable (network errors).
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Context errors are not retryable
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	// Use the existing IsRetryable function from errors.go
	return IsRetryable(err)
}

// CalculateBackoff computes the backoff duration for a given attempt number.
// Attempt numbers start at 0.
func (r *Retryer) CalculateBackoff(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}

	// Base exponential backoff: initialInterval * (multiplier ^ attempt)
	backoff := float64(r.config.InitialInterval) * math.Pow(r.config.Multiplier, float64(attempt))

	// Cap at max interval
	if backoff > float64(r.config.MaxInterval) {
		backoff = float64(r.config.MaxInterval)
	}

	// Add jitter: random value between -jitter and +jitter
	r.mu.Lock()
	jitterRange := backoff * r.config.JitterFraction
	jitter := (2*r.rng.Float64() - 1) * jitterRange // Random between -jitterRange and +jitterRange
	r.mu.Unlock()

	result := backoff + jitter
	if result < 0 {
		result = 0
	}

	return time.Duration(result)
}

// ParseRetryAfter parses the Retry-After header value.
// It can be either a number of seconds or an HTTP date.
func ParseRetryAfter(header string) (time.Duration, error) {
	if header == "" {
		return 0, errors.New("empty Retry-After header")
	}

	// Try parsing as seconds first
	if seconds, err := strconv.Atoi(header); err == nil {
		return time.Duration(seconds) * time.Second, nil
	}

	// Try parsing as HTTP date (RFC 1123)
	if t, err := time.Parse(time.RFC1123, header); err == nil {
		duration := time.Until(t)
		if duration < 0 {
			return 0, nil // Date is in the past
		}
		return duration, nil
	}

	// Try RFC 850 format
	if t, err := time.Parse(time.RFC850, header); err == nil {
		duration := time.Until(t)
		if duration < 0 {
			return 0, nil
		}
		return duration, nil
	}

	// Try ANSI C format
	if t, err := time.Parse(time.ANSIC, header); err == nil {
		duration := time.Until(t)
		if duration < 0 {
			return 0, nil
		}
		return duration, nil
	}

	return 0, errors.New("unable to parse Retry-After header")
}

// WaitForRetry waits for the appropriate backoff duration.
// If the response has a Retry-After header, it uses that instead.
// Returns an error if the context is canceled.
func (r *Retryer) WaitForRetry(ctx context.Context, attempt int, resp *http.Response) error {
	var waitDuration time.Duration

	// Check for Retry-After header
	if resp != nil {
		if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
			if parsed, err := ParseRetryAfter(retryAfter); err == nil && parsed > 0 {
				waitDuration = parsed
			}
		}
	}

	// Fall back to calculated backoff if no Retry-After
	if waitDuration == 0 {
		waitDuration = r.CalculateBackoff(attempt)
	}

	// Wait with context support
	select {
	case <-time.After(waitDuration):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// RetryFunc is a function that can be retried.
type RetryFunc func() (*http.Response, error)

// Do executes the function with retry logic.
// It returns the response from the first successful call or the last error.
func (r *Retryer) Do(ctx context.Context, fn RetryFunc) (*http.Response, error) {
	var lastResp *http.Response
	var lastErr error

	for attempt := 0; attempt <= r.config.MaxRetries; attempt++ {
		// Check context before each attempt
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Execute the function
		resp, err := fn()

		// Success - no error and successful status code
		if err == nil && resp != nil && !r.ShouldRetry(resp, nil) {
			return resp, nil
		}

		// Store for potential return
		lastResp = resp
		lastErr = err

		// Check if we should retry
		if !r.ShouldRetry(resp, err) {
			// Not a retryable error, return immediately
			return resp, err
		}

		// Don't wait after the last attempt
		if attempt < r.config.MaxRetries {
			if err := r.WaitForRetry(ctx, attempt, resp); err != nil {
				return nil, err
			}
		}
	}

	// All retries exhausted
	if lastErr != nil {
		return lastResp, errors.Join(ErrMaxRetriesExceeded, lastErr)
	}
	return lastResp, ErrMaxRetriesExceeded
}

// Config returns the retry configuration.
func (r *Retryer) Config() *RetryConfig {
	return r.config
}
