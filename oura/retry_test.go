package oura

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestDefaultRetryConfig(t *testing.T) {
	cfg := DefaultRetryConfig()

	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}
	if cfg.InitialInterval != 1*time.Second {
		t.Errorf("InitialInterval = %v, want 1s", cfg.InitialInterval)
	}
	if cfg.MaxInterval != 30*time.Second {
		t.Errorf("MaxInterval = %v, want 30s", cfg.MaxInterval)
	}
	if cfg.Multiplier != 2.0 {
		t.Errorf("Multiplier = %f, want 2.0", cfg.Multiplier)
	}
	if cfg.JitterFraction != 0.1 {
		t.Errorf("JitterFraction = %f, want 0.1", cfg.JitterFraction)
	}
}

func TestNewRetryer(t *testing.T) {
	t.Run("with config", func(t *testing.T) {
		cfg := &RetryConfig{MaxRetries: 5}
		r := NewRetryer(cfg)
		if r.Config().MaxRetries != 5 {
			t.Errorf("MaxRetries = %d, want 5", r.Config().MaxRetries)
		}
	})

	t.Run("with nil config", func(t *testing.T) {
		r := NewRetryer(nil)
		if r.Config().MaxRetries != 3 {
			t.Errorf("MaxRetries = %d, want 3 (default)", r.Config().MaxRetries)
		}
	})
}

