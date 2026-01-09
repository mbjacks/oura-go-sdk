# Token Storage Implementations

This directory contains reference implementations of the `TokenStore` interface for different backend storage systems. Choose the implementation that best fits your application's requirements.

## Available Implementations

### 1. Memory (In-Memory)
File: `memory.go`

Simple in-memory storage using a map protected by a read-write mutex.

**Use this when:**
- Developing or testing
- Building a proof-of-concept
- Running a single-instance application with short runtime
- Tokens don't need to survive application restarts

**Don't use this when:**
- Running in production with multiple instances
- Tokens need to persist across restarts
- You need high availability

### 2. PostgreSQL (With Encryption)
File: `postgres.go`

Database-backed storage with AES-256-GCM encryption for sensitive fields.

**Use this when:**
- Running in production
- You need persistent storage
- You already use PostgreSQL
- You need strong encryption at rest
- You need ACID guarantees
- You want to leverage existing database infrastructure

**Don't use this when:**
- You need the absolute fastest performance (use Redis instead)
- Your application doesn't already use PostgreSQL
- You want automatic token expiration (requires manual cleanup)

### 3. Redis
File: `redis.go`

In-memory key-value storage with automatic TTL-based expiration.

**Use this when:**
- Running in production
- You need very fast performance
- You want automatic token expiration
- You're building a distributed system
- You need Redis Cluster support
- You already use Redis for caching/sessions

**Don't use this when:**
- You need ACID guarantees (Redis has different consistency models)
- You can't tolerate data loss (configure Redis persistence appropriately)
- You don't want to manage another infrastructure component

## Comparison Table

| Feature | Memory | PostgreSQL | Redis |
|---------|--------|------------|-------|
| **Performance** | Fastest | Fast | Very Fast |
| **Persistence** | ❌ No | ✅ Yes | ✅ Configurable |
| **Encryption** | ❌ No | ✅ Yes (AES-256-GCM) | ❌ No (use Redis TLS) |
| **Auto Expiration** | ❌ No | ❌ No (manual cleanup) | ✅ Yes (TTL) |
| **Multi-Instance** | ❌ No | ✅ Yes | ✅ Yes |
| **ACID Guarantees** | N/A | ✅ Yes | ⚠️ Limited |
| **Horizontal Scaling** | ❌ No | ⚠️ Read replicas | ✅ Redis Cluster |
| **Setup Complexity** | Low | Medium | Medium |
| **Operational Cost** | None | Medium | Low-Medium |
| **Best for** | Dev/Test | Production | Production |

## Implementation Details

### Memory TokenStore

```go
import "github.com/mbjacks/oura-sdk/examples/token_storage"

store := token_storage.NewMemoryTokenStore()

// Use with SDK
cfg := &oura.Config{
    ClientID:     "your_client_id",
    ClientSecret: "your_client_secret",
    RedirectURI:  "http://localhost:3000/callback",
    TokenStore:   store,
}
```

**Thread Safety:** Uses `sync.RWMutex` for safe concurrent access.

**Memory Management:** No automatic cleanup. Memory usage grows linearly with user count.

### PostgreSQL TokenStore

```go
import (
    "database/sql"
    _ "github.com/lib/pq"
    "github.com/mbjacks/oura-sdk/examples/token_storage"
)

// Connect to database
db, err := sql.Open("postgres",
    "postgres://user:pass@localhost/dbname?sslmode=require")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

// Set connection pool parameters
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)

// Generate or load encryption key
key, err := token_storage.GenerateEncryptionKey()
// Or load from environment:
// key, err := token_storage.EncryptionKeyFromBase64(os.Getenv("ENCRYPTION_KEY"))

// Create store
store, err := token_storage.NewPostgresTokenStore(db, key)
if err != nil {
    log.Fatal(err)
}

// Create table (one-time setup)
if err := store.CreateTable(context.Background()); err != nil {
    log.Fatal(err)
}

// Setup periodic cleanup of expired tokens
go func() {
    ticker := time.NewTicker(1 * time.Hour)
    for range ticker.C {
        count, err := store.CleanupExpiredTokens(context.Background())
        if err != nil {
            log.Printf("Cleanup failed: %v", err)
        } else {
            log.Printf("Cleaned up %d expired tokens", count)
        }
    }
}()
```

