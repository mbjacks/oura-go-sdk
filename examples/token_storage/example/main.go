// Example program demonstrating all three TokenStore implementations.
//
// This program shows how to:
// - Use MemoryTokenStore for development
// - Use PostgresTokenStore with encryption
// - Use RedisTokenStore with TTL
//
// Run with:
//   go run main.go
//
// Prerequisites for full demo:
//   - PostgreSQL: docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=test postgres:15
//   - Redis: docker run -d -p 6379:6379 redis:7-alpine

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"

	"github.com/mbjacks/oura-sdk/examples/token_storage"
	"github.com/mbjacks/oura-sdk/oura"
)

func main() {
	ctx := context.Background()

	// Example 1: Memory TokenStore
	fmt.Println("=== Memory TokenStore Example ===")
	demoMemoryStore(ctx)
	fmt.Println()

	// Example 2: PostgreSQL TokenStore (requires PostgreSQL)
	fmt.Println("=== PostgreSQL TokenStore Example ===")
	if err := demoPostgresStore(ctx); err != nil {
		log.Printf("PostgreSQL demo skipped: %v", err)
		log.Println("Start PostgreSQL with: docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=test -e POSTGRES_DB=oura_test postgres:15")
	}
	fmt.Println()

	// Example 3: Redis TokenStore (requires Redis)
	fmt.Println("=== Redis TokenStore Example ===")
	if err := demoRedisStore(ctx); err != nil {
		log.Printf("Redis demo skipped: %v", err)
		log.Println("Start Redis with: docker run -d -p 6379:6379 redis:7-alpine")
	}
	fmt.Println()
}

func demoMemoryStore(ctx context.Context) {
	// Create memory store
	store := token_storage.NewMemoryTokenStore()

	// Create sample token
	token := &oura.Token{
		AccessToken:  "sample_access_token_12345",
		TokenType:    "Bearer",
		RefreshToken: "sample_refresh_token_67890",
		Expiry:       time.Now().Add(24 * time.Hour),
	}

	userID := "user123"

	// Save token
	if err := store.SaveToken(ctx, userID, token); err != nil {
		log.Fatalf("Failed to save token: %v", err)
	}
	fmt.Printf("✓ Saved token for user: %s\n", userID)

	// Retrieve token
	retrieved, err := store.GetToken(ctx, userID)
	if err != nil {
		log.Fatalf("Failed to get token: %v", err)
	}
	fmt.Printf("✓ Retrieved token:\n")
	fmt.Printf("  Access Token: %s\n", maskToken(retrieved.AccessToken))
	fmt.Printf("  Token Type: %s\n", retrieved.TokenType)
	fmt.Printf("  Expires In: %v\n", retrieved.ExpiresIn().Round(time.Second))

	// Show count
	fmt.Printf("✓ Total tokens stored: %d\n", store.Count())

	// Delete token
	if err := store.DeleteToken(ctx, userID); err != nil {
		log.Fatalf("Failed to delete token: %v", err)
	}
	fmt.Printf("✓ Deleted token for user: %s\n", userID)

	// Verify deletion
	_, err = store.GetToken(ctx, userID)
	if err == token_storage.ErrNoToken {
		fmt.Println("✓ Token successfully deleted (verified)")
	}
}

