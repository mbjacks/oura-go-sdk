# Initial Data Sync Example

This example demonstrates how to perform an initial historical data sync for a new Oura user using batch operations.

## What This Example Shows

1. **Historical Data Sync** - Fetch 30 days of data efficiently
2. **Batch Operations** - Use concurrent requests with worker pools
3. **Progress Tracking** - Monitor sync progress with callbacks
4. **Data Export** - Save fetched data to JSON files
5. **Error Handling** - Gracefully handle partial failures

## Prerequisites

1. **Completed OAuth Flow**: You must have valid access and refresh tokens
   - **Recommended**: Run the `oauth_flow` example first to obtain tokens
     - After completing OAuth, the tokens will be displayed on the callback page
     - Click "Copy to Clipboard" to copy all tokens at once
     - Or check the console output for the token values
   - Alternative: Use the Oura API playground to get tokens manually

2. **Valid Credentials**: Client ID, client secret, and user tokens

## Setup

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and add your credentials and tokens:
   ```env
   CLIENT_ID=your_client_id_here
   CLIENT_SECRET=your_client_secret_here
   REDIRECT_URI=http://localhost:8080/callback

   # Tokens from OAuth flow
   ACCESS_TOKEN=your_access_token_here
   REFRESH_TOKEN=your_refresh_token_here

   # User identifier
   USER_ID=demo-user
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Running the Example

```bash
go run main.go
```

Expected output:
```
=== Oura Initial Data Sync ===
Syncing last 30 days of data
Date range: 2024-12-07 to 2025-01-06
Client initialized successfully

--- Starting Historical Sync ---
Progress: 1/18 (5.6%)
Progress: 2/18 (11.1%)
Progress: 3/18 (16.7%)
...
Progress: 18/18 (100.0%)
Historical sync completed successfully!

Sync completed in 2.5s

--- Fetching and Saving Data ---
Fetching sleep data...
Fetched 30 sleep records
Saved sleep data to ./data/sleep.json
Fetching activity data...
Fetched 30 activity records
Saved activity data to ./data/activity.json
...

=== Sync Complete ===
Total time: 5.2s
Data saved to: ./data
Total API requests: 72 (estimate)
```

## Output

Data is saved to the `./data` directory in JSON format:

```
./data/
├── sleep.json        # Daily sleep summaries
├── activity.json     # Daily activity data
├── readiness.json    # Daily readiness scores
└── heartrate.json    # Heart rate time series
```

## How It Works

### 1. Client Initialization

```go
// Create client with stored tokens
client, userID, err := initClient()

// The client automatically loads tokens from environment
// and will refresh them if expired
```

### 2. Historical Sync with Progress

```go
// Configure batch options
opts := &oura.BatchOptions{
    MaxWorkers: 5,     // Limit to 5 concurrent requests
    FailFast:   false, // Continue even if some requests fail
    ProgressFunc: func(completed, total int) {
        percent := float64(completed) / float64(total) * 100
        log.Printf("Progress: %d/%d (%.1f%%)", completed, total, percent)
    },
}

// Sync last 30 days of data
err = client.SyncHistoricalData(ctx, userID, startDate, endDate, dataTypes, opts)
```

The sync operation:
- Splits the 30-day range into 7-day chunks
- Fetches each chunk concurrently (up to MaxWorkers)
- Calls ProgressFunc after each chunk completes
- Respects API rate limits automatically

### 3. Fetch and Save Data

```go
// Fetch all sleep data (handles pagination automatically)
sleepData, err := client.GetAllDailySleep(ctx, userID, params)

// Save to JSON file
saveJSON("./data/sleep.json", sleepData)
```

## Configuration Options

### Sync Duration

Modify `syncDays` constant to change how many days to sync:
```go
const syncDays = 30  // Change to 90 for 90 days, etc.
```

### Data Types

Modify `dataTypes` to sync different data:
```go
dataTypes := []string{
    "sleep",
    "activity",
    "readiness",
    "spo2",      // Add SpO2 data
    "stress",    // Add stress data
}
```

### Concurrency

Adjust `MaxWorkers` to control concurrent requests:
```go
opts := &oura.BatchOptions{
    MaxWorkers: 10,  // More workers = faster (but higher API load)
}
```

## Performance

With default settings (5 workers, 30 days):
- **Sync Time**: ~2-5 seconds
- **API Requests**: ~18-24 requests (depends on data types)
- **Data Volume**: Varies by user activity

The SDK automatically:
- Batches requests into 7-day chunks
- Limits concurrent requests to avoid rate limits
- Retries failed requests with exponential backoff
- Handles pagination transparently

## Error Handling

The example handles errors gracefully:

```go
opts := &oura.BatchOptions{
    FailFast: false,  // Continue even if some requests fail
}

// Partial failures are logged but don't stop the sync
if err := fetchAndSaveSleep(...); err != nil {
    log.Printf("Warning: Failed to save sleep data: %v", err)
    // Continues to next data type
}
```

## Production Considerations

For production use:

1. **Token Management**:
   - Store tokens in a database, not environment variables
   - Implement proper token refresh logic
   - Handle token expiration gracefully

2. **Data Storage**:
   - Save to a database instead of JSON files
   - Implement incremental sync (only fetch new data)
   - Add data validation and deduplication

3. **Error Handling**:
   - Implement retry logic with exponential backoff
   - Log errors to monitoring service
   - Send alerts for sync failures

4. **Progress Tracking**:
   - Update database with sync progress
   - Show progress to users in real-time
   - Track which data types were synced

5. **Rate Limiting**:
   - Monitor API usage
   - Implement backoff if approaching limits
   - Schedule syncs during off-peak hours

## Troubleshooting

### "Missing tokens"
- Complete the OAuth flow first (see `oauth_flow` example)
- Verify tokens are set in `.env` file

### "Token expired" errors
- The SDK should refresh tokens automatically
- Ensure REFRESH_TOKEN is valid
- Check that CLIENT_ID and CLIENT_SECRET are correct

### Slow sync performance
- Increase MaxWorkers (but watch rate limits)
- Reduce the date range
- Check network connection

### "Rate limit exceeded"
- Reduce MaxWorkers
- Add delays between requests
- Contact Oura for higher rate limits

## Next Steps

After syncing initial data:
- Set up incremental sync to fetch only new data
- Implement webhooks to receive real-time updates
- Build analytics on the synced data
- Create data visualizations