**Database Schema:**
```sql
CREATE TABLE oura_tokens (
    user_id VARCHAR(255) PRIMARY KEY,
    access_token_encrypted BYTEA NOT NULL,
    token_type VARCHAR(50) NOT NULL,
    refresh_token_encrypted BYTEA NOT NULL,
    expiry TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_oura_tokens_expiry ON oura_tokens(expiry);
```

**Encryption:** AES-256-GCM encryption for `access_token` and `refresh_token` fields.

**Key Management:**
- Generate: `token_storage.GenerateEncryptionKey()`
- Store securely: Environment variables, AWS KMS, HashiCorp Vault, etc.
- Rotate periodically for security

### Redis TokenStore

```go
import (
    "github.com/redis/go-redis/v9"
    "github.com/mbjacks/oura-sdk/examples/token_storage"
)

// Single instance
rdb := redis.NewClient(&redis.Options{
    Addr:         "localhost:6379",
    Password:     os.Getenv("REDIS_PASSWORD"),
    DB:           0,
    MaxRetries:   3,
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolSize:     10,
    MinIdleConns: 5,
})

// Or Redis Cluster
rdb := redis.NewClusterClient(&redis.ClusterOptions{
    Addrs: []string{
        "redis-node1:6379",
        "redis-node2:6379",
        "redis-node3:6379",
    },
    Password: os.Getenv("REDIS_PASSWORD"),
})

// Test connection
ctx := context.Background()
if err := rdb.Ping(ctx).Err(); err != nil {
    log.Fatal(err)
}

// Create store
store := token_storage.NewRedisTokenStore(rdb, "oura:tokens")

// Health check
if err := store.Ping(ctx); err != nil {
    log.Printf("Redis connection error: %v", err)
}
```

**Key Format:** `oura:tokens:{userID}`

**TTL Management:** Automatically set based on token expiry + 1 minute buffer.

**Persistence:** Configure Redis persistence (RDB or AOF) based on your durability requirements.

## Security Considerations

### All Implementations

1. **Transport Security:**
   - Use TLS for database connections
   - Use SSL/TLS for Redis connections
   - Never transmit tokens over unencrypted connections

2. **Access Control:**
   - Limit database/Redis access to application servers only
   - Use strong passwords
   - Implement least-privilege access

3. **Monitoring:**
   - Log token operations (without logging token values)
   - Monitor for unusual access patterns
   - Set up alerts for failed operations

### PostgreSQL-Specific

1. **Encryption Key Management:**
   ```go
   // ❌ DON'T: Hardcode keys
   key := []byte("my-secret-key-12345678901234567890")

   // ✅ DO: Load from secure source
   key, err := token_storage.EncryptionKeyFromBase64(os.Getenv("ENCRYPTION_KEY"))

   // ✅ BETTER: Use KMS
   key, err := kms.GetEncryptionKey("oura-token-encryption-key")
   ```

2. **Key Rotation:**
   - Plan for periodic key rotation
   - Implement dual-write during rotation period
   - Test rotation procedure before production

3. **Database Security:**
   - Enable SSL mode: `sslmode=require`
   - Use connection pooling
   - Limit user permissions to only the `oura_tokens` table

### Redis-Specific

1. **Network Security:**
   ```go
   rdb := redis.NewClient(&redis.Options{
       Addr: "redis.example.com:6379",
       TLSConfig: &tls.Config{
           MinVersion: tls.VersionTLS12,
       },
   })
   ```

2. **Authentication:**
   - Always use passwords in production
   - Use ACLs (Redis 6+) to limit command access

3. **Persistence:**
   - Configure RDB snapshots: `save 900 1` (at least one write in 15 minutes)
   - Or enable AOF: `appendonly yes`
   - Consider hybrid: RDB + AOF

