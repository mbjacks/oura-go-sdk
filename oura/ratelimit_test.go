package oura

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestParseRateLimitHeaders(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		expected *RateLimitInfo
	}{
		{
			name:     "nil response",
			headers:  nil,
			expected: nil,
		},
		{
			name: "all headers present",
			headers: map[string]string{
				"X-RateLimit-Limit":     "5000",
				"X-RateLimit-Remaining": "4999",
				"X-RateLimit-Reset":     "1704067200", // 2024-01-01 00:00:00 UTC
			},
			expected: &RateLimitInfo{
				Limit:     5000,
				Remaining: 4999,
				Reset:     time.Unix(1704067200, 0),
			},
		},
		{
			name: "partial headers",
			headers: map[string]string{
				"X-RateLimit-Limit": "5000",
			},
			expected: &RateLimitInfo{
				Limit: 5000,
			},
		},
		{
			name: "invalid values",
			headers: map[string]string{
				"X-RateLimit-Limit":     "invalid",
				"X-RateLimit-Remaining": "also-invalid",
			},
			expected: &RateLimitInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resp *http.Response
			if tt.headers != nil {
				resp = &http.Response{
					Header: make(http.Header),
				}
				for k, v := range tt.headers {
					resp.Header.Set(k, v)
				}
			}

			got := ParseRateLimitHeaders(resp)

			if tt.expected == nil {
				if got != nil {
					t.Errorf("ParseRateLimitHeaders() = %v, want nil", got)
				}
				return
			}

			if got.Limit != tt.expected.Limit {
				t.Errorf("Limit = %d, want %d", got.Limit, tt.expected.Limit)
			}
			if got.Remaining != tt.expected.Remaining {
				t.Errorf("Remaining = %d, want %d", got.Remaining, tt.expected.Remaining)
			}
			if !got.Reset.Equal(tt.expected.Reset) {
				t.Errorf("Reset = %v, want %v", got.Reset, tt.expected.Reset)
			}
		})
	}
}

func TestNewRateLimiter(t *testing.T) {
	t.Run("production", func(t *testing.T) {
		rl := NewRateLimiter(false)
		if rl.IsSandbox() {
			t.Error("IsSandbox() = true, want false")
		}
		// Production rate should be ~0.058 requests/second (5000/day)
		expectedRate := float64(ProductionDailyLimit) / 86400.0
		if rl.Limit() != expectedRate {
			t.Errorf("Limit() = %f, want %f", rl.Limit(), expectedRate)
		}
	})

	t.Run("sandbox", func(t *testing.T) {
		rl := NewRateLimiter(true)
		if !rl.IsSandbox() {
			t.Error("IsSandbox() = false, want true")
		}
		// Sandbox rate should be ~1.67 requests/second (100/minute)
		expectedRate := float64(SandboxMinuteLimit) / 60.0
		if rl.Limit() != expectedRate {
			t.Errorf("Limit() = %f, want %f", rl.Limit(), expectedRate)
		}
	})
}

func TestNewRateLimiterWithLimit(t *testing.T) {
	rl := NewRateLimiterWithLimit(10.0, 5)

	if rl.Limit() != 10.0 {
		t.Errorf("Limit() = %f, want 10.0", rl.Limit())
	}
	if rl.Burst() != 5 {
		t.Errorf("Burst() = %d, want 5", rl.Burst())
	}
}

func TestRateLimiter_Wait(t *testing.T) {
	rl := NewRateLimiterWithLimit(1000, 10) // High rate for fast testing
	ctx := context.Background()

	// Should not block with high rate
	start := time.Now()
	err := rl.Wait(ctx)
	elapsed := time.Since(start)

	if err != nil {
		t.Errorf("Wait() error = %v", err)
	}
	if elapsed > 100*time.Millisecond {
		t.Errorf("Wait() took %v, expected < 100ms", elapsed)
	}
}

func TestRateLimiter_WaitContextCanceled(t *testing.T) {
	rl := NewRateLimiterWithLimit(0.001, 1) // Very slow rate

	// Use up the burst
	rl.Allow()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := rl.Wait(ctx)
	if err != context.Canceled {
		t.Errorf("Wait() error = %v, want context.Canceled", err)
	}
}

func TestRateLimiter_Allow(t *testing.T) {
	rl := NewRateLimiterWithLimit(1000, 2)

	// Should allow burst
	if !rl.Allow() {
		t.Error("Allow() = false, want true (first)")
	}
	if !rl.Allow() {
		t.Error("Allow() = false, want true (second)")
	}
}

func TestRateLimiter_SetLimit(t *testing.T) {
	rl := NewRateLimiterWithLimit(1.0, 10)

	rl.SetLimit(5.0)
	if rl.Limit() != 5.0 {
		t.Errorf("Limit() = %f, want 5.0", rl.Limit())
	}
}

func TestRateLimiter_SetBurst(t *testing.T) {
	rl := NewRateLimiterWithLimit(1.0, 10)

	rl.SetBurst(20)
	if rl.Burst() != 20 {
		t.Errorf("Burst() = %d, want 20", rl.Burst())
	}
}

func TestRateLimiter_Status(t *testing.T) {
	rl := NewRateLimiter(false)

	// Initially nil
	if rl.Status() != nil {
		t.Error("Status() should be nil initially")
	}

	// Update from response
	resp := &http.Response{
		Header: make(http.Header),
	}
	resp.Header.Set("X-RateLimit-Limit", "5000")
	resp.Header.Set("X-RateLimit-Remaining", "4500")
	resp.Header.Set("X-RateLimit-Reset", "1704067200")

	rl.UpdateFromResponse(resp)

	status := rl.Status()
	if status == nil {
		t.Fatal("Status() should not be nil after update")
	}
	if status.Limit != 5000 {
		t.Errorf("Status().Limit = %d, want 5000", status.Limit)
	}
	if status.Remaining != 4500 {
		t.Errorf("Status().Remaining = %d, want 4500", status.Remaining)
	}
}

func TestRateLimiter_UpdateFromResponse_NilResponse(t *testing.T) {
	rl := NewRateLimiter(false)

	// Should not panic
	rl.UpdateFromResponse(nil)

	if rl.Status() != nil {
		t.Error("Status() should be nil after nil response update")
	}
}

func TestRateLimiter_Reserve(t *testing.T) {
	rl := NewRateLimiterWithLimit(1000, 10)

	r := rl.Reserve()
	if r == nil {
		t.Error("Reserve() returned nil")
	}

	// Reservation should be ready immediately with high rate
	if r.Delay() > time.Millisecond {
		t.Errorf("Reserve().Delay() = %v, want < 1ms", r.Delay())
	}
}

func TestRateLimiter_StatusReturnsCopy(t *testing.T) {
	rl := NewRateLimiter(false)

	resp := &http.Response{
		Header: make(http.Header),
	}
	resp.Header.Set("X-RateLimit-Limit", "5000")
	resp.Header.Set("X-RateLimit-Remaining", "4500")
	rl.UpdateFromResponse(resp)

	status1 := rl.Status()
	status1.Remaining = 9999

	status2 := rl.Status()
	if status2.Remaining == 9999 {
		t.Error("Status() should return a copy, not a reference")
	}
}
