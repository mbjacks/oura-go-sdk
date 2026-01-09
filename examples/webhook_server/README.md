# Webhook Server Example

This example demonstrates how to set up a webhook server to receive real-time events from the Oura API.

## Features

- ✅ Create webhook subscriptions programmatically
- ✅ Verify webhook signatures for security
- ✅ Process and store incoming webhook events
- ✅ View received events via web interface
- ✅ Graceful cleanup on shutdown

## Prerequisites

- Go 1.21 or later
- Oura OAuth2 application ([register one here](https://cloud.ouraring.com/oauth/applications))
  - You'll need the Client ID and Client Secret
  - OAuth2 tokens for your test user (must be stored before running this example)
- Publicly accessible webhook URL (for local development, use [ngrok](https://ngrok.com/))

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
   - `USER_ID`: The Oura user ID for webhook subscription (obtain from OAuth flow)
   - `WEBHOOK_URL`: Your publicly accessible webhook endpoint

   **Note**: This example assumes you've already completed the OAuth2 flow and have a valid access token stored for the user. The SDK's `MemoryTokenStore` is used here for simplicity, but in production you should use a persistent token store.

3. **Set up ngrok** (for local development):
   ```bash
   # In a separate terminal
   ngrok http 8080

   # Copy the HTTPS URL (e.g., https://abc123.ngrok.io)
   # and set it as WEBHOOK_URL with /webhook path:
   # WEBHOOK_URL=https://abc123.ngrok.io/webhook
   ```

## Running

```bash
go run main.go
```

The server will:
1. Create a webhook subscription with Oura
2. Start an HTTP server on port 8080 (or the port you configured)
3. Display the subscription ID and webhook endpoint

## Using the Server

### View the Dashboard

Open your browser to `http://localhost:8080` to see:
- Subscription ID
- Number of events received
- Link to view events

### View Events

Navigate to `http://localhost:8080/events` to see all received webhook events in JSON format.

### Trigger a Test Event

To test the webhook:
1. Use the Oura app to record some activity
2. Wait for Oura to process the data
3. Check the server logs or `/events` endpoint to see the webhook

## Graceful Shutdown

Press `Ctrl+C` to stop the server. It will:
1. Delete the webhook subscription
2. Shutdown the HTTP server gracefully
3. Display cleanup confirmation

## Example Output

```
2025-01-07 10:30:00 Creating webhook subscription...
2025-01-07 10:30:01 ✓ Subscription created: sub_abc123
2025-01-07 10:30:01   Event type: create.sleep
2025-01-07 10:30:01   Callback URL: https://abc123.ngrok.io/webhook
2025-01-07 10:30:01 Starting webhook server on port 8080
2025-01-07 10:30:01 Webhook endpoint: http://localhost:8080/webhook
2025-01-07 10:30:01 Events endpoint: http://localhost:8080/events

2025-01-07 10:35:42 Received webhook: POST /webhook
2025-01-07 10:35:42 ✓ Webhook signature verified
2025-01-07 10:35:42 ✓ Event stored: create.sleep (total: 1)
2025-01-07 10:35:42 Payload:
{
  "event_type": "create.sleep",
  "user_id": "abc123",
  "data": {
    "sleep_id": "sleep_xyz789"
  }
}
```

## Security Notes

- The webhook secret is used to verify that incoming webhooks are from Oura
- Always verify signatures before processing webhook data
- Keep your webhook secret confidential
- Use HTTPS in production for the callback URL

## Troubleshooting

### "OURA_CLIENT_ID environment variable is required"
Make sure you've created a `.env` file and set your OAuth2 credentials. You need to register an OAuth2 application at https://cloud.ouraring.com/oauth/applications.

### "USER_ID environment variable is required"
Set the `USER_ID` in your `.env` file to the Oura user ID you want to create a webhook subscription for. This is obtained during the OAuth2 authorization flow.

### "WEBHOOK_URL environment variable is required"
Set the `WEBHOOK_URL` in your `.env` file. For local development, use ngrok to get a public URL.

### Webhooks not being received
- Verify your `WEBHOOK_URL` is publicly accessible
- Check that ngrok is running (if using it)
- Ensure the URL includes the `/webhook` path
- Check the Oura API dashboard for webhook delivery status

### "Webhook signature verification failed"
- Ensure the `WEBHOOK_SECRET` matches what was used to create the subscription
- If you restarted the server with a new secret, delete the old subscription first

## OAuth2 Flow

This example uses OAuth2 for authentication. Before running this example, you need to:

1. Register your application at https://cloud.ouraring.com/oauth/applications
2. Complete the OAuth2 authorization flow to obtain access and refresh tokens
3. Store the tokens for the user (the example uses an in-memory store)

For a complete OAuth2 implementation example, see the `oauth_server` example in this repository.

## Learn More

- [Oura OAuth2 Documentation](https://cloud.ouraring.com/docs/authentication)
- [Oura Webhooks Documentation](https://cloud.ouraring.com/docs/webhooks)
- [Webhook Security Best Practices](https://cloud.ouraring.com/docs/webhooks#security)