func demoPostgresStore(ctx context.Context) error {
	// Connect to PostgreSQL
	connStr := "postgres://postgres:test@localhost:5432/oura_test?sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer db.Close()

	// Test connection
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping: %w", err)
	}
	fmt.Println("✓ Connected to PostgreSQL")

	// Generate encryption key
	key, err := token_storage.GenerateEncryptionKey()
	if err != nil {
		return fmt.Errorf("failed to generate key: %w", err)
	}
	fmt.Printf("✓ Generated encryption key (%d bytes)\n", len(key))

	// Create store
	store, err := token_storage.NewPostgresTokenStore(db, key)
	if err != nil {
		return fmt.Errorf("failed to create store: %w", err)
	}

	// Create table
	if err := store.CreateTable(ctx); err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	fmt.Println("✓ Created/verified table schema")

	// Create sample token
	token := &oura.Token{
		AccessToken:  "encrypted_access_token_12345",
		TokenType:    "Bearer",
		RefreshToken: "encrypted_refresh_token_67890",
		Expiry:       time.Now().Add(24 * time.Hour),
	}

	userID := "pg_user123"

	// Save token
	if err := store.SaveToken(ctx, userID, token); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}
	fmt.Printf("✓ Saved encrypted token for user: %s\n", userID)

	// Retrieve token
	retrieved, err := store.GetToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}
	fmt.Printf("✓ Retrieved and decrypted token:\n")
	fmt.Printf("  Access Token: %s\n", maskToken(retrieved.AccessToken))
	fmt.Printf("  Token Type: %s\n", retrieved.TokenType)
	fmt.Printf("  Expires In: %v\n", retrieved.ExpiresIn().Round(time.Second))

	// Show count
	count, err := store.Count(ctx)
	if err != nil {
		return fmt.Errorf("failed to count: %w", err)
	}
	fmt.Printf("✓ Total tokens in database: %d\n", count)

	// Update token (upsert)
	token.AccessToken = "updated_access_token_99999"
	if err := store.SaveToken(ctx, userID, token); err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}
	fmt.Println("✓ Updated token (upsert)")

	// Delete token
	if err := store.DeleteToken(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	fmt.Printf("✓ Deleted token for user: %s\n", userID)

	return nil
}

func demoRedisStore(ctx context.Context) error {
	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		DB:   0,
	})
	defer rdb.Close()

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to ping: %w", err)
	}
	fmt.Println("✓ Connected to Redis")

	// Create store
	store := token_storage.NewRedisTokenStore(rdb, "oura:tokens:example")
	fmt.Println("✓ Created Redis token store")

	// Create sample token
	token := &oura.Token{
		AccessToken:  "redis_access_token_12345",
		TokenType:    "Bearer",
		RefreshToken: "redis_refresh_token_67890",
		Expiry:       time.Now().Add(1 * time.Hour),
	}

	userID := "redis_user123"

	// Save token
	if err := store.SaveToken(ctx, userID, token); err != nil {
		return fmt.Errorf("failed to save token: %w", err)
	}
	fmt.Printf("✓ Saved token for user: %s\n", userID)

	// Check TTL
	ttl, err := store.GetTTL(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get TTL: %w", err)
	}
	fmt.Printf("✓ Token TTL: %v\n", ttl.Round(time.Second))

	// Retrieve token
	retrieved, err := store.GetToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}
	fmt.Printf("✓ Retrieved token:\n")
	fmt.Printf("  Access Token: %s\n", maskToken(retrieved.AccessToken))
	fmt.Printf("  Token Type: %s\n", retrieved.TokenType)
	fmt.Printf("  Expires In: %v\n", retrieved.ExpiresIn().Round(time.Second))

	// Show count
	count, err := store.Count(ctx)
	if err != nil {
		return fmt.Errorf("failed to count: %w", err)
	}
	fmt.Printf("✓ Total tokens in Redis: %d\n", count)

	// List user IDs
	userIDs, err := store.ListUserIDs(ctx)
	if err != nil {
		return fmt.Errorf("failed to list users: %w", err)
	}
	fmt.Printf("✓ User IDs: %v\n", userIDs)

	// Update token
	token.AccessToken = "updated_redis_token_99999"
	if err := store.SaveToken(ctx, userID, token); err != nil {
		return fmt.Errorf("failed to update token: %w", err)
	}
	fmt.Println("✓ Updated token")

	// Verify update
	retrieved, err = store.GetToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get updated token: %w", err)
	}
	fmt.Printf("✓ Verified update: %s\n", maskToken(retrieved.AccessToken))

	// Delete token
	if err := store.DeleteToken(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}
	fmt.Printf("✓ Deleted token for user: %s\n", userID)

	// Cleanup
	if err := store.Clear(ctx); err != nil {
		return fmt.Errorf("failed to clear: %w", err)
	}
	fmt.Println("✓ Cleared all example tokens")

	return nil
}

// maskToken masks a token for display (shows first 8 chars + ...)
func maskToken(token string) string {
	if len(token) <= 8 {
		return token
	}
	return token[:8] + "..."
}
