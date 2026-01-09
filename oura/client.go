package oura

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the default Oura API base URL.
	DefaultBaseURL = "https://api.ouraring.com"

	// DefaultMaxConcurrentRequests is the default maximum concurrent requests.
	DefaultMaxConcurrentRequests = 10
)

// Config holds the configuration for the Oura API client.
type Config struct {
	// OAuth2 configuration
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string

	// BaseURL is the API base URL (default: "https://api.ouraring.com")
	BaseURL string

	// HTTPClient is the HTTP client to use for requests.
	// If nil, a default client with 30-second timeout will be used.
	HTTPClient *http.Client

	// TokenStore is the token storage implementation.
	// This is required for making authenticated API requests.
	TokenStore TokenStore

	// RetryConfig configures retry behavior.
	// If nil, DefaultRetryConfig() will be used.
	RetryConfig *RetryConfig

	// MaxConcurrentRequests limits concurrent API requests.
	// Default: 10
	MaxConcurrentRequests int

	// Sandbox indicates whether to use sandbox rate limits.
	// Production: 5000 requests/day
	// Sandbox: 100 requests/minute
	Sandbox bool

	// Logger is used for logging requests and responses when Debug is enabled.
	// If nil, log.Default() will be used.
	Logger *log.Logger

	// Debug enables request/response logging.
	Debug bool
}

// Client is the main Oura API client.
type Client struct {
	config      *Config
	oauth       *OAuthClient
	rateLimiter *RateLimiter
	retryer     *Retryer
	httpClient  *http.Client
	logger      *log.Logger

	// tokenMu protects token refresh operations per user.
	// Maps userID to mutex for fine-grained locking.
	tokenMuMap sync.Map

	// semaphore controls concurrent requests.
	semaphore chan struct{}
}

// NewClient creates a new Oura API client with the given configuration.
func NewClient(cfg *Config) (*Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	// Validate required OAuth fields
	if cfg.ClientID == "" {
		return nil, fmt.Errorf("ClientID is required")
	}
	if cfg.ClientSecret == "" {
		return nil, fmt.Errorf("ClientSecret is required")
	}
	if cfg.RedirectURI == "" {
		return nil, fmt.Errorf("RedirectURI is required")
	}

	// Set defaults
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}

	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	if cfg.RetryConfig == nil {
		cfg.RetryConfig = DefaultRetryConfig()
	}

	if cfg.MaxConcurrentRequests <= 0 {
		cfg.MaxConcurrentRequests = DefaultMaxConcurrentRequests
	}

	if cfg.Logger == nil {
		cfg.Logger = log.New(os.Stdout, "[oura] ", log.LstdFlags)
	}

	// Initialize OAuth client
	oauthCfg := &OAuthConfig{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURI:  cfg.RedirectURI,
		Scopes:       cfg.Scopes,
	}
	oauthClient := NewOAuthClientWithHTTPClient(oauthCfg, cfg.HTTPClient)

	// Initialize rate limiter
	rateLimiter := NewRateLimiter(cfg.Sandbox)

	// Initialize retryer
	retryer := NewRetryer(cfg.RetryConfig)

	// Create semaphore for concurrency control
	semaphore := make(chan struct{}, cfg.MaxConcurrentRequests)

	return &Client{
		config:      cfg,
		oauth:       oauthClient,
		rateLimiter: rateLimiter,
		retryer:     retryer,
		httpClient:  cfg.HTTPClient,
		logger:      cfg.Logger,
		semaphore:   semaphore,
	}, nil
}

// getUserTokenMutex gets or creates a mutex for a specific user.
func (c *Client) getUserTokenMutex(userID string) *sync.RWMutex {
	v, _ := c.tokenMuMap.LoadOrStore(userID, &sync.RWMutex{})
	return v.(*sync.RWMutex)
}

// get performs a GET request to the Oura API.
func (c *Client) get(ctx context.Context, userID, path string, query url.Values) (*http.Response, error) {
	return c.doRequest(ctx, userID, http.MethodGet, path, query, nil)
}

// post performs a POST request to the Oura API.
func (c *Client) post(ctx context.Context, userID, path string, body interface{}) (*http.Response, error) {
	return c.doRequest(ctx, userID, http.MethodPost, path, nil, body)
}

// put performs a PUT request to the Oura API.
func (c *Client) put(ctx context.Context, userID, path string, body interface{}) (*http.Response, error) {
	return c.doRequest(ctx, userID, http.MethodPut, path, nil, body)
}

