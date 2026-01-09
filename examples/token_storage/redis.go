// Redis TokenStore implementation with TTL-based expiration.
//
// This implementation stores OAuth2 tokens in Redis as JSON-encoded values
// with automatic expiration based on the token's expiry time.
//
// Key Format:
//   oura:tokens:{userID}
//
// Value Format (JSON):
//   {
//       "access_token": "...",
//       "token_type": "Bearer",
//       "refresh_token": "...",
//       "expiry": "2025-01-08T10:00:00Z"
//   }
//
// Usage:
//
//	import (
//	    "github.com/redis/go-redis/v9"
//	)
//
//	// Connect to Redis
//	rdb := redis.NewClient(&redis.Options{
//	    Addr:     "localhost:6379",
//	    Password: "", // no password set
//	    DB:       0,  // use default DB
//	})
//
//	// Test connection
//	ctx := context.Background()
//	if err := rdb.Ping(ctx).Err(); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Create token store
//	store := NewRedisTokenStore(rdb, "oura:tokens")
//
//	// Use with Oura SDK
//	cfg := &oura.Config{
//	    ClientID:     "your_client_id",
//	    ClientSecret: "your_client_secret",
//	    RedirectURI:  "http://localhost:3000/callback",
//	    TokenStore:   store,
//	}
//
// Redis Configuration:
//
//	// Production configuration example
//	rdb := redis.NewClient(&redis.Options{
//	    Addr:         "redis.example.com:6379",
//	    Password:     os.Getenv("REDIS_PASSWORD"),
//	    DB:           0,
//	    MaxRetries:   3,
//	    DialTimeout:  5 * time.Second,
//	    ReadTimeout:  3 * time.Second,
//	    WriteTimeout: 3 * time.Second,
//	    PoolSize:     10,
//	    MinIdleConns: 5,
//	    // TLS configuration for secure connections
//	    TLSConfig: &tls.Config{
//	        MinVersion: tls.VersionTLS12,
//	    },
//	})
//
// Redis Cluster:
//
//	// For Redis Cluster deployments
//	rdb := redis.NewClusterClient(&redis.ClusterOptions{
//	    Addrs: []string{
//	        "redis-node1:6379",
//	        "redis-node2:6379",
//	        "redis-node3:6379",
//	    },
//	    Password:     os.Getenv("REDIS_PASSWORD"),
//	    DialTimeout:  5 * time.Second,
//	    ReadTimeout:  3 * time.Second,
//	    WriteTimeout: 3 * time.Second,
//	})
//
// Characteristics:
//   - Thread-safe: Yes (Redis handles concurrent access)
//   - Persistent: Configurable (depends on Redis persistence settings)
//   - Automatic expiration: Yes (TTL-based)
//   - Suitable for: Production, multi-instance deployments, distributed systems
//   - Scalability: Excellent (Redis Cluster support)
//   - Performance: Very fast (in-memory operations)
package token_storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/mbjacks/oura-sdk/oura"
)

// RedisTokenStore stores OAuth2 tokens in Redis with automatic TTL.
type RedisTokenStore struct {
	client    redis.UniversalClient
	keyPrefix string
}

