// Package token_storage provides reference implementations of the TokenStore interface
// for different backend storage systems.
//
// This file contains the MemoryTokenStore implementation, which stores tokens in memory
// using a simple map protected by a read-write mutex.
//
// Usage:
//
//	store := NewMemoryTokenStore()
//
//	cfg := &oura.Config{
//	    ClientID:     "your_client_id",
//	    ClientSecret: "your_client_secret",
//	    RedirectURI:  "http://localhost:3000/callback",
//	    TokenStore:   store,
//	}
//
//	client, err := oura.NewClient(cfg)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// Characteristics:
//   - Thread-safe: Yes (using sync.RWMutex)
//   - Persistent: No (tokens lost on restart)
//   - Suitable for: Development, testing, single-instance applications with short runtime
//   - Not suitable for: Production, multi-instance deployments, long-running applications
package token_storage

import (
	"context"
	"errors"
	"sync"

	"github.com/mbjacks/oura-sdk/oura"
)

var (
	// ErrNoToken is returned when no token exists for a user.
	ErrNoToken = errors.New("no token found for user")

	// ErrInvalidToken is returned when attempting to save a nil token.
	ErrInvalidToken = errors.New("invalid token")
)

// MemoryTokenStore is an in-memory implementation of oura.TokenStore.
//
// It stores tokens in a map protected by a read-write mutex, making it safe
// for concurrent access. However, tokens are lost when the application restarts.
//
// This implementation is ideal for:
//   - Development and testing
//   - Short-lived applications
//   - Single-user demos
//   - Situations where token persistence is not required
//
// Thread Safety:
//   - All methods are safe for concurrent use by multiple goroutines
//   - Uses sync.RWMutex for read-write locking
//   - Returns copies of tokens to prevent external modification
//
// Memory Characteristics:
//   - O(1) lookup, insert, and delete operations
//   - Memory usage grows linearly with the number of users
//   - No automatic cleanup of expired tokens
//   - No memory limits (grows unbounded with user count)
type MemoryTokenStore struct {
	mu     sync.RWMutex
	tokens map[string]*oura.Token
}

// NewMemoryTokenStore creates a new in-memory token store.
//
// The store is initialized with an empty map and is immediately ready for use.
// No configuration is required.
//
// Example:
//
//	store := NewMemoryTokenStore()
//
//	// Store a token
//	token := &oura.Token{
//	    AccessToken:  "access_token_here",
//	    TokenType:    "Bearer",
//	    RefreshToken: "refresh_token_here",
//	    Expiry:       time.Now().Add(24 * time.Hour),
//	}
//	err := store.SaveToken(context.Background(), "user123", token)
//
//	// Retrieve a token
//	retrieved, err := store.GetToken(context.Background(), "user123")
//
//	// Delete a token
//	err = store.DeleteToken(context.Background(), "user123")
func NewMemoryTokenStore() *MemoryTokenStore {
	return &MemoryTokenStore{
		tokens: make(map[string]*oura.Token),
	}
}

// GetToken retrieves the token for a user from memory.
//
// Returns ErrNoToken if no token exists for the specified user.
// Returns a copy of the token to prevent external modification.
//
// Context Handling:
//   - Returns immediately if the context is already cancelled
//   - Does not perform any blocking operations
//
// Thread Safety:
//   - Acquires a read lock during the operation
//   - Multiple GetToken calls can execute concurrently
//   - Blocks if a write lock is held (SaveToken or DeleteToken)
func (s *MemoryTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
	// Check context first to fail fast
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
	return &oura.Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}, nil
}

// SaveToken persists a token for a user in memory.
//
// If a token already exists for the user, it will be replaced.
// Returns ErrInvalidToken if the provided token is nil.
//
// Context Handling:
//   - Returns immediately if the context is already cancelled
//   - Does not perform any blocking operations
//
// Thread Safety:
//   - Acquires a write lock during the operation
//   - Blocks other SaveToken, DeleteToken, and GetToken calls
//   - Stores a copy of the token to prevent external modification
func (s *MemoryTokenStore) SaveToken(ctx context.Context, userID string, token *oura.Token) error {
	// Check context first to fail fast
	if err := ctx.Err(); err != nil {
		return err
	}

	if token == nil {
		return ErrInvalidToken
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Store a copy to prevent external modification
	s.tokens[userID] = &oura.Token{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}

	return nil
}

// DeleteToken removes a token for a user from memory.
//
// Returns nil if no token exists for the user (idempotent operation).
//
// Context Handling:
//   - Returns immediately if the context is already cancelled
//   - Does not perform any blocking operations
//
// Thread Safety:
//   - Acquires a write lock during the operation
//   - Blocks other SaveToken, DeleteToken, and GetToken calls
func (s *MemoryTokenStore) DeleteToken(ctx context.Context, userID string) error {
	// Check context first to fail fast
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tokens, userID)
	return nil
}

// Count returns the number of tokens currently stored in memory.
//
// This method is useful for:
//   - Testing and debugging
//   - Monitoring memory usage
//   - Tracking active users
//
// Thread Safety:
//   - Acquires a read lock during the operation
//   - Can execute concurrently with other GetToken calls
func (s *MemoryTokenStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tokens)
}

// ListUserIDs returns a list of all user IDs that have tokens stored.
//
// This method is useful for:
//   - Administrative operations
//   - Bulk token refresh
//   - Cleanup operations
//
// Thread Safety:
//   - Acquires a read lock during the operation
//   - Returns a snapshot of user IDs at the time of the call
//
// Note: The returned slice is a snapshot. Concurrent modifications
// will not be reflected in the returned slice.
func (s *MemoryTokenStore) ListUserIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userIDs := make([]string, 0, len(s.tokens))
	for userID := range s.tokens {
		userIDs = append(userIDs, userID)
	}

	return userIDs
}

// Clear removes all tokens from the store.
//
// This method is useful for:
//   - Testing (cleanup between tests)
//   - Administrative operations (mass logout)
//
// Thread Safety:
//   - Acquires a write lock during the operation
//   - Blocks all other operations until complete
func (s *MemoryTokenStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create a new map rather than deleting entries
	// This is more efficient for large maps
	s.tokens = make(map[string]*oura.Token)
}