// delete performs a DELETE request to the Oura API.
func (c *Client) delete(ctx context.Context, userID, path string) (*http.Response, error) {
	return c.doRequest(ctx, userID, http.MethodDelete, path, nil, nil)
}

// doRequest executes an HTTP request with rate limiting, token management, and retry logic.
func (c *Client) doRequest(ctx context.Context, userID, method, path string, query url.Values, body interface{}) (*http.Response, error) {
	// Acquire semaphore for concurrency control
	select {
	case c.semaphore <- struct{}{}:
		defer func() { <-c.semaphore }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Wait for rate limit
	if err := c.rateLimiter.Wait(ctx); err != nil {
		return nil, err
	}

	// Get token from store
	token, err := c.getValidToken(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Build request
	req, err := c.buildRequest(ctx, method, path, query, body)
	if err != nil {
		return nil, err
	}

	// Add authorization header
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))

	// Log request if debug enabled
	if c.config.Debug {
		c.logRequest(req)
	}

	// Execute with retry logic
	resp, err := c.retryer.Do(ctx, func() (*http.Response, error) {
		// Clone request for retry (body might have been consumed)
		clonedReq := req.Clone(ctx)
		if body != nil {
			bodyBytes, err := json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal request body: %w", err)
			}
			clonedReq.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			clonedReq.ContentLength = int64(len(bodyBytes))
		}

		return c.httpClient.Do(clonedReq)
	})

	// Handle 401 Unauthorized - token may have expired
	if resp != nil && resp.StatusCode == http.StatusUnauthorized {
		// Try to refresh the token
		newToken, refreshErr := c.refreshToken(ctx, userID, token.RefreshToken)
		if refreshErr == nil {
			// Retry request with new token
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", newToken.AccessToken))

			resp, err = c.httpClient.Do(req)
		} else {
			// Refresh failed, return original error
			if c.config.Debug {
				c.logger.Printf("Token refresh failed for user %s: %v", userID, refreshErr)
			}
		}
	}

	// Update rate limiter from response headers if we have a response
	if resp != nil {
		c.rateLimiter.UpdateFromResponse(resp)

		// Log response if debug enabled
		if c.config.Debug {
			c.logResponse(resp)
		}

		// Check for API errors
		if resp.StatusCode >= 400 {
			return resp, c.parseError(resp)
		}
	}

	// If we have an error but no response (network error, context canceled, etc.)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// getValidToken retrieves a valid token for the user, refreshing if necessary.
func (c *Client) getValidToken(ctx context.Context, userID string) (*Token, error) {
	if c.config.TokenStore == nil {
		return nil, fmt.Errorf("TokenStore is required for authenticated requests")
	}

	mu := c.getUserTokenMutex(userID)
	mu.RLock()
	token, err := c.config.TokenStore.GetToken(ctx, userID)
	mu.RUnlock()

	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	// Check if token is valid
	if token.Valid() {
		return token, nil
	}

	// Token expired or invalid, try to refresh
	if !token.CanRefresh() {
		return nil, ErrTokenExpired
	}

	// Acquire write lock for refresh
	mu.Lock()
	defer mu.Unlock()

	// Double-check token after acquiring lock (another goroutine might have refreshed it)
	token, err = c.config.TokenStore.GetToken(ctx, userID)
	if err == nil && token.Valid() {
		return token, nil
	}

	// Refresh the token
	return c.refreshToken(ctx, userID, token.RefreshToken)
}

// refreshToken exchanges a refresh token for new access and refresh tokens.
func (c *Client) refreshToken(ctx context.Context, userID, refreshToken string) (*Token, error) {
	if refreshToken == "" {
		return nil, ErrTokenExpired
	}

	newToken, err := c.oauth.Refresh(ctx, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenRefreshFailed, err)
	}

	// Save the new token
	if c.config.TokenStore != nil {
		if err := c.config.TokenStore.SaveToken(ctx, userID, newToken); err != nil {
			if c.config.Debug {
				c.logger.Printf("Failed to save refreshed token for user %s: %v", userID, err)
			}
			// Don't fail the request if save fails - return the token anyway
		}
	}

	return newToken, nil
}

// buildRequest constructs an HTTP request with the given parameters.
func (c *Client) buildRequest(ctx context.Context, method, path string, query url.Values, body interface{}) (*http.Request, error) {
	// Build URL
	u, err := url.Parse(c.config.BaseURL + path)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Add query parameters
	if query != nil {
		u.RawQuery = query.Encode()
	}

	// Create request body if provided
	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return req, nil
}

