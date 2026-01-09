# OAuth Flow Example

This example demonstrates how to implement a complete OAuth2 flow with PKCE (Proof Key for Code Exchange) for the Oura API.

## What This Example Shows

1. **OAuth2 Authorization URL Generation** with PKCE
2. **OAuth Callback Handling** - Exchange authorization code for access tokens
3. **Token Storage** - Store tokens securely using MemoryTokenStore
4. **Authenticated API Requests** - Make requests using stored tokens
5. **Automatic Token Refresh** - The SDK handles token refresh automatically

## Prerequisites

1. **Oura Developer Account**: Create an OAuth application at https://cloud.ouraring.com/oauth/applications
2. **Credentials**: Get your `CLIENT_ID`, `CLIENT_SECRET`, and set `REDIRECT_URI` to `http://localhost:8080/callback`

## Setup

1. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and add your credentials:
   ```env
   CLIENT_ID=your_client_id_here
   CLIENT_SECRET=your_client_secret_here
   REDIRECT_URI=http://localhost:8080/callback
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

## Running the Example

1. Start the server:
   ```bash
   go run main.go
   ```

2. Open your browser to:
   ```
   http://localhost:8080
   ```

3. Click **"Start OAuth Flow"** and follow these steps:
   - You'll be redirected to Oura's authorization page
   - Log in with your Oura account
   - Authorize the application
   - You'll be redirected back to the callback URL
   - The access token will be stored automatically

4. View your data:
   ```
   http://localhost:8080/data
   ```

   This will fetch your last 7 days of sleep data using the stored token.

5. **Copy tokens for initial_sync example**:
   - After OAuth completes, the callback page displays your tokens
   - Click "Copy to Clipboard" to copy all tokens
   - Paste them into `examples/initial_sync/.env`
   - Alternatively, check the console output for the tokens

## How It Works

### 1. Authorization URL Generation (`/login`)

```go
// Generate authorization URL with PKCE for enhanced security
authURL, pkce, err := client.AuthCodeURLWithPKCE(state)

// Store PKCE verifier for use in token exchange
pkceParams = pkce

// Redirect user to Oura's authorization page
http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
```

### 2. OAuth Callback (`/callback`)

```go
// Extract authorization code from callback
code := r.URL.Query().Get("code")

// Exchange code for tokens using PKCE verifier
// Token is automatically saved to TokenStore
token, err := client.ExchangeWithPKCE(ctx, userID, code, pkce.CodeVerifier)
```

### 3. Making API Requests (`/data`)

```go
// The client automatically:
// - Loads token from TokenStore
// - Checks if expired and refreshes if needed
// - Makes authenticated request
sleepData, err := client.GetDailySleep(ctx, userID, params)
```

## Key Features Demonstrated

- **PKCE (Proof Key for Code Exchange)**: Enhanced security for OAuth2 flow
- **State Parameter**: CSRF protection (implement verification in production)
- **Token Storage**: Automatic token persistence using TokenStore
- **Token Refresh**: SDK handles expired tokens automatically
- **Error Handling**: Graceful error handling throughout the flow

## Production Considerations

This example uses simplified approaches for demonstration. In production:

1. **Session Management**: Use proper session management instead of global variables
2. **State Verification**: Verify the state parameter matches what was sent
3. **Token Storage**: Use a persistent TokenStore (database, Redis, etc.) instead of MemoryTokenStore
4. **User Management**: Associate tokens with actual user accounts
5. **HTTPS**: Always use HTTPS in production
6. **Error Pages**: Provide user-friendly error pages
7. **Logging**: Add structured logging for debugging
8. **Rate Limiting**: Implement rate limiting on your endpoints

## Troubleshooting

### "Missing authorization code"
- Make sure your redirect URI exactly matches what's configured in the Oura developer console
- Check that you're using the correct CLIENT_ID

### "Failed to exchange code"
- Verify your CLIENT_SECRET is correct
- Ensure you're using the PKCE verifier from the same session
- Check that the authorization code hasn't expired (codes are single-use and short-lived)

### "Missing PKCE parameters"
- Visit `/login` first to initialize the OAuth flow
- In production, use session storage instead of global variables

## Next Steps

After completing OAuth flow, see the `initial_sync` example to learn how to:
- Sync historical data
- Use batch operations
- Save data to files
