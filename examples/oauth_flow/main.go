// Package main demonstrates a complete OAuth2 flow with PKCE for the Oura API.
//
// This example shows how to:
// 1. Generate an OAuth2 authorization URL with PKCE
// 2. Handle the OAuth callback and exchange code for tokens
// 3. Store tokens securely (using MemoryTokenStore for demo)
// 4. Make authenticated API requests using stored tokens
//
// Usage:
//
//	# Create a .env file with your Oura API credentials:
//	CLIENT_ID=your_client_id
//	CLIENT_SECRET=your_client_secret
//	REDIRECT_URI=http://localhost:8080/callback
//
//	# Run the server:
//	go run main.go
//
//	# Open your browser to:
//	http://localhost:8080/login
//
//	# After completing OAuth flow, fetch data:
//	http://localhost:8080/data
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
	"github.com/mbjacks/oura-go-sdk/oura"
)

// Global state for this demo (use proper session management in production)
var (
	client     *oura.Client
	pkceParams *oura.PKCEParams
	userID     = "demo-user" // In production, use actual user ID from your system
	mu         sync.Mutex
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize Oura API client
	if err := initClient(); err != nil {
		log.Fatalf("Failed to initialize client: %v", err)
	}

	// Set up HTTP routes
	mux := http.NewServeMux()
	mux.HandleFunc("/login", handleLogin)
	mux.HandleFunc("/callback", handleCallback)
	mux.HandleFunc("/data", handleData)
	mux.HandleFunc("/", handleIndex)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting OAuth demo server on http://localhost:8080")
		log.Printf("Visit http://localhost:8080/login to start OAuth flow")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// initClient initializes the Oura API client with configuration from environment variables.
func initClient() error {
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	redirectURI := os.Getenv("REDIRECT_URI")

	if clientID == "" || clientSecret == "" || redirectURI == "" {
		return fmt.Errorf("missing required environment variables: CLIENT_ID, CLIENT_SECRET, REDIRECT_URI")
	}

	// Create token store (using in-memory store for demo)
	tokenStore := oura.NewMemoryTokenStore()

	// Configure the client
	config := &oura.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		Scopes: []string{
			oura.ScopeDaily,
			oura.ScopeHeartrate,
			oura.ScopeWorkout,
			oura.ScopeTag,
			oura.ScopePersonal,
			oura.ScopeSession,
		},
		TokenStore: tokenStore,
		Debug:      true, // Enable debug logging
	}

	var err error
	client, err = oura.NewClient(config)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	log.Println("Oura API client initialized successfully")
	return nil
}