// parseError extracts error information from an HTTP response.
func (c *Client) parseError(resp *http.Response) error {
	if resp == nil {
		return fmt.Errorf("nil response")
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NewAPIError(resp.StatusCode, http.StatusText(resp.StatusCode), "failed to read error response")
	}
	defer resp.Body.Close()

	// Try to parse as API error response
	var apiErrResp struct {
		Message string `json:"message"`
		Detail  string `json:"detail"`
	}

	if err := json.Unmarshal(body, &apiErrResp); err == nil && apiErrResp.Message != "" {
		return NewAPIError(resp.StatusCode, apiErrResp.Message, apiErrResp.Detail)
	}

	// Fallback to status text
	message := http.StatusText(resp.StatusCode)
	if message == "" {
		message = "unknown error"
	}

	return NewAPIError(resp.StatusCode, message, string(body))
}

// logRequest logs an HTTP request for debugging.
func (c *Client) logRequest(req *http.Request) {
	if req == nil {
		return
	}

	c.logger.Printf("→ %s %s", req.Method, req.URL.String())

	// Log headers (redact Authorization)
	for k, v := range req.Header {
		if k == "Authorization" {
			c.logger.Printf("  %s: [REDACTED]", k)
		} else {
			c.logger.Printf("  %s: %v", k, v)
		}
	}
}

// logResponse logs an HTTP response for debugging.
func (c *Client) logResponse(resp *http.Response) {
	if resp == nil {
		return
	}

	c.logger.Printf("← %d %s", resp.StatusCode, resp.Status)

	// Log rate limit headers
	if limit := resp.Header.Get("X-RateLimit-Limit"); limit != "" {
		c.logger.Printf("  X-RateLimit-Limit: %s", limit)
	}
	if remaining := resp.Header.Get("X-RateLimit-Remaining"); remaining != "" {
		c.logger.Printf("  X-RateLimit-Remaining: %s", remaining)
	}
	if reset := resp.Header.Get("X-RateLimit-Reset"); reset != "" {
		c.logger.Printf("  X-RateLimit-Reset: %s", reset)
	}
}

// AuthCodeURL generates an OAuth2 authorization URL.
// The state parameter should be a random string for CSRF protection.
func (c *Client) AuthCodeURL(state string) string {
	return c.oauth.AuthCodeURL(state)
}

// AuthCodeURLWithPKCE generates an OAuth2 authorization URL with PKCE support.
// Returns the URL and PKCE parameters. Store the verifier to use during token exchange.
func (c *Client) AuthCodeURLWithPKCE(state string) (string, *PKCEParams, error) {
	return c.oauth.AuthCodeURLWithPKCE(state)
}

// Exchange exchanges an authorization code for tokens and saves them for the user.
func (c *Client) Exchange(ctx context.Context, userID, code string) (*Token, error) {
	token, err := c.oauth.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}

	// Save token to store
	if c.config.TokenStore != nil {
		if err := c.config.TokenStore.SaveToken(ctx, userID, token); err != nil {
			return nil, fmt.Errorf("failed to save token: %w", err)
		}
	}

	return token, nil
}

// ExchangeWithPKCE exchanges an authorization code for tokens using PKCE.
func (c *Client) ExchangeWithPKCE(ctx context.Context, userID, code, verifier string) (*Token, error) {
	token, err := c.oauth.ExchangeWithPKCE(ctx, code, verifier)
	if err != nil {
		return nil, err
	}

	// Save token to store
	if c.config.TokenStore != nil {
		if err := c.config.TokenStore.SaveToken(ctx, userID, token); err != nil {
			return nil, fmt.Errorf("failed to save token: %w", err)
		}
	}

	return token, nil
}

// Revoke revokes the user's access token and deletes it from storage.
func (c *Client) Revoke(ctx context.Context, userID string) error {
	// Get token from store
	token, err := c.config.TokenStore.GetToken(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}

	// Revoke the token
	if err := c.oauth.Revoke(ctx, token.AccessToken); err != nil {
		return err
	}

	// Delete from store
	if err := c.config.TokenStore.DeleteToken(ctx, userID); err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	return nil
}

// RateLimitStatus returns the current rate limit status.
func (c *Client) RateLimitStatus() *RateLimitInfo {
	return c.rateLimiter.Status()
}