## Migration Guide

### Migrating Between Storage Backends

When migrating from one storage backend to another, follow this process:

#### 1. Dual-Write Phase

Write to both old and new stores:

```go
type DualTokenStore struct {
    primary   oura.TokenStore  // New store
    secondary oura.TokenStore  // Old store
}

func (d *DualTokenStore) SaveToken(ctx context.Context, userID string, token *oura.Token) error {
    // Write to primary (new store)
    if err := d.primary.SaveToken(ctx, userID, token); err != nil {
        return err
    }

    // Best-effort write to secondary (old store)
    // Don't fail if secondary write fails
    _ = d.secondary.SaveToken(ctx, userID, token)

    return nil
}

func (d *DualTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
    // Read from primary first
    token, err := d.primary.GetToken(ctx, userID)
    if err == nil {
        return token, nil
    }

    // Fallback to secondary
    token, err = d.secondary.GetToken(ctx, userID)
    if err != nil {
        return nil, err
    }

    // Backfill primary with token from secondary
    _ = d.primary.SaveToken(ctx, userID, token)

    return token, nil
}

func (d *DualTokenStore) DeleteToken(ctx context.Context, userID string) error {
    // Delete from both stores
    err1 := d.primary.DeleteToken(ctx, userID)
    err2 := d.secondary.DeleteToken(ctx, userID)

    if err1 != nil {
        return err1
    }
    return err2
}
```

#### 2. Backfill Existing Data

Migrate existing tokens from old to new store:

```go
func MigrateTokens(ctx context.Context, oldStore, newStore oura.TokenStore) error {
    // This assumes both stores implement ListUserIDs()
    // Adjust based on your implementation

    userIDs := oldStore.ListUserIDs() // Implementation-specific

    for _, userID := range userIDs {
        token, err := oldStore.GetToken(ctx, userID)
        if err != nil {
            log.Printf("Failed to get token for user %s: %v", userID, err)
            continue
        }

        if err := newStore.SaveToken(ctx, userID, token); err != nil {
            log.Printf("Failed to save token for user %s: %v", userID, err)
            continue
        }

        log.Printf("Migrated token for user %s", userID)
    }

    return nil
}
```

#### 3. Read-from-Primary Phase

After backfill is complete, read only from primary:

```go
func (d *DualTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
    // Only read from primary now
    return d.primary.GetToken(ctx, userID)
}
```

#### 4. Switch to Primary Only

Once you're confident the migration is complete, switch to using only the new store.

### Example: Memory to PostgreSQL

```go
// Phase 1: Setup
memStore := token_storage.NewMemoryTokenStore()
pgStore, err := token_storage.NewPostgresTokenStore(db, key)
if err != nil {
    log.Fatal(err)
}

// Phase 2: Backfill
userIDs := memStore.ListUserIDs()
for _, userID := range userIDs {
    token, err := memStore.GetToken(ctx, userID)
    if err != nil {
        continue
    }
    if err := pgStore.SaveToken(ctx, userID, token); err != nil {
        log.Printf("Failed to migrate user %s: %v", userID, err)
    }
}

// Phase 3: Switch
cfg.TokenStore = pgStore
```

### Example: PostgreSQL to Redis

```go
// Phase 1: Setup
pgStore, _ := token_storage.NewPostgresTokenStore(db, key)
redisStore := token_storage.NewRedisTokenStore(rdb, "oura:tokens")

// Phase 2: Backfill using SQL query
rows, err := db.Query("SELECT user_id FROM oura_tokens")
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

for rows.Next() {
    var userID string
    if err := rows.Scan(&userID); err != nil {
        continue
    }

    token, err := pgStore.GetToken(ctx, userID)
    if err != nil {
        continue
    }

    if err := redisStore.SaveToken(ctx, userID, token); err != nil {
        log.Printf("Failed to migrate user %s: %v", userID, err)
    }
}

// Phase 3: Switch
cfg.TokenStore = redisStore
```

