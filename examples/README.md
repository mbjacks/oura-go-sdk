# Oura SDK Examples

This directory contains working examples demonstrating how to use the Oura Go SDK.

## Quick Start: Complete Workflow

### Step 1: Get OAuth Tokens

Run the OAuth flow example to obtain access and refresh tokens:

```bash
cd oauth_flow

# Set up your credentials
cp .env.example .env
# Edit .env and add your CLIENT_ID, CLIENT_SECRET, REDIRECT_URI

# Run the OAuth server
go run main.go
```

Then in your browser:
1. Visit `http://localhost:8080/login`
2. Authorize the application
3. **Copy the tokens** from the callback page (click "Copy to Clipboard")

The tokens will also be printed in the console output:

```
=== Tokens for initial_sync example ===
Add these to examples/initial_sync/.env:
ACCESS_TOKEN=eyJhbGc...
REFRESH_TOKEN=eyJhbGc...
TOKEN_EXPIRY=2025-01-07T12:34:56Z
USER_ID=demo-user
=========================================
```

### Step 2: Sync Historical Data

Use the tokens from Step 1 to sync your historical data:

```bash
cd ../initial_sync

# Set up configuration
cp .env.example .env
# Edit .env and paste the tokens from Step 1
# Add your CLIENT_ID and CLIENT_SECRET as well

# Run the sync
go run main.go
```

The sync will:
- Fetch last 30 days of data
- Show real-time progress
- Save data to `./data/*.json` files

## Examples Overview

### 1. OAuth Flow (`oauth_flow/`)

**What it demonstrates:**
- Complete OAuth2 flow with PKCE
- Token storage and management
- Making authenticated API requests

**Key features:**
- Web-based UI for easy testing
- Automatic token refresh
- PKCE security
- Token extraction for other examples

[→ Read full documentation](oauth_flow/README.md)

### 2. Initial Sync (`initial_sync/`)

**What it demonstrates:**
- Historical data synchronization
- Batch operations with concurrency
- Progress tracking
- Data export to JSON

**Key features:**
- Syncs 30 days of data efficiently
- Concurrent requests with worker pools
- Real-time progress updates
- Saves to JSON files

[→ Read full documentation](initial_sync/README.md)

## Common Questions

### How do I get tokens for initial_sync?

Run the `oauth_flow` example first. After completing OAuth:
1. Tokens are displayed on the callback page
2. Click "Copy to Clipboard"
3. Paste into `initial_sync/.env`

Alternatively, check the console output for the token values.

### Where do I get CLIENT_ID and CLIENT_SECRET?

1. Go to https://cloud.ouraring.com/oauth/applications
2. Create a new OAuth application
3. Set the redirect URI to `http://localhost:8080/callback`
4. Copy your CLIENT_ID and CLIENT_SECRET

### Can I use these examples in production?

These examples are for demonstration and learning. For production:
- Use persistent token storage (database, not MemoryTokenStore)
- Implement proper session management
- Add comprehensive error handling
- Use HTTPS
- Implement rate limiting
- Add monitoring and logging

See the "Production Considerations" section in each example's README.

### How do I sync more than 30 days?

Edit `examples/initial_sync/main.go`:

```go
const syncDays = 90  // Change from 30 to 90 days
```

### How do I sync different data types?

Edit the `dataTypes` slice in `initial_sync/main.go`:

```go
dataTypes := []string{
    "sleep",
    "activity",
    "readiness",
    "spo2",       // Add SpO2
    "stress",     // Add stress
}
```

Available data types:
- `sleep` - Daily sleep summaries
- `activity` - Daily activity metrics
- `readiness` - Daily readiness scores
- `spo2` - Blood oxygen saturation
- `stress` - Daily stress levels

## Troubleshooting

### "Missing authorization code"
- Ensure redirect URI matches exactly in Oura console and .env
- Check CLIENT_ID is correct

### "Failed to exchange code"
- Verify CLIENT_SECRET is correct
- PKCE verifier must be from the same OAuth session

### "Token expired"
- The SDK refreshes tokens automatically
- Ensure REFRESH_TOKEN is valid
- Check CLIENT_ID and CLIENT_SECRET

### Sync is slow
- Increase MaxWorkers in BatchOptions (default: 5)
- Check your network connection
- Verify you're not hitting rate limits

## Next Steps

After running these examples:

1. **Explore the SDK**: Check out the main SDK documentation
2. **Implement Webhooks**: Set up real-time data updates
3. **Build Your App**: Use these examples as a starting point
4. **Read the Docs**: See API documentation at https://cloud.ouraring.com/v2/docs

## Support

- **SDK Issues**: https://github.com/mbjacks/oura-go-sdk/issues
- **API Documentation**: https://cloud.ouraring.com/v2/docs
- **Oura Support**: https://support.ouraring.com
