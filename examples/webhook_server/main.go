// Webhook Server Example
//
// This example demonstrates how to:
// - Create a webhook subscription using the SDK
// - Set up an HTTP server to receive webhook events
// - Verify webhook signatures for security
// - Process and store webhook events
// - Gracefully clean up subscriptions on shutdown
//
// Setup:
// 1. Copy .env.example to .env
// 2. Set OURA_CLIENT_ID, OURA_CLIENT_SECRET, OURA_REDIRECT_URI for OAuth
// 3. Set USER_ID (your test user ID)
// 4. Set WEBHOOK_URL to your publicly accessible webhook endpoint
//    (e.g., using ngrok: ngrok http 8080)
// 5. Set WEBHOOK_SECRET (will be generated if not provided)
// 6. Run: go run main.go
//
// The server will:
// - Create a webhook subscription on startup
// - Listen for incoming webhooks on /webhook
// - Display received events at /events
// - Clean up the subscription on shutdown (Ctrl+C)

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/mbjacks/oura-sdk/oura"
)

type Server struct {
	client         *oura.Client
	handler        *oura.WebhookHandler
	userID         string
	subscriptionID string
	events         []WebhookEvent
	eventsMutex    sync.RWMutex
	httpServer     *http.Server
}

type WebhookEvent struct {
	Timestamp time.Time           `json:"timestamp"`
	Payload   *oura.WebhookPayload `json:"payload"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	clientID := os.Getenv("OURA_CLIENT_ID")
	if clientID == "" {
		log.Fatal("OURA_CLIENT_ID environment variable is required")
	}

	clientSecret := os.Getenv("OURA_CLIENT_SECRET")
	if clientSecret == "" {
		log.Fatal("OURA_CLIENT_SECRET environment variable is required")
	}

	redirectURI := os.Getenv("OURA_REDIRECT_URI")
	if redirectURI == "" {
		log.Fatal("OURA_REDIRECT_URI environment variable is required")
	}

	userID := os.Getenv("USER_ID")
	if userID == "" {
		log.Fatal("USER_ID environment variable is required")
	}

	webhookURL := os.Getenv("WEBHOOK_URL")
	if webhookURL == "" {
		log.Fatal("WEBHOOK_URL environment variable is required (e.g., https://your-domain.com/webhook)")
	}

	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	if webhookSecret == "" {
		// Generate a random secret
		webhookSecret = generateSecret()
		log.Printf("Generated webhook secret: %s", webhookSecret)
		log.Println("Save this in your .env file as WEBHOOK_SECRET")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create in-memory token store (in production, use a persistent store)
	tokenStore := oura.NewMemoryTokenStore()

	// Create SDK client
	cfg := &oura.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		TokenStore:   tokenStore,
	}

	client, err := oura.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Create webhook handler for signature verification
	handler := oura.NewWebhookHandler(webhookSecret)

	// Create server
	server := &Server{
		client:  client,
		handler: handler,
		userID:  userID,
		events:  make([]WebhookEvent, 0),
	}

	// Create webhook subscription
	ctx := context.Background()
	if err := server.createSubscription(ctx, webhookURL, webhookSecret); err != nil {
		log.Fatalf("Failed to create webhook subscription: %v", err)
	}

	// Setup HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", server.handleWebhook)
	mux.HandleFunc("/events", server.handleEvents)
	mux.HandleFunc("/", server.handleIndex)

	server.httpServer = &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	// Handle graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start server in goroutine
	go func() {
		log.Printf("Starting webhook server on port %s", port)
		log.Printf("Webhook endpoint: http://localhost:%s/webhook", port)
		log.Printf("Events endpoint: http://localhost:%s/events", port)
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-stop
	log.Println("\nShutting down gracefully...")

	// Clean up subscription
	if err := server.deleteSubscription(ctx); err != nil {
		log.Printf("Warning: Failed to delete subscription: %v", err)
	}

	// Shutdown HTTP server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

func (s *Server) createSubscription(ctx context.Context, callbackURL, verificationToken string) error {
	log.Println("Creating webhook subscription...")

	req := oura.CreateWebhookRequest{
		CallbackURL:       callbackURL,
		EventType:         "create",  // Event type: create, update, delete
		DataType:          "sleep",   // Data type: sleep, readiness, activity, etc.
		VerificationToken: verificationToken,
	}

	subscription, err := s.client.CreateWebhookSubscription(ctx, s.userID, req)
	if err != nil {
		return fmt.Errorf("create subscription: %w", err)
	}

	s.subscriptionID = subscription.ID
	log.Printf("✓ Subscription created: %s", subscription.ID)
	log.Printf("  Event type: %s", subscription.EventType)
	log.Printf("  Data type: %s", subscription.DataType)
	log.Printf("  Callback URL: %s", subscription.CallbackURL)
	log.Printf("  Expiration: %s", subscription.ExpirationTime.Format(time.RFC3339))

	return nil
}

func (s *Server) deleteSubscription(ctx context.Context) error {
	if s.subscriptionID == "" {
		return nil
	}

	log.Printf("Deleting webhook subscription %s...", s.subscriptionID)
	if err := s.client.DeleteWebhookSubscription(ctx, s.userID, s.subscriptionID); err != nil {
		return err
	}

	log.Println("✓ Subscription deleted")
	return nil
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Printf("Received webhook: %s %s", r.Method, r.URL.Path)

	// Verify and parse webhook payload
	payload, err := s.handler.HandleWebhook(r)
	if err != nil {
		log.Printf("Error processing webhook: %v", err)
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	log.Println("✓ Webhook signature verified")

	// Store event
	event := WebhookEvent{
		Timestamp: time.Now(),
		Payload:   payload,
	}

	s.eventsMutex.Lock()
	s.events = append(s.events, event)
	s.eventsMutex.Unlock()

	log.Printf("✓ Event stored: %s/%s (total: %d)", payload.EventType, payload.DataType, len(s.events))

	// Pretty print payload
	if payloadJSON, err := json.MarshalIndent(payload, "", "  "); err == nil {
		log.Printf("Payload:\n%s", string(payloadJSON))
	}

	// Respond with 200 OK
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	s.eventsMutex.RLock()
	defer s.eventsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(map[string]interface{}{
		"count":  len(s.events),
		"events": s.events,
	}); err != nil {
		log.Printf("Error encoding events: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	s.eventsMutex.RLock()
	eventCount := len(s.events)
	s.eventsMutex.RUnlock()

	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>Oura Webhook Server</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        h1 { color: #333; }
        .info { background: #f0f0f0; padding: 15px; border-radius: 5px; margin: 20px 0; }
        .count { font-size: 24px; color: #007bff; }
        a { color: #007bff; text-decoration: none; }
        a:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <h1>Oura Webhook Server</h1>
    <div class="info">
        <p><strong>Subscription ID:</strong> %s</p>
        <p><strong>User ID:</strong> %s</p>
        <p><strong>Events Received:</strong> <span class="count">%d</span></p>
    </div>
    <p><a href="/events">View Events (JSON)</a></p>
    <p><small>Press Ctrl+C to stop the server and clean up the subscription</small></p>
</body>
</html>`, s.subscriptionID, s.userID, eventCount)

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func generateSecret() string {
	// Generate a simple random secret (in production, use crypto/rand)
	return fmt.Sprintf("secret_%d", time.Now().UnixNano())
}
