package oura

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestToken_Valid(t *testing.T) {
	tests := []struct {
		name     string
		token    *Token
		expected bool
	}{
		{
			name:     "nil token",
			token:    nil,
			expected: false,
		},
		{
			name:     "empty access token",
			token:    &Token{AccessToken: ""},
			expected: false,
		},
		{
			name: "expired token",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(-1 * time.Hour),
			},
			expected: false,
		},
		{
			name: "valid token with future expiry",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(1 * time.Hour),
			},
			expected: true,
		},
		{
			name: "valid token no expiry",
			token: &Token{
				AccessToken: "test",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.Valid(); got != tt.expected {
				t.Errorf("Valid() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestToken_Expired(t *testing.T) {
	tests := []struct {
		name     string
		token    *Token
		expected bool
	}{
		{
			name:     "nil token",
			token:    nil,
			expected: false,
		},
		{
			name:     "zero expiry",
			token:    &Token{AccessToken: "test"},
			expected: false,
		},
		{
			name: "expired 1 hour ago",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(-1 * time.Hour),
			},
			expected: true,
		},
		{
			name: "expires in 1 hour",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(1 * time.Hour),
			},
			expected: false,
		},
		{
			name: "expires in 5 seconds (within buffer)",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(5 * time.Second),
			},
			expected: true, // Within 10-second buffer
		},
		{
			name: "expires in 15 seconds (outside buffer)",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(15 * time.Second),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.Expired(); got != tt.expected {
				t.Errorf("Expired() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestToken_CanRefresh(t *testing.T) {
	tests := []struct {
		name     string
		token    *Token
		expected bool
	}{
		{
			name:     "nil token",
			token:    nil,
			expected: false,
		},
		{
			name:     "empty refresh token",
			token:    &Token{AccessToken: "test", RefreshToken: ""},
			expected: false,
		},
		{
			name:     "has refresh token",
			token:    &Token{AccessToken: "test", RefreshToken: "refresh"},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.CanRefresh(); got != tt.expected {
				t.Errorf("CanRefresh() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestToken_ExpiresIn(t *testing.T) {
	tests := []struct {
		name        string
		token       *Token
		expectZero  bool
		expectRange [2]time.Duration // min, max expected duration
	}{
		{
			name:       "nil token",
			token:      nil,
			expectZero: true,
		},
		{
			name:       "zero expiry",
			token:      &Token{AccessToken: "test"},
			expectZero: true,
		},
		{
			name: "expired",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(-1 * time.Hour),
			},
			expectZero: true,
		},
		{
			name: "expires in 1 hour",
			token: &Token{
				AccessToken: "test",
				Expiry:      time.Now().Add(1 * time.Hour),
			},
			expectRange: [2]time.Duration{59 * time.Minute, 61 * time.Minute},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.token.ExpiresIn()
			if tt.expectZero {
				if got != 0 {
					t.Errorf("ExpiresIn() = %v, want 0", got)
				}
			} else {
				if got < tt.expectRange[0] || got > tt.expectRange[1] {
					t.Errorf("ExpiresIn() = %v, want between %v and %v", got, tt.expectRange[0], tt.expectRange[1])
				}
			}
		})
	}
}

func TestMemoryTokenStore_SaveAndGet(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	token := &Token{
		AccessToken:  "access123",
		TokenType:    "Bearer",
		RefreshToken: "refresh456",
		Expiry:       time.Now().Add(1 * time.Hour),
	}

	// Save token
	if err := store.SaveToken(ctx, "user1", token); err != nil {
		t.Fatalf("SaveToken() error = %v", err)
	}

	// Get token
	got, err := store.GetToken(ctx, "user1")
	if err != nil {
		t.Fatalf("GetToken() error = %v", err)
	}

	if got.AccessToken != token.AccessToken {
		t.Errorf("AccessToken = %q, want %q", got.AccessToken, token.AccessToken)
	}
	if got.RefreshToken != token.RefreshToken {
		t.Errorf("RefreshToken = %q, want %q", got.RefreshToken, token.RefreshToken)
	}
}

func TestMemoryTokenStore_GetNonExistent(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	_, err := store.GetToken(ctx, "nonexistent")
	if err != ErrNoToken {
		t.Errorf("GetToken() error = %v, want ErrNoToken", err)
	}
}

func TestMemoryTokenStore_Delete(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	token := &Token{AccessToken: "test"}
	store.SaveToken(ctx, "user1", token)

	if err := store.DeleteToken(ctx, "user1"); err != nil {
		t.Fatalf("DeleteToken() error = %v", err)
	}

	_, err := store.GetToken(ctx, "user1")
	if err != ErrNoToken {
		t.Errorf("GetToken() after delete error = %v, want ErrNoToken", err)
	}
}

func TestMemoryTokenStore_DeleteNonExistent(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	// Should not error when deleting non-existent token
	if err := store.DeleteToken(ctx, "nonexistent"); err != nil {
		t.Errorf("DeleteToken() error = %v, want nil", err)
	}
}

func TestMemoryTokenStore_Count(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	if store.Count() != 0 {
		t.Errorf("Count() = %d, want 0", store.Count())
	}

	store.SaveToken(ctx, "user1", &Token{AccessToken: "test1"})
	store.SaveToken(ctx, "user2", &Token{AccessToken: "test2"})

	if store.Count() != 2 {
		t.Errorf("Count() = %d, want 2", store.Count())
	}
}

func TestMemoryTokenStore_SaveNilToken(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	err := store.SaveToken(ctx, "user1", nil)
	if err != ErrInvalidToken {
		t.Errorf("SaveToken(nil) error = %v, want ErrInvalidToken", err)
	}
}

func TestMemoryTokenStore_ContextCanceled(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := store.GetToken(ctx, "user1")
	if err != context.Canceled {
		t.Errorf("GetToken() with canceled context error = %v, want context.Canceled", err)
	}

	err = store.SaveToken(ctx, "user1", &Token{AccessToken: "test"})
	if err != context.Canceled {
		t.Errorf("SaveToken() with canceled context error = %v, want context.Canceled", err)
	}

	err = store.DeleteToken(ctx, "user1")
	if err != context.Canceled {
		t.Errorf("DeleteToken() with canceled context error = %v, want context.Canceled", err)
	}
}

func TestMemoryTokenStore_ReturnsTokenCopy(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	token := &Token{AccessToken: "original"}
	store.SaveToken(ctx, "user1", token)

	// Modify original token
	token.AccessToken = "modified"

	// Retrieved token should have original value
	got, _ := store.GetToken(ctx, "user1")
	if got.AccessToken != "original" {
		t.Error("GetToken() should return a copy, not a reference")
	}

	// Modify retrieved token
	got.AccessToken = "modified2"

	// Get again should still have original value
	got2, _ := store.GetToken(ctx, "user1")
	if got2.AccessToken != "original" {
		t.Error("Modifying returned token should not affect stored token")
	}
}

func TestMemoryTokenStore_Concurrent(t *testing.T) {
	store := NewMemoryTokenStore()
	ctx := context.Background()

	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent writes
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			userID := "user" + string(rune('0'+i%10))
			store.SaveToken(ctx, userID, &Token{AccessToken: "token" + string(rune('0'+i))})
		}(i)
	}

	// Concurrent reads
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			userID := "user" + string(rune('0'+i%10))
			store.GetToken(ctx, userID)
		}(i)
	}

	wg.Wait()

	// Should have 10 unique users (user0-user9)
	if store.Count() > 10 {
		t.Errorf("Count() = %d, expected <= 10", store.Count())
	}
}
