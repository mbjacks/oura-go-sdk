package oura

import (
	"context"
	"sync"
	"time"
)

// Token represents OAuth2 credentials for the Oura API.
type Token struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
}

// Valid reports whether t is non-nil, has an AccessToken, and is not expired.
func (t *Token) Valid() bool {
	return t != nil && t.AccessToken != "" && !t.Expired()
}

// Expired reports whether the token has expired.
// A token is considered expired if its expiry time is before the current time,
// with a small buffer (10 seconds) to account for clock skew.
func (t *Token) Expired() bool {
	if t == nil || t.Expiry.IsZero() {
		return false // No expiry set means token doesn't expire
	}
	// Add a 10-second buffer to avoid using a token that's about to expire
	return t.Expiry.Add(-10 * time.Second).Before(time.Now())
}

// CanRefresh reports whether the token has a refresh token available.
func (t *Token) CanRefresh() bool {
	return t != nil && t.RefreshToken != ""
}

// ExpiresIn returns the duration until the token expires.
// Returns 0 if the token is already expired or has no expiry.
func (t *Token) ExpiresIn() time.Duration {
	if t == nil || t.Expiry.IsZero() {
		return 0
	}
	d := time.Until(t.Expiry)
	if d < 0 {
		return 0
	}
	return d
}

// TokenStore is the interface for persisting OAuth2 tokens.
// Implementations must be safe for concurrent use by multiple goroutines.
type TokenStore interface {
	// GetToken retrieves the token for a user.
	// Returns ErrNoToken if no token exists for the user.
	GetToken(ctx context.Context, userID string) (*Token, error)

	// SaveToken persists a token for a user.
	// If a token already exists for the user, it will be replaced.
	SaveToken(ctx context.Context, userID string, token *Token) error

	// DeleteToken removes a token for a user.
	// Returns nil if no token exists for the user.
	DeleteToken(ctx context.Context, userID string) error
}

// MemoryTokenStore is an in-memory implementation of TokenStore.
// It is primarily intended for testing and development.
// For production use, implement TokenStore with persistent storage.
type MemoryTokenStore struct {
	mu     sync.RWMutex
	tokens map[string]*Token
}

// NewMemoryTokenStore creates a new in-memory token store.
func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{
		tokens: make(map[string]*Token),
	}
}

// GetToken retrieves the token for a user from memory.
func (s *MemoryTokenStore) GetToken(ctx context.Context, userID string) (*Token, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	token, ok := s.tokens[userID]
	if !ok {
		return nil, ErrNoToken
	}

	// Return a copy to prevent external modification
	return &Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}, nil
}

// SaveToken persists a token for a user in memory.
func (s *MemoryTokenStore) SaveToken(ctx context.Context, userID string, token *Token) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if token == nil {
		return ErrInvalidToken
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Store a copy to prevent external modification
	s.tokens[userID] = &Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}

	return nil
}

// DeleteToken removes a token for a user from memory.
func (s *MemoryTokenStore) DeleteToken(ctx context.Context, userID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tokens, userID)
	return nil
}

// Count returns the number of tokens stored (useful for testing).
func (s *MemoryTokenStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tokens)
}