// handleIndex serves a simple welcome page.
func handleIndex(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Oura OAuth Demo</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        h1 { color: #333; }
        .button { display: inline-block; padding: 10px 20px; background: #007bff; color: white;
                 text-decoration: none; border-radius: 5px; margin: 10px 0; }
        .button:hover { background: #0056b3; }
        code { background: #f4f4f4; padding: 2px 6px; border-radius: 3px; }
    </style>
</head>
<body>
    <h1>Oura OAuth2 Flow Demo</h1>
    <p>This demo shows how to implement OAuth2 with PKCE for the Oura API.</p>

    <h2>Steps:</h2>
    <ol>
        <li><a href="/login" class="button">Start OAuth Flow</a> - Generate authorization URL and redirect to Oura</li>
        <li>Authorize the app on Oura's website</li>
        <li>Get redirected back to <code>/callback</code> with authorization code</li>
        <li><a href="/data" class="button">View Data</a> - Fetch your recent sleep data (after completing OAuth)</li>
    </ol>

    <h2>Configuration:</h2>
    <p>Make sure you have a <code>.env</code> file with:</p>
    <pre>
CLIENT_ID=your_client_id
CLIENT_SECRET=your_client_secret
REDIRECT_URI=http://localhost:8080/callback
    </pre>
</body>
</html>
`
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

// handleLogin initiates the OAuth2 flow by generating an authorization URL with PKCE.
func handleLogin(w http.ResponseWriter, r *http.Request) {
	// Generate a random state parameter for CSRF protection
	state := fmt.Sprintf("state-%d", time.Now().Unix())

	// Generate authorization URL with PKCE
	// PKCE (Proof Key for Code Exchange) adds an extra layer of security
	authURL, pkce, err := client.AuthCodeURLWithPKCE(state)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to generate auth URL: %v", err), http.StatusInternalServerError)
		return
	}

	// Store PKCE verifier for later use in token exchange
	// In production, store this in a secure session
	mu.Lock()
	pkceParams = pkce
	mu.Unlock()

	log.Printf("Generated auth URL with state=%s", state)
	log.Printf("PKCE challenge: %s", pkce.CodeChallenge)

	// Redirect user to Oura's authorization page
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// handleCallback handles the OAuth2 callback from Oura.
func handleCallback(w http.ResponseWriter, r *http.Request) {
	// Extract authorization code and state from query parameters
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}

	log.Printf("Received OAuth callback with state=%s", state)

	// TODO: In production, verify that state matches what was sent in /login
	// This prevents CSRF attacks

	// Retrieve PKCE verifier
	mu.Lock()
	pkce := pkceParams
	mu.Unlock()

	if pkce == nil {
		http.Error(w, "Missing PKCE parameters (did you visit /login first?)", http.StatusBadRequest)
		return
	}

	// Exchange authorization code for access token using PKCE
	// The client will automatically save the token to the TokenStore
	token, err := client.ExchangeWithPKCE(context.Background(), userID, code, pkce.CodeVerifier)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to exchange code: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully exchanged code for token")
	log.Printf("Access token expires at: %v", token.Expiry)

	// Print tokens for use in other examples
	log.Println("\n=== Tokens for initial_sync example ===")
	log.Printf("Add these to examples/initial_sync/.env:")
	log.Printf("ACCESS_TOKEN=%s", token.AccessToken)
	log.Printf("REFRESH_TOKEN=%s", token.RefreshToken)
	log.Printf("TOKEN_EXPIRY=%s", token.Expiry.Format(time.RFC3339))
	log.Printf("USER_ID=%s", userID)
	log.Println("=========================================")

	// Display success message with tokens
	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <title>OAuth Success</title>
    <style>
        body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
        .success { color: #28a745; }
        .button { display: inline-block; padding: 10px 20px; background: #007bff; color: white;
                 text-decoration: none; border-radius: 5px; margin: 10px 0; }
        code { background: #f4f4f4; padding: 2px 6px; border-radius: 3px; }
        pre { background: #f4f4f4; padding: 15px; border-radius: 5px; overflow-x: auto; }
        .copy-btn { background: #28a745; color: white; border: none; padding: 5px 10px;
                    border-radius: 3px; cursor: pointer; margin-left: 10px; }
    </style>
</head>
<body>
    <h1 class="success">✓ OAuth Authorization Successful!</h1>
    <p>Your access token has been stored and is ready to use.</p>
    <p>Token expires at: <code>%s</code></p>

    <h2>Tokens for Initial Sync Example</h2>
    <p>Copy these values to <code>examples/initial_sync/.env</code>:</p>
    <pre id="tokens">ACCESS_TOKEN=%s
REFRESH_TOKEN=%s
TOKEN_EXPIRY=%s
USER_ID=%s</pre>
    <button class="copy-btn" onclick="copyTokens()">Copy to Clipboard</button>

    <h2>Next Steps:</h2>
    <ul>
        <li><a href="/data" class="button">Fetch Sleep Data</a></li>
        <li><a href="/" class="button">Back to Home</a></li>
    </ul>

    <script>
        function copyTokens() {
            const text = document.getElementById('tokens').textContent;
            navigator.clipboard.writeText(text).then(() => {
                alert('Tokens copied to clipboard!');
            });
        }
    </script>
</body>
</html>
`, token.Expiry.Format(time.RFC3339), token.AccessToken, token.RefreshToken,
		token.Expiry.Format(time.RFC3339), userID)
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

// handleData fetches and displays recent sleep data using the stored token.
func handleData(w http.ResponseWriter, r *http.Request) {
	// Calculate date range for last 7 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -7)

	params := oura.DateRangeParams{
		StartDate: startDate.Format("2006-01-02"),
		EndDate:   endDate.Format("2006-01-02"),
	}

	log.Printf("Fetching sleep data from %s to %s", params.StartDate, params.EndDate)

	// Fetch sleep data
	// The client will automatically:
	// 1. Load the token from TokenStore
	// 2. Check if token is expired and refresh if needed
	// 3. Make the authenticated API request
	ctx := context.Background()
	sleepData, err := client.GetDailySleep(ctx, userID, params)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch sleep data: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully fetched %d sleep records", len(sleepData.Data))

	// Return data as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"success": true,
		"count":   len(sleepData.Data),
		"data":    sleepData.Data,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
