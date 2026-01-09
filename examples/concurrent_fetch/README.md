# Concurrent Fetch Example

This example demonstrates efficient patterns for fetching data for multiple users concurrently using the Oura SDK.

## Features

- ✅ Worker pool pattern for concurrent API requests
- ✅ Progress tracking with real-time updates
- ✅ Performance comparison: sequential vs concurrent
- ✅ Formatted table output using `text/tabwriter`
- ✅ Error handling and result aggregation
- ✅ Batch operations demonstration

## Prerequisites

- Go 1.21 or later
- Oura OAuth2 application ([register one here](https://cloud.ouraring.com/oauth/applications))
  - You'll need the Client ID and Client Secret
  - OAuth2 tokens for your test users (must be stored before running this example)

## Setup

1. **Install dependencies**:
   ```bash
   go mod download
   ```

2. **Configure environment variables**:
   ```bash
   cp .env.example .env
   ```

   Edit `.env` and set:
   - `OURA_CLIENT_ID`: Your OAuth2 client ID
   - `OURA_CLIENT_SECRET`: Your OAuth2 client secret
   - `OURA_REDIRECT_URI`: Your OAuth2 redirect URI (must match your app registration)
   - `USER_IDS`: Comma-separated list of Oura user IDs (obtain from OAuth flow)

   **Note**: This example assumes you've already completed the OAuth2 flow and have valid access tokens stored for all users. The SDK's `MemoryTokenStore` is used here for simplicity, but in production you should use a persistent token store.

## Running

```bash
go run main.go
```

## What It Does

The example runs three demonstrations:

### 1. Single User Snapshot

Fetches today's snapshot for a single user to establish baseline performance.

### 2. Sequential vs Concurrent Fetch

Compares the performance of fetching data sequentially versus concurrently:

- **Sequential**: Fetches data one user at a time
- **Concurrent**: Uses a worker pool to fetch multiple users in parallel

The output shows:
- Duration for each approach
- Number of successful/failed requests
- Requests per second
- Speedup factor

### 3. Batch Sleep Data Fetch

Demonstrates the pattern for batch fetching sleep data across multiple users and date ranges.

## Example Output

```
=== Oura SDK Concurrent Fetch Example ===

1. Single User Snapshot
------------------------
Metric          Value
------          -----
Date            2025-01-07
Duration        245ms
Readiness Score 85
Sleep Score     78
Activity Score  92

2. Sequential vs Concurrent Fetch
----------------------------------
Fetching data for 10 users sequentially...
Fetching data for 10 users concurrently (workers: 5)...
Progress: 10/10 (100.0%)

Approach     Duration  Successful  Failed  Requests/sec
--------     --------  ----------  ------  ------------
Sequential   2.45s     10          0       4.08
Concurrent   520ms     10          0       19.23

Speedup      4.71x

Detailed Results (Concurrent):
User ID       Duration  Status  Readiness  Sleep  Activity
-------       --------  ------  ---------  -----  --------
user-1        245ms     ✓       85         78     92
user-2        198ms     ✓       82         81     88
user-3        267ms     ✓       79         85     90
...

3. Batch Sleep Data Fetch
-------------------------
Fetching sleep data for 10 users (2024-12-31 to 2025-01-07)...

User ID    Days  Avg Score  Avg Duration
-------    ----  ---------  ------------
user-1     7     82         7h 24m
user-2     7     78         7h 12m
...
```

## Configuration

### Worker Count

Adjust the number of concurrent workers by changing the `workerCount` constant:

```go
const (
    // Number of concurrent workers
    workerCount = 5
)
```

**Recommendations**:
- Start with 5-10 workers
- Respect API rate limits
- Monitor performance and adjust

### User IDs

Set multiple user IDs in `.env`:

```bash
USER_IDS=user1,user2,user3,user4,user5
```

**Important**: These should be actual Oura user IDs obtained during the OAuth2 authorization flow, not arbitrary identifiers.

## Performance Considerations

### Rate Limiting

The Oura API has rate limits. When fetching for many users:

- Use appropriate worker pool sizes (5-10 workers recommended)
- Implement exponential backoff for rate limit errors
- Consider batch endpoints when available

### Error Handling

The example demonstrates:
- Per-request error tracking
- Graceful degradation (continues on individual failures)
- Result aggregation with success/failure counts

### Progress Tracking

Real-time progress updates help with:
- Long-running operations visibility
- User experience during bulk fetches
- Debugging and monitoring

## Customization

### Fetch Different Data Types

Replace `GetUserSnapshot` with other SDK methods:

```go
// Sleep data
params := oura.DateRangeParams{StartDate: "2025-01-01", EndDate: "2025-01-07"}
sleep, err := client.GetDailySleep(ctx, userID, params)

// Activity data
activity, err := client.GetDailyActivity(ctx, userID, params)

// Readiness data
readiness, err := client.GetDailyReadiness(ctx, userID, params)
```

### Adjust Date Ranges

Modify the date range for historical data:

```go
// Last 30 days
endDate := time.Now()
startDate := endDate.AddDate(0, 0, -30)
```

### Custom Result Processing

Add your own processing logic:

```go
for _, result := range results {
    if result.Success && result.Data != nil {
        // Your custom processing
        processData(result.Data)
    }
}
```

## Best Practices

1. **Respect Rate Limits**: Don't overwhelm the API with too many concurrent requests
2. **Handle Errors Gracefully**: Individual failures shouldn't stop the entire batch
3. **Monitor Progress**: Provide feedback for long-running operations
4. **Use Context**: Pass context for cancellation and timeout support
5. **Optimize Worker Count**: Balance between performance and API limits

## OAuth2 Flow

This example uses OAuth2 for authentication. Before running this example, you need to:

1. Register your application at https://cloud.ouraring.com/oauth/applications
2. Complete the OAuth2 authorization flow to obtain access and refresh tokens for each user
3. Store the tokens for each user (the example uses an in-memory store)

For a complete OAuth2 implementation example, see the `oauth_server` example in this repository.

## Troubleshooting

### "OURA_CLIENT_ID environment variable is required"
Make sure you've created a `.env` file and set your OAuth2 credentials. You need to register an OAuth2 application at https://cloud.ouraring.com/oauth/applications.

### "USER_IDS environment variable is required"
Set the `USER_IDS` in your `.env` file to a comma-separated list of Oura user IDs. These are obtained during the OAuth2 authorization flow for each user.

### Rate Limit Errors
If you see rate limit errors:
- Reduce `workerCount`
- Add delays between batches
- Implement exponential backoff

### Slow Performance
If concurrent fetch is slow:
- Check network latency
- Verify worker count is appropriate
- Look for errors in results

## Learn More

- [Oura OAuth2 Documentation](https://cloud.ouraring.com/docs/authentication)
- [Oura API Documentation](https://cloud.ouraring.com/docs)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [Worker Pool Pattern](https://gobyexample.com/worker-pools)
