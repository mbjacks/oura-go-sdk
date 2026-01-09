# Token Storage Example

This example demonstrates how to use all three TokenStore implementations provided in the `token_storage` package.

## What It Does

The program demonstrates:

1. **Memory TokenStore** - Always runs, shows basic operations
2. **PostgreSQL TokenStore** - Runs if PostgreSQL is available, shows encryption
3. **Redis TokenStore** - Runs if Redis is available, shows TTL management

## Prerequisites

### For Memory Store (Required)
- None (always works)

### For PostgreSQL Store (Optional)
- PostgreSQL running on `localhost:5432`
- Database: `oura_test`
- Password: `test`

Quick start with Docker:
```bash
docker run -d -p 5432:5432 \
  -e POSTGRES_PASSWORD=test \
  -e POSTGRES_DB=oura_test \
  postgres:15
```

### For Redis Store (Optional)
- Redis running on `localhost:6379`

Quick start with Docker:
```bash
docker run -d -p 6379:6379 redis:7-alpine
```

## Running the Example

```bash
# Build and run
go run main.go
```

## Expected Output

### Memory Store
```
=== Memory TokenStore Example ===
✓ Saved token for user: user123
✓ Retrieved token:
  Access Token: sample_a...
  Token Type: Bearer
  Expires In: 23h59m59s
✓ Total tokens stored: 1
✓ Deleted token for user: user123
✓ Token successfully deleted (verified)
```

### PostgreSQL Store (if available)
```
=== PostgreSQL TokenStore Example ===
✓ Connected to PostgreSQL
✓ Generated encryption key (32 bytes)
✓ Created/verified table schema
✓ Saved encrypted token for user: pg_user123
✓ Retrieved and decrypted token:
  Access Token: encrypted...
  Token Type: Bearer
  Expires In: 23h59m59s
✓ Total tokens in database: 1
✓ Updated token (upsert)
✓ Deleted token for user: pg_user123
```

### Redis Store (if available)
```
=== Redis TokenStore Example ===
✓ Connected to Redis
✓ Created Redis token store
✓ Saved token for user: redis_user123
✓ Token TTL: 1h1m0s
✓ Retrieved token:
  Access Token: redis_ac...
  Token Type: Bearer
  Expires In: 59m59s
✓ Total tokens in Redis: 1
✓ User IDs: [redis_user123]
✓ Updated token
✓ Verified update: updated_...
✓ Deleted token for user: redis_user123
✓ Cleared all example tokens
```

## What Each Example Shows

### Memory Store
- Basic CRUD operations
- Token validation
- In-memory counting

### PostgreSQL Store
- Database connection
- Encryption key generation
- Table creation
- Encrypted storage
- Token retrieval with decryption
- Upsert operations (update existing)
- Token count queries

### Redis Store
- Redis connection
- JSON serialization
- TTL-based expiration
- Token retrieval
- TTL inspection
- User listing
- Token updates
- Cleanup operations

## Using with the Oura SDK

After running this example, you can integrate any store with the SDK:

```go
// Choose your store
store := token_storage.NewMemoryTokenStore()
// or
store, _ := token_storage.NewPostgresTokenStore(db, key)
// or
store := token_storage.NewRedisTokenStore(rdb, "oura:tokens")

// Use with SDK
cfg := &oura.Config{
    ClientID:     os.Getenv("OURA_CLIENT_ID"),
    ClientSecret: os.Getenv("OURA_CLIENT_SECRET"),
    RedirectURI:  "http://localhost:3000/callback",
    TokenStore:   store,
}

client, err := oura.NewClient(cfg)
```

## Troubleshooting

### PostgreSQL Connection Failed
- Verify PostgreSQL is running: `docker ps`
- Check connection string in `main.go`
- Verify password and database name
- Try connecting manually: `psql -h localhost -U postgres -d oura_test`

### Redis Connection Failed
- Verify Redis is running: `docker ps`
- Check Redis is accessible: `redis-cli ping`
- Verify address in `main.go`

### Build Errors
```bash
# Clean and rebuild
go clean
go mod tidy
go build
```

## Next Steps

- Review the implementation files in the parent directory
- Read the [main README](../README.md) for detailed comparisons
- Choose the best storage backend for your use case
- Implement your own TokenStore for other backends (MongoDB, DynamoDB, etc.)