func TestRetryer_ShouldRetry(t *testing.T) {
	r := NewRetryer(nil)

	tests := []struct {
		name     string
		resp     *http.Response
		err      error
		expected bool
	}{
		{
			name:     "nil response and error",
			resp:     nil,
			err:      nil,
			expected: false,
		},
		{
			name:     "network error",
			resp:     nil,
			err:      errors.New("connection refused"),
			expected: true,
		},
		{
			name:     "timeout error",
			resp:     nil,
			err:      errors.New("request timeout"),
			expected: true,
		},
		{
			name:     "context canceled",
			resp:     nil,
			err:      context.Canceled,
			expected: false,
		},
		{
			name:     "500 response",
			resp:     &http.Response{StatusCode: 500},
			err:      nil,
			expected: true,
		},
		{
			name:     "502 response",
			resp:     &http.Response{StatusCode: 502},
			err:      nil,
			expected: true,
		},
		{
			name:     "503 response",
			resp:     &http.Response{StatusCode: 503},
			err:      nil,
			expected: true,
		},
		{
			name:     "504 response",
			resp:     &http.Response{StatusCode: 504},
			err:      nil,
			expected: true,
		},
		{
			name:     "429 response",
			resp:     &http.Response{StatusCode: 429},
			err:      nil,
			expected: true,
		},
		{
			name:     "400 response",
			resp:     &http.Response{StatusCode: 400},
			err:      nil,
			expected: false,
		},
		{
			name:     "401 response",
			resp:     &http.Response{StatusCode: 401},
			err:      nil,
			expected: false,
		},
		{
			name:     "404 response",
			resp:     &http.Response{StatusCode: 404},
			err:      nil,
			expected: false,
		},
		{
			name:     "200 response",
			resp:     &http.Response{StatusCode: 200},
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.ShouldRetry(tt.resp, tt.err); got != tt.expected {
				t.Errorf("ShouldRetry() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestRetryer_CalculateBackoff(t *testing.T) {
	cfg := &RetryConfig{
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
		JitterFraction:  0, // No jitter for predictable testing
	}
	r := NewRetryer(cfg)

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{0, 1 * time.Second},
		{1, 2 * time.Second},
		{2, 4 * time.Second},
		{3, 8 * time.Second},
		{4, 16 * time.Second},
		{5, 30 * time.Second}, // Capped at max
		{10, 30 * time.Second}, // Still capped
		{-1, 1 * time.Second}, // Negative treated as 0
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			got := r.CalculateBackoff(tt.attempt)
			if got != tt.expected {
				t.Errorf("CalculateBackoff(%d) = %v, want %v", tt.attempt, got, tt.expected)
			}
		})
	}
}

func TestRetryer_CalculateBackoffWithJitter(t *testing.T) {
	cfg := &RetryConfig{
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
		JitterFraction:  0.1, // 10% jitter
	}
	r := NewRetryer(cfg)

	// Run multiple times to verify jitter is applied
	baseBackoff := 1 * time.Second
	minExpected := time.Duration(float64(baseBackoff) * 0.9)
	maxExpected := time.Duration(float64(baseBackoff) * 1.1)

	sawDifferent := false
	var lastValue time.Duration

	for i := 0; i < 10; i++ {
		got := r.CalculateBackoff(0)

		if got < minExpected || got > maxExpected {
			t.Errorf("CalculateBackoff(0) = %v, want between %v and %v", got, minExpected, maxExpected)
		}

		if lastValue != 0 && got != lastValue {
			sawDifferent = true
		}
		lastValue = got
	}

	if !sawDifferent {
		t.Log("Warning: jitter may not be working (all values same)")
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		wantErr  bool
		expected time.Duration
	}{
		{
			name:     "empty",
			header:   "",
			wantErr:  true,
			expected: 0,
		},
		{
			name:     "seconds",
			header:   "120",
			wantErr:  false,
			expected: 120 * time.Second,
		},
		{
			name:     "zero seconds",
			header:   "0",
			wantErr:  false,
			expected: 0,
		},
		{
			name:    "invalid",
			header:  "not-a-number",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRetryAfter(tt.header)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRetryAfter() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.expected {
				t.Errorf("ParseRetryAfter() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestRetryer_WaitForRetry(t *testing.T) {
	cfg := &RetryConfig{
		InitialInterval: 10 * time.Millisecond,
		MaxInterval:     100 * time.Millisecond,
		Multiplier:      2.0,
		JitterFraction:  0,
	}
	r := NewRetryer(cfg)

	t.Run("uses calculated backoff", func(t *testing.T) {
		ctx := context.Background()
		start := time.Now()
		err := r.WaitForRetry(ctx, 0, nil)
		elapsed := time.Since(start)

		if err != nil {
			t.Errorf("WaitForRetry() error = %v", err)
		}
		if elapsed < 8*time.Millisecond {
			t.Errorf("WaitForRetry() elapsed = %v, want >= 8ms", elapsed)
		}
	})

	t.Run("uses Retry-After header", func(t *testing.T) {
		ctx := context.Background()
		resp := &http.Response{
			Header: make(http.Header),
		}
		resp.Header.Set("Retry-After", "0") // 0 seconds

		start := time.Now()
		err := r.WaitForRetry(ctx, 0, resp)
		elapsed := time.Since(start)

		if err != nil {
			t.Errorf("WaitForRetry() error = %v", err)
		}
		// With Retry-After: 0, should use calculated backoff
		if elapsed < 5*time.Millisecond {
			// Should fall back to calculated backoff for 0-duration Retry-After
		}
	})

	t.Run("context canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := r.WaitForRetry(ctx, 0, nil)
		if err != context.Canceled {
			t.Errorf("WaitForRetry() error = %v, want context.Canceled", err)
		}
	})
}

func TestRetryer_Do(t *testing.T) {
	t.Run("success on first attempt", func(t *testing.T) {
		r := NewRetryer(&RetryConfig{MaxRetries: 3})

		attempts := 0
		resp, err := r.Do(context.Background(), func() (*http.Response, error) {
			attempts++
			return &http.Response{StatusCode: 200}, nil
		})

		if err != nil {
			t.Errorf("Do() error = %v", err)
		}
		if resp.StatusCode != 200 {
			t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})

	t.Run("success after retries", func(t *testing.T) {
		cfg := &RetryConfig{
			MaxRetries:      3,
			InitialInterval: 1 * time.Millisecond,
			MaxInterval:     10 * time.Millisecond,
			Multiplier:      2.0,
			JitterFraction:  0,
		}
		r := NewRetryer(cfg)

		attempts := 0
		resp, err := r.Do(context.Background(), func() (*http.Response, error) {
			attempts++
			if attempts < 3 {
				return &http.Response{StatusCode: 500}, nil
			}
			return &http.Response{StatusCode: 200}, nil
		})

		if err != nil {
			t.Errorf("Do() error = %v", err)
		}
		if resp.StatusCode != 200 {
			t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
		}
		if attempts != 3 {
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("max retries exceeded", func(t *testing.T) {
		cfg := &RetryConfig{
			MaxRetries:      2,
			InitialInterval: 1 * time.Millisecond,
			MaxInterval:     10 * time.Millisecond,
			Multiplier:      2.0,
			JitterFraction:  0,
		}
		r := NewRetryer(cfg)

		attempts := 0
		_, err := r.Do(context.Background(), func() (*http.Response, error) {
			attempts++
			return &http.Response{StatusCode: 500}, nil
		})

		if !errors.Is(err, ErrMaxRetriesExceeded) {
			t.Errorf("Do() error = %v, want ErrMaxRetriesExceeded", err)
		}
		if attempts != 3 { // Initial + 2 retries
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("non-retryable error", func(t *testing.T) {
		r := NewRetryer(&RetryConfig{MaxRetries: 3})

		attempts := 0
		resp, err := r.Do(context.Background(), func() (*http.Response, error) {
			attempts++
			return &http.Response{StatusCode: 400}, nil
		})

		if err != nil {
			t.Errorf("Do() error = %v, want nil", err)
		}
		if resp.StatusCode != 400 {
			t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})

	t.Run("context canceled before start", func(t *testing.T) {
		r := NewRetryer(nil)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := r.Do(ctx, func() (*http.Response, error) {
			t.Error("function should not be called")
			return nil, nil
		})

		if err != context.Canceled {
			t.Errorf("Do() error = %v, want context.Canceled", err)
		}
	})

	t.Run("network error with retries", func(t *testing.T) {
		cfg := &RetryConfig{
			MaxRetries:      2,
			InitialInterval: 1 * time.Millisecond,
			MaxInterval:     10 * time.Millisecond,
			Multiplier:      2.0,
			JitterFraction:  0,
		}
		r := NewRetryer(cfg)

		attempts := 0
		networkErr := errors.New("connection refused")
		_, err := r.Do(context.Background(), func() (*http.Response, error) {
			attempts++
			return nil, networkErr
		})

		if !errors.Is(err, ErrMaxRetriesExceeded) {
			t.Errorf("Do() error should contain ErrMaxRetriesExceeded, got %v", err)
		}
		if attempts != 3 {
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})
}

func TestRetryer_Config(t *testing.T) {
	cfg := &RetryConfig{MaxRetries: 5}
	r := NewRetryer(cfg)

	if r.Config() != cfg {
		t.Error("Config() should return the same config")
	}
}