## Testing

### Unit Testing

Each implementation should be tested with the same test suite:

```go
func TestTokenStore(t *testing.T, store oura.TokenStore) {
    ctx := context.Background()
    userID := "test-user-123"

    // Test GetToken on non-existent user
    _, err := store.GetToken(ctx, userID)
    if err != ErrNoToken {
        t.Errorf("Expected ErrNoToken, got %v", err)
    }

    // Test SaveToken
    token := &oura.Token{
        AccessToken:  "access",
        TokenType:    "Bearer",
        RefreshToken: "refresh",
        Expiry:       time.Now().Add(1 * time.Hour),
    }

    if err := store.SaveToken(ctx, userID, token); err != nil {
        t.Fatalf("SaveToken failed: %v", err)
    }

    // Test GetToken
    retrieved, err := store.GetToken(ctx, userID)
    if err != nil {
        t.Fatalf("GetToken failed: %v", err)
    }

    if retrieved.AccessToken != token.AccessToken {
        t.Errorf("AccessToken mismatch: got %s, want %s",
            retrieved.AccessToken, token.AccessToken)
    }

    // Test DeleteToken
    if err := store.DeleteToken(ctx, userID); err != nil {
        t.Fatalf("DeleteToken failed: %v", err)
    }

    // Verify deletion
    _, err = store.GetToken(ctx, userID)
    if err != ErrNoToken {
        t.Errorf("Expected ErrNoToken after deletion, got %v", err)
    }
}
```

### Integration Testing

Test with real backends in CI/CD:

```yaml
# docker-compose.yml for testing
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_PASSWORD: test
      POSTGRES_DB: oura_test
    ports:
      - "5432:5432"

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
```

## Performance Benchmarks

Approximate performance characteristics (single operation, local deployment):

| Operation | Memory | PostgreSQL | Redis |
|-----------|--------|------------|-------|
| GetToken | ~0.1µs | ~1-5ms | ~0.5-2ms |
| SaveToken | ~0.1µs | ~2-10ms | ~0.5-2ms |
| DeleteToken | ~0.1µs | ~1-5ms | ~0.5-2ms |

**Notes:**
- Memory is fastest but not persistent
- PostgreSQL times include encryption/decryption
- Redis times are for local instance (network adds latency)
- Production performance depends on hardware, network, and configuration

## Monitoring and Observability

### Metrics to Track

1. **Operation Latency:**
   - GetToken duration
   - SaveToken duration
   - DeleteToken duration

2. **Error Rates:**
   - Connection errors
   - Timeout errors
   - Validation errors

3. **Resource Usage:**
   - Memory usage (Memory store)
   - Connection pool stats (PostgreSQL)
   - Redis memory usage

4. **Business Metrics:**
   - Active tokens count
   - Token refresh rate
   - Expired tokens (PostgreSQL)

### Example Monitoring

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    tokenOpDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "oura_token_operation_duration_seconds",
            Help: "Duration of token store operations",
        },
        []string{"operation", "status"},
    )
)

func init() {
    prometheus.MustRegister(tokenOpDuration)
}

type MonitoredTokenStore struct {
    store oura.TokenStore
}

func (m *MonitoredTokenStore) GetToken(ctx context.Context, userID string) (*oura.Token, error) {
    start := time.Now()
    token, err := m.store.GetToken(ctx, userID)

    status := "success"
    if err != nil {
        status = "error"
    }

    tokenOpDuration.WithLabelValues("get", status).Observe(time.Since(start).Seconds())
    return token, err
}
```

## Additional Resources

- [Oura OAuth2 Documentation](https://cloud.ouraring.com/docs/authentication)
- [PostgreSQL Security Best Practices](https://www.postgresql.org/docs/current/security.html)
- [Redis Security Guide](https://redis.io/docs/management/security/)
- [Go database/sql Tutorial](https://go.dev/doc/database/sql)
- [Redis Go Client Documentation](https://redis.uptrace.dev/)