// storedToken represents the token structure stored in Redis.
type storedToken struct {
	AccessToken  string    `json:"access_token"`
	TokenType    string    `json:"token_type"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
}

// NewRedisTokenStore creates a new Redis token store.
//
// Parameters:
//   - client: Redis client (can be *redis.Client, *redis.ClusterClient, or *redis.Ring)
//   - keyPrefix: Prefix for Redis keys (e.g., "oura:tokens")
//
// The keyPrefix is used to namespace the keys. The full key format is:
//   {keyPrefix}:{userID}
//
// Example:
//
//	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
//	store := NewRedisTokenStore(rdb, "oura:tokens")
//
// Using redis.UniversalClient allows this store to work with:
//   - Single Redis instance (*redis.Client)
//   - Redis Cluster (*redis.ClusterClient)
//   - Redis Ring (*redis.Ring)
//   - Redis Sentinel (*redis.SentinelClient)
func NewRedisTokenStore(client redis.UniversalClient, keyPrefix string) *RedisTokenStore {
	if keyPrefix == "" {
		keyPrefix = "oura:tokens"
	}

	return &RedisTokenStore{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// GetToken retrieves a token for a user from Redis.
//
// Returns ErrNoToken if no token exists for the user.
// The token is automatically unmarshaled from JSON.
//
// Thread Safety:
//   - Redis handles concurrent access
//   - Read operations are atomic
func (s *RedisTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
	key := s.key(userID)

	// Get token from Redis
	data, err := s.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, ErrNoToken
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get token from redis: %w", err)
	}

	// Unmarshal JSON
	var stored storedToken
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}

	return &oura.Token{
		AccessToken:  stored.AccessToken,
		TokenType:    stored.TokenType,
		RefreshToken: stored.RefreshToken,
		Expiry:       stored.Expiry,
	}, nil
}

// SaveToken saves a token for a user in Redis with automatic TTL.
//
// The token is marshaled to JSON and stored with a TTL based on the token's
// expiry time. If the token expires in less than 1 minute, a minimum TTL
// of 1 minute is used to avoid immediate expiration.
//
// Thread Safety:
//   - Redis handles concurrent access
//   - SET operations are atomic
func (s *RedisTokenStore) SaveToken(ctx context.Context, userID string, token *oura.Token) error {
	if token == nil {
		return ErrInvalidToken
	}

	key := s.key(userID)

	// Create stored representation
	stored := storedToken{
		AccessToken:  token.AccessToken,
		TokenType:    token.TokenType,
		RefreshToken: token.RefreshToken,
		Expiry:       token.Expiry,
	}

	// Marshal to JSON
	data, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	// Calculate TTL
	ttl := s.calculateTTL(token)

	// Save to Redis with TTL
	if err := s.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to save token to redis: %w", err)
	}

	return nil
}

// DeleteToken removes a token for a user from Redis.
//
// Returns nil if no token exists (idempotent operation).
//
// Thread Safety:
//   - Redis handles concurrent access
//   - DEL operations are atomic
func (s *RedisTokenStore) DeleteToken(ctx context.Context, userID string) error {
	key := s.key(userID)

	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete token from redis: %w", err)
	}

	return nil
}

// Count returns the number of tokens stored in Redis.
//
// Note: This uses KEYS pattern matching which can be slow on large datasets.
// For production monitoring, consider using Redis' INFO command or
// maintaining a separate counter.
//
// Useful for monitoring and debugging.
func (s *RedisTokenStore) Count(ctx context.Context) (int64, error) {
	pattern := s.keyPrefix + ":*"

	// Use SCAN instead of KEYS for better performance
	var count int64
	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		count++
	}

	if err := iter.Err(); err != nil {
		return 0, fmt.Errorf("failed to scan keys: %w", err)
	}

	return count, nil
}

// ListUserIDs returns a list of all user IDs that have tokens stored.
//
// Note: This uses SCAN which is suitable for production use.
// However, for very large datasets, consider paginating the results.
//
// Useful for administrative operations and monitoring.
func (s *RedisTokenStore) ListUserIDs(ctx context.Context) ([]string, error) {
	pattern := s.keyPrefix + ":*"

	var userIDs []string
	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		// Extract userID from key (remove prefix and colon)
		userID := key[len(s.keyPrefix)+1:]
		userIDs = append(userIDs, userID)
	}

	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan keys: %w", err)
	}

	return userIDs, nil
}

// Clear removes all tokens from Redis.
//
// WARNING: This uses KEYS pattern matching followed by DEL, which can be
// slow on large datasets. Use with caution in production.
//
// Useful for testing and administrative operations.
func (s *RedisTokenStore) Clear(ctx context.Context) error {
	pattern := s.keyPrefix + ":*"

	// Use SCAN for safety
	var keys []string
	iter := s.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("failed to scan keys: %w", err)
	}

	// Delete all keys in a pipeline for efficiency
	if len(keys) > 0 {
		pipe := s.client.Pipeline()
		for _, key := range keys {
			pipe.Del(ctx, key)
		}

		if _, err := pipe.Exec(ctx); err != nil {
			return fmt.Errorf("failed to delete keys: %w", err)
		}
	}

	return nil
}

// GetTTL returns the remaining TTL for a user's token.
//
// Returns 0 if the key doesn't exist or has no expiration.
// Returns a negative duration if the key has expired but hasn't been removed yet.
//
// Useful for monitoring and debugging.
func (s *RedisTokenStore) GetTTL(ctx context.Context, userID string) (time.Duration, error) {
	key := s.key(userID)

	ttl, err := s.client.TTL(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get TTL: %w", err)
	}

	return ttl, nil
}

// RefreshTTL extends the TTL of a user's token to match the token's expiry time.
//
// This is useful if you've updated the token's expiry time but haven't
// re-saved the entire token.
//
// Returns ErrNoToken if the token doesn't exist.
func (s *RedisTokenStore) RefreshTTL(ctx context.Context, userID string) error {
	// Get the token first to calculate correct TTL
	token, err := s.GetToken(ctx, userID)
	if err != nil {
		return err
	}

	key := s.key(userID)
	ttl := s.calculateTTL(token)

	if err := s.client.Expire(ctx, key, ttl).Err(); err != nil {
		return fmt.Errorf("failed to refresh TTL: %w", err)
	}

	return nil
}

// key generates the full Redis key for a user.
func (s *RedisTokenStore) key(userID string) string {
	return fmt.Sprintf("%s:%s", s.keyPrefix, userID)
}

// calculateTTL calculates the appropriate TTL for a token.
//
// If the token expires in less than 1 minute, returns 1 minute.
// If the token has no expiry, returns 0 (no expiration).
// Otherwise, returns the time until expiry plus a 1-minute buffer.
func (s *RedisTokenStore) calculateTTL(token *oura.Token) time.Duration {
	if token.Expiry.IsZero() {
		// No expiry set, don't set a TTL
		return 0
	}

	ttl := time.Until(token.Expiry)

	// Add a buffer to account for clock skew and give the SDK time to refresh
	// the token before it expires in Redis
	ttl += 1 * time.Minute

	// Ensure minimum TTL of 1 minute
	if ttl < 1*time.Minute {
		ttl = 1 * time.Minute
	}

	return ttl
}

// Ping checks if the Redis connection is alive.
//
// Useful for health checks and monitoring.
//
// Example:
//
//	if err := store.Ping(ctx); err != nil {
//	    log.Printf("Redis connection lost: %v", err)
//	}
func (s *RedisTokenStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

// Stats returns Redis connection statistics.
//
// Useful for monitoring connection pool health.
//
// Example:
//
//	stats := store.Stats()
//	log.Printf("Redis pool: hits=%d misses=%d timeouts=%d",
//	    stats.Hits, stats.Misses, stats.Timeouts)
func (s *RedisTokenStore) Stats() *redis.PoolStats {
	return s.client.PoolStats()
}
