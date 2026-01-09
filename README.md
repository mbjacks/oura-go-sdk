# Oura Go SDK

[![Go Version](https://img.shields.io/badge/go-%3E%3D1.21-blue)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/mbjacks/oura-go-sdk.svg)](https://pkg.go.dev/github.com/mbjacks/oura-go-sdk)

A comprehensive Go SDK for the [Oura Ring API v2](https://cloud.ouraring.com/docs), providing easy access to health and fitness data with built-in OAuth2 authentication, rate limiting, automatic token refresh, and webhook support.

## Features

- ✅ **Full OAuth2 Support** - Complete authorization code flow with PKCE support
- ✅ **Automatic Token Management** - Built-in token refresh and storage abstraction
- ✅ **Rate Limiting** - Automatic rate limit handling with configurable retry logic
- ✅ **Webhook Support** - Signature verification and payload parsing for real-time events
- ✅ **Batch Operations** - Efficient concurrent data fetching with progress tracking
- ✅ **Complete API Coverage** - All Oura API v2 endpoints (Daily, Sessions, Sleep, Heart Rate, etc.)
- ✅ **Production Ready** - Thread-safe, context-aware, comprehensive error handling
- ✅ **Flexible Token Storage** - Pluggable storage backends (Memory, PostgreSQL, Redis)
- ✅ **Type Safety** - Strongly-typed API with full Go struct definitions

## Installation

```bash
go get github.com/mbjacks/oura-go-sdk
```

## Quick Start

```go
package main

import (
    "context"
    "log"

    "github.com/mbjacks/oura-go-sdk/oura"
)

func main() {
    // Configure client with OAuth2 credentials
    cfg := &oura.Config{
        ClientID:     "your_client_id",
        ClientSecret: "your_client_secret",
        RedirectURI:  "http://localhost:3000/callback",
        TokenStore:   oura.NewMemoryTokenStore(),
    }

    client, err := oura.NewClient(cfg)
    if err != nil {
        log.Fatal(err)
    }

    // Fetch daily sleep data
    ctx := context.Background()
    params := oura.DateRangeParams{
        StartDate: "2025-01-01",
        EndDate:   "2025-01-07",
    }

    sleep, err := client.GetDailySleep(ctx, "user_id", params)
    if err != nil {
        log.Fatal(err)
    }

    // Process sleep data
    for _, day := range sleep.Data {
        log.Printf("Date: %s, Score: %d", day.Day, *day.Score)
    }
}
```

## Authentication

The SDK uses OAuth2 for authentication. You'll need to register your application at [cloud.ouraring.com/oauth/applications](https://cloud.ouraring.com/oauth/applications).

### OAuth2 Flow

```go
// 1. Generate authorization URL
authURL := client.AuthCodeURL("random-state-string")
// Redirect user to authURL

// 2. Exchange authorization code for tokens
token, err := client.Exchange(ctx, userID, authorizationCode)
if err != nil {
    log.Fatal(err)
}

// 3. Tokens are automatically stored and refreshed
// You can now make API calls for this user
```

### OAuth2 with PKCE

```go
// Generate authorization URL with PKCE
authURL, pkce, err := client.AuthCodeURLWithPKCE("state")
if err != nil {
    log.Fatal(err)
}

// Store pkce.Verifier securely (e.g., in session)
// After user authorizes, exchange code with verifier
token, err := client.ExchangeWithPKCE(ctx, userID, code, pkce.Verifier)
```

For a complete OAuth2 server implementation, see [examples/oauth_server](examples/oauth_server).

## Usage Examples

### Fetching Daily Data

```go
// Get daily activity
params := oura.DateRangeParams{
    StartDate: "2025-01-01",
    EndDate:   "2025-01-07",
}

activity, err := client.GetDailyActivity(ctx, userID, params)
if err != nil {
    log.Fatal(err)
}

for _, day := range activity.Data {
    fmt.Printf("Steps: %d, Calories: %d\n",
        day.Steps, day.ActiveCalories)
}
```

### Pagination

```go
// Fetch with pagination
params := oura.DateRangeParams{
    StartDate:  "2025-01-01",
    EndDate:    "2025-12-31",
}

var allSleep []oura.DailySleep

for {
    resp, err := client.GetDailySleep(ctx, userID, params)
    if err != nil {
        log.Fatal(err)
    }

    allSleep = append(allSleep, resp.Data...)

    if resp.NextToken == nil {
        break
    }

    params.NextToken = *resp.NextToken
}

fmt.Printf("Fetched %d days of sleep data\n", len(allSleep))
```

### Batch Operations

```go
// Fetch all data types for a specific date concurrently
date := time.Now()
opts := &oura.BatchOptions{
    MaxWorkers: 5,
    ProgressFunc: func(completed, total int) {
        fmt.Printf("Progress: %d/%d\n", completed, total)
    },
}

snapshot, err := client.GetUserSnapshot(ctx, userID, date, opts)
if err != nil {
    log.Fatal(err)
}

// Access all data types
if snapshot.Sleep != nil {
    fmt.Printf("Sleep score: %d\n", *snapshot.Sleep.Score)
}
if snapshot.Activity != nil {
    fmt.Printf("Activity score: %d\n", *snapshot.Activity.Score)
}
if snapshot.Readiness != nil {
    fmt.Printf("Readiness score: %d\n", *snapshot.Readiness.Score)
}
```

### Webhook Handling

```go
// Create webhook handler
handler := oura.NewWebhookHandler("your_webhook_secret")

// In your HTTP handler
func handleWebhook(w http.ResponseWriter, r *http.Request) {
    payload, err := handler.HandleWebhook(r)
    if err != nil {
        http.Error(w, "Invalid webhook", http.StatusUnauthorized)
        return
    }

    // Process webhook event
    fmt.Printf("Event: %s, User: %s\n",
        payload.EventType, payload.UserID)

    w.WriteHeader(http.StatusOK)
}
```

For complete webhook server example, see [examples/webhook_server](examples/webhook_server).

### Time-Series Data

```go
// Get heart rate data with 5-minute resolution
params := oura.DateTimeRangeParams{
    StartDatetime: "2025-01-07T00:00:00",
    EndDatetime:   "2025-01-07T23:59:59",
}

heartRate, err := client.GetHeartRate(ctx, userID, params)
if err != nil {
    log.Fatal(err)
}

for _, hr := range heartRate.Data {
    fmt.Printf("%s: %d bpm\n", hr.Timestamp, hr.BPM)
}
```

## API Coverage

### Daily Data Endpoints

| Endpoint | Method | Status |
|----------|--------|--------|
| Daily Activity | `GetDailyActivity` | ✅ Implemented |
| Daily Readiness | `GetDailyReadiness` | ✅ Implemented |
| Daily Sleep | `GetDailySleep` | ✅ Implemented |
| Daily SpO2 | `GetDailySpO2` | ✅ Implemented |
| Daily Stress | `GetDailyStress` | ✅ Implemented |
| Daily Resilience | `GetDailyResilience` | ✅ Implemented |
| Daily Cardiovascular Age | `GetDailyCardiovascularAge` | ✅ Implemented |

### Time-Series Endpoints

| Endpoint | Method | Status |
|----------|--------|--------|
| Heart Rate | `GetHeartRate` | ✅ Implemented |
| HRV | `GetHRV` | ✅ Implemented |

### Session Endpoints

| Endpoint | Method | Status |
|----------|--------|--------|
| Sleep Sessions | `GetSleepSessions` | ✅ Implemented |
| Sleep Session | `GetSleepSession` | ✅ Implemented |
| Rest Mode Period | `GetRestModePeriod` | ✅ Implemented |
| Ring Configuration | `GetRingConfiguration` | ✅ Implemented |
| Tag | `GetTag` | ✅ Implemented |
| Workout | `GetWorkout` | ✅ Implemented |

### Enhanced Tag Endpoints

| Endpoint | Method | Status |
|----------|--------|--------|
| Enhanced Tags | `GetEnhancedTags` | ✅ Implemented |

### Webhook Endpoints

| Endpoint | Method | Status |
|----------|--------|--------|
| List Subscriptions | `ListWebhookSubscriptions` | ✅ Implemented |
| Create Subscription | `CreateWebhookSubscription` | ✅ Implemented |
| Update Subscription | `UpdateWebhookSubscription` | ✅ Implemented |
| Delete Subscription | `DeleteWebhookSubscription` | ✅ Implemented |
| Renew Subscription | `RenewWebhookSubscription` | ✅ Implemented |

### Personal Info Endpoint

| Endpoint | Method | Status |
|----------|--------|--------|
| Personal Info | `GetPersonalInfo` | ✅ Implemented |

### Batch Operations

| Operation | Method | Status |
|-----------|--------|--------|
| User Snapshot | `GetUserSnapshot` | ✅ Implemented |
| Multi-Date Sleep | `BatchGetDailySleepRanges` | ✅ Implemented |
| Historical Sync | `SyncHistoricalData` | ✅ Implemented |

## Advanced Features

### Rate Limiting

The SDK automatically handles rate limiting:

```go
cfg := &oura.Config{
    // ... other config
    RetryConfig: &oura.RetryConfig{
        MaxRetries:      3,
        InitialInterval: 1 * time.Second,
        MaxInterval:     30 * time.Second,
        Multiplier:      2.0,
    },
}

// Rate limit status
status := client.RateLimitStatus()
fmt.Printf("Remaining: %d/%d\n",
    status.Remaining, status.Limit)
```

### Concurrency Control

```go
cfg := &oura.Config{
    // ... other config
    MaxConcurrentRequests: 10, // Limit concurrent API calls
}
```

### Token Storage

The SDK supports pluggable token storage. Choose the implementation that fits your needs:

**Memory (Development/Testing)**
```go
store := oura.NewMemoryTokenStore()
```

**PostgreSQL (Production with Encryption)**
```go
store, err := token_storage.NewPostgresTokenStore(db, encryptionKey)
```

**Redis (Production with TTL)**
```go
store := token_storage.NewRedisTokenStore(rdb, "oura:tokens")
```

See [examples/token_storage](examples/token_storage) for complete implementations.

### Debug Mode

```go
cfg := &oura.Config{
    // ... other config
    Debug: true, // Enable request/response logging
}
```

## Configuration

Complete configuration options:

```go
type Config struct {
    // OAuth2 credentials (required)
    ClientID     string
    ClientSecret string
    RedirectURI  string
    Scopes       []string

    // Token storage (required)
    TokenStore TokenStore

    // HTTP client (optional, uses default if nil)
    HTTPClient *http.Client

    // API base URL (optional, uses production if empty)
    BaseURL string

    // Rate limiting and retry configuration
    RetryConfig           *RetryConfig
    MaxConcurrentRequests int  // Default: 10
    Sandbox              bool  // Use sandbox rate limits

    // Logging
    Logger *log.Logger
    Debug  bool
}
```

### Default Values

- `BaseURL`: `https://api.ouraring.com`
- `HTTPClient`: 30-second timeout
- `RetryConfig`: Exponential backoff with 3 retries
- `MaxConcurrentRequests`: 10
- `Scopes`: `["email", "personal", "daily"]`

## Error Handling

### API Errors

```go
sleep, err := client.GetDailySleep(ctx, userID, params)
if err != nil {
    if apiErr, ok := err.(*oura.APIError); ok {
        fmt.Printf("API error: %s (status %d)\n",
            apiErr.Message, apiErr.StatusCode)
    }
    return err
}
```

### Rate Limit Errors

```go
// Check if error is retryable
if oura.IsRetryableError(err) {
    // Will be retried automatically by SDK
}

// Check rate limit status before making requests
status := client.RateLimitStatus()
if status.Remaining == 0 {
    wait := time.Until(status.Reset)
    fmt.Printf("Rate limited, reset in: %v\n", wait)
}
```

### Token Errors

```go
_, err := client.GetDailySleep(ctx, userID, params)
if errors.Is(err, oura.ErrTokenExpired) {
    // Token expired and refresh failed
    // User needs to re-authenticate
}
```

## Examples

The [examples](examples) directory contains complete working examples:

| Example | Description |
|---------|-------------|
| [oauth_server](examples/oauth_server) | Complete OAuth2 server with web UI |
| [webhook_server](examples/webhook_server) | Webhook receiver with signature verification |
| [concurrent_fetch](examples/concurrent_fetch) | Concurrent data fetching patterns |
| [token_storage](examples/token_storage) | Storage backend implementations |

## Testing

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

Run tests with race detector:
```bash
go test -race ./...
```

## Project Structure

```
.
├── oura/                  # Core SDK package
│   ├── client.go          # Main client implementation
│   ├── oauth.go           # OAuth2 flow
│   ├── token.go           # Token management
│   ├── rate_limiter.go    # Rate limiting
│   ├── retry.go           # Retry logic
│   ├── webhooks.go        # Webhook endpoints
│   ├── webhook_handler.go # Webhook verification
│   ├── batch.go           # Batch operations
│   ├── models.go          # API response types
│   └── errors.go          # Error types
├── examples/              # Example applications
│   ├── oauth_server/      # OAuth2 server example
│   ├── webhook_server/    # Webhook handler example
│   ├── concurrent_fetch/  # Batch operations example
│   └── token_storage/     # Storage implementations
└── docs/                  # Documentation
    ├── ARCHITECTURE.md    # Architecture overview
    └── API_REFERENCE.md   # Complete API reference
```

## Documentation

- [Architecture Overview](docs/ARCHITECTURE.md) - Design decisions and component overview
- [API Reference](docs/API_REFERENCE.md) - Complete method documentation
- [Oura API Documentation](https://cloud.ouraring.com/docs) - Official API docs

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

### Development Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/mbjacks/oura-sdk.git
   cd oura-sdk
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Run tests:
   ```bash
   go test ./...
   ```

4. Run examples:
   ```bash
   cd examples/oauth_server
   go run main.go
   ```

### Reporting Issues

Please report issues at [github.com/mbjacks/oura-sdk/issues](https://github.com/mbjacks/oura-sdk/issues)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built for the [Oura Ring API v2](https://cloud.ouraring.com/docs)
- Inspired by the official API documentation and community feedback

## Disclaimer

This is an unofficial SDK and is not affiliated with or endorsed by Oura Health Oy. Oura and Oura Ring are trademarks of Oura Health Oy.
