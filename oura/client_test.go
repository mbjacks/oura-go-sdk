package oura

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
		errMsg  string
	}{
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
			errMsg:  "config cannot be nil",
		},
		{
			name: "missing ClientID",
			config: &Config{
				ClientSecret: "secret",
				RedirectURI:  "http://localhost",
			},
			wantErr: true,
			errMsg:  "ClientID is required",
		},
		{
			name: "missing ClientSecret",
			config: &Config{
				ClientID:    "client",
				RedirectURI: "http://localhost",
			},
			wantErr: true,
			errMsg:  "ClientSecret is required",
		},
		{
			name: "missing RedirectURI",
			config: &Config{
				ClientID:     "client",
				ClientSecret: "secret",
			},
			wantErr: true,
			errMsg:  "RedirectURI is required",
		},
		{
			name: "valid minimal config",
			config: &Config{
				ClientID:     "client",
				ClientSecret: "secret",
				RedirectURI:  "http://localhost",
			},
			wantErr: false,
		},
		{
			name: "valid with all fields",
			config: &Config{
				ClientID:              "client",
				ClientSecret:          "secret",
				RedirectURI:           "http://localhost",
				Scopes:                []string{ScopeDaily, ScopePersonal},
				BaseURL:               "https://custom.api.com",
				MaxConcurrentRequests: 20,
				Sandbox:               true,
				Debug:                 true,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewClient() expected error but got nil")
				} else if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("NewClient() error = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("NewClient() unexpected error: %v", err)
				return
			}

			if client == nil {
				t.Fatal("NewClient() returned nil client")
			}

			// Verify defaults
			if client.config.BaseURL == "" {
				t.Error("BaseURL should have default value")
			}
			if tt.config.BaseURL == "" && client.config.BaseURL != DefaultBaseURL {
				t.Errorf("BaseURL = %v, want %v", client.config.BaseURL, DefaultBaseURL)
			}
			if client.config.MaxConcurrentRequests <= 0 {
				t.Error("MaxConcurrentRequests should have default value")
			}
			if client.httpClient == nil {
				t.Error("httpClient should not be nil")
			}
			if client.oauth == nil {
				t.Error("oauth should not be nil")
			}
			if client.rateLimiter == nil {
				t.Error("rateLimiter should not be nil")
			}
			if client.retryer == nil {
				t.Error("retryer should not be nil")
			}
			if client.semaphore == nil {
				t.Error("semaphore should not be nil")
			}
			if cap(client.semaphore) != client.config.MaxConcurrentRequests {
				t.Errorf("semaphore capacity = %v, want %v", cap(client.semaphore), client.config.MaxConcurrentRequests)
			}
		})
	}
}

func TestClientConcurrency(t *testing.T) {
	// Create mock server that responds to requests
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		// Simulate some processing time
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer server.Close()

	// Create client with low concurrency limit
	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(ctx, userID, token)

	client, err := NewClient(&Config{
		ClientID:              "client",
		ClientSecret:          "secret",
		RedirectURI:           "http://localhost",
		BaseURL:               server.URL,
		TokenStore:            tokenStore,
		MaxConcurrentRequests: 5, // Limit to 5 concurrent requests
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Launch 10 concurrent requests
	numRequests := 10
	var wg sync.WaitGroup
	errors := make(chan error, numRequests)

	start := time.Now()
	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := client.get(ctx, userID, "/test", nil)
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)
	duration := time.Since(start)

	// Check for errors
	for err := range errors {
		t.Errorf("Request error: %v", err)
	}

	// Verify all requests completed
	if requestCount.Load() != int32(numRequests) {
		t.Errorf("requestCount = %d, want %d", requestCount.Load(), numRequests)
	}

	// With 5 concurrent requests and 50ms per request, 10 requests should take at least 100ms
	// (2 batches of 5). Add some buffer for overhead.
	minDuration := 100 * time.Millisecond
	if duration < minDuration {
		t.Errorf("Duration %v is too short, expected at least %v (concurrency limit may not be working)", duration, minDuration)
	}
}

func TestClientRateLimit(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return rate limit headers
		w.Header().Set("X-RateLimit-Limit", "100")
		w.Header().Set("X-RateLimit-Remaining", "50")
		w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(1*time.Hour).Unix()))
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(ctx, userID, token)

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
		Sandbox:      true, // Use sandbox rate limits for faster testing
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Make a request
	_, err = client.get(ctx, userID, "/test", nil)
	if err != nil {
		t.Errorf("get() error: %v", err)
	}

	// Check rate limit status was updated
	status := client.RateLimitStatus()
	if status == nil {
		t.Fatal("RateLimitStatus() returned nil")
	}
	if status.Limit != 100 {
		t.Errorf("RateLimit.Limit = %d, want 100", status.Limit)
	}
	if status.Remaining != 50 {
		t.Errorf("RateLimit.Remaining = %d, want 50", status.Remaining)
	}
}

func TestClientTokenRefresh(t *testing.T) {
	var requestCount atomic.Int32
	var refreshCount atomic.Int32

	// Create mock Oura API server
	ouraServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)

		// First request returns 401 (expired token)
		if count == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "token expired",
			})
			return
		}

		// Subsequent requests succeed
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer ouraServer.Close()

	// Create mock OAuth token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refreshCount.Add(1)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"access_token":  "new-access-token",
			"token_type":    "Bearer",
			"refresh_token": "new-refresh-token",
			"expires_in":    3600,
		})
	}))
	defer tokenServer.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	// Save an expired token
	token := &Token{
		AccessToken:  "old-token",
		TokenType:    "Bearer",
		RefreshToken: "old-refresh-token",
		Expiry:       time.Now().Add(-1 * time.Hour), // Expired 1 hour ago
	}
	tokenStore.SaveToken(ctx, userID, token)

	// Create custom OAuth config pointing to mock token server
	oauthCfg := &OAuthConfig{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
	}

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      ouraServer.URL,
		TokenStore:   tokenStore,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Override OAuth client with custom one pointing to mock token server
	client.oauth = &OAuthClient{
		config: oauthCfg,
		httpClient: &http.Client{
			Transport: &mockTransport{tokenServerURL: tokenServer.URL},
		},
	}

	// Make a request - should trigger token refresh
	// Since token is expired, it will be refreshed once before the request
	// and potentially once more if the request returns 401
	_, err = client.get(ctx, userID, "/test", nil)
	if err != nil {
		t.Errorf("get() error: %v", err)
	}

	// Verify token was refreshed (should be 1 or 2 depending on timing)
	// With expired token, it refreshes before request and possibly on 401
	finalRefreshCount := refreshCount.Load()
	if finalRefreshCount < 1 || finalRefreshCount > 2 {
		t.Errorf("refreshCount = %d, want 1 or 2", finalRefreshCount)
	}

	// Verify new token was saved
	savedToken, err := tokenStore.GetToken(ctx, userID)
	if err != nil {
		t.Errorf("GetToken() error: %v", err)
	}
	if savedToken.AccessToken != "new-access-token" {
		t.Errorf("saved token AccessToken = %v, want 'new-access-token'", savedToken.AccessToken)
	}
}

// mockTransport redirects OAuth token requests to mock server
type mockTransport struct {
	tokenServerURL string
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Redirect token endpoint requests to mock server
	if req.URL.Path == "/oauth/token" {
		req.URL.Host = ""
		req.URL.Scheme = ""
		newReq, err := http.NewRequest(req.Method, m.tokenServerURL, req.Body)
		if err != nil {
			return nil, err
		}
		newReq.Header = req.Header
		return http.DefaultTransport.RoundTrip(newReq)
	}
	return http.DefaultTransport.RoundTrip(req)
}

func TestClientRetry(t *testing.T) {
	var requestCount atomic.Int32

	// Create mock server that fails first 2 times, then succeeds
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)

		if count <= 2 {
			// First two requests return 500
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "internal server error",
			})
			return
		}

		// Third request succeeds
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(ctx, userID, token)

	// Create client with fast retry config for testing
	retryConfig := &RetryConfig{
		MaxRetries:      3,
		InitialInterval: 10 * time.Millisecond,
		MaxInterval:     100 * time.Millisecond,
		Multiplier:      2.0,
		JitterFraction:  0.1,
	}

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
		RetryConfig:  retryConfig,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Make a request - should retry and eventually succeed
	start := time.Now()
	_, err = client.get(ctx, userID, "/test", nil)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("get() error: %v", err)
	}

	// Verify request was retried
	finalCount := requestCount.Load()
	if finalCount != 3 {
		t.Errorf("requestCount = %d, want 3 (1 initial + 2 retries)", finalCount)
	}

	// Verify there was some delay due to backoff
	minDuration := 20 * time.Millisecond // At least 2 backoffs of ~10ms each
	if duration < minDuration {
		t.Errorf("Duration %v is too short, expected at least %v (retry backoff may not be working)", duration, minDuration)
	}
}

func TestClientRetryMaxExceeded(t *testing.T) {
	// Create mock server that always fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "internal server error",
		})
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(ctx, userID, token)

	// Create client with fast retry config for testing
	retryConfig := &RetryConfig{
		MaxRetries:      2,
		InitialInterval: 1 * time.Millisecond,
		MaxInterval:     10 * time.Millisecond,
		Multiplier:      2.0,
		JitterFraction:  0.1,
	}

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
		RetryConfig:  retryConfig,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Make a request - should fail after max retries
	resp, err := client.get(ctx, userID, "/test", nil)

	if err == nil {
		t.Error("get() expected error but got nil")
		return
	}

	// Verify we got a response (even though it failed)
	if resp == nil {
		t.Error("expected non-nil response even on error")
	}

	// Verify error is an APIError (from parseError)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error type = %T, want *APIError; error: %v", err, err)
	} else {
		if apiErr.StatusCode != http.StatusInternalServerError {
			t.Errorf("error StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
		}
	}
}

func TestClientNoToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Make a request without saving a token first
	_, err = client.get(ctx, userID, "/test", nil)

	if err == nil {
		t.Error("get() expected error but got nil")
	}

	// Verify error message
	if err.Error() == "" {
		t.Error("error message is empty")
	}
}

func TestClientOAuthMethods(t *testing.T) {
	tokenStore := NewMemoryTokenStore()

	client, err := NewClient(&Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RedirectURI:  "http://localhost:8080/callback",
		Scopes:       []string{ScopeDaily, ScopePersonal},
		TokenStore:   tokenStore,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	t.Run("AuthCodeURL", func(t *testing.T) {
		state := "random-state"
		url := client.AuthCodeURL(state)

		if url == "" {
			t.Error("AuthCodeURL() returned empty string")
		}

		// Verify URL contains expected parameters
		expectedParams := []string{
			"client_id=test-client",
			"redirect_uri=http",
			"response_type=code",
			"state=random-state",
			"scope=daily+personal",
		}

		for _, param := range expectedParams {
			if !contains(url, param) {
				t.Errorf("AuthCodeURL() missing parameter: %s", param)
			}
		}
	})

	t.Run("AuthCodeURLWithPKCE", func(t *testing.T) {
		state := "random-state"
		url, pkce, err := client.AuthCodeURLWithPKCE(state)

		if err != nil {
			t.Errorf("AuthCodeURLWithPKCE() error: %v", err)
		}

		if url == "" {
			t.Error("AuthCodeURLWithPKCE() returned empty URL")
		}

		if pkce == nil {
			t.Fatal("AuthCodeURLWithPKCE() returned nil PKCE params")
		}

		if pkce.CodeVerifier == "" {
			t.Error("PKCE CodeVerifier is empty")
		}

		if pkce.CodeChallenge == "" {
			t.Error("PKCE CodeChallenge is empty")
		}

		// Verify URL contains PKCE parameters
		if !contains(url, "code_challenge=") {
			t.Error("URL missing code_challenge parameter")
		}
		if !contains(url, "code_challenge_method=S256") {
			t.Error("URL missing code_challenge_method parameter")
		}
	})
}

func TestClientContextCancellation(t *testing.T) {
	// Create mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	userID := "test-user"

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(context.Background(), userID, token)

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Make a request that should be canceled
	_, err = client.get(ctx, userID, "/test", nil)

	if err == nil {
		t.Error("get() expected context error but got nil")
		return
	}

	// Check if error is or contains context.DeadlineExceeded
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("get() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestClientHTTPMethods(t *testing.T) {
	var lastMethod string
	var lastPath string
	var lastBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastMethod = r.Method
		lastPath = r.URL.Path

		if r.Body != nil {
			json.NewDecoder(r.Body).Decode(&lastBody)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": []interface{}{},
		})
	}))
	defer server.Close()

	tokenStore := NewMemoryTokenStore()
	ctx := context.Background()
	userID := "test-user"

	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(ctx, userID, token)

	client, err := NewClient(&Config{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
	})
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	tests := []struct {
		name       string
		fn         func() error
		wantMethod string
		wantPath   string
		wantBody   map[string]interface{}
	}{
		{
			name: "GET",
			fn: func() error {
				_, err := client.get(ctx, userID, "/test/get", nil)
				return err
			},
			wantMethod: "GET",
			wantPath:   "/test/get",
		},
		{
			name: "POST",
			fn: func() error {
				body := map[string]interface{}{"key": "value"}
				_, err := client.post(ctx, userID, "/test/post", body)
				return err
			},
			wantMethod: "POST",
			wantPath:   "/test/post",
			wantBody:   map[string]interface{}{"key": "value"},
		},
		{
			name: "PUT",
			fn: func() error {
				body := map[string]interface{}{"update": true}
				_, err := client.put(ctx, userID, "/test/put", body)
				return err
			},
			wantMethod: "PUT",
			wantPath:   "/test/put",
			wantBody:   map[string]interface{}{"update": true},
		},
		{
			name: "DELETE",
			fn: func() error {
				_, err := client.delete(ctx, userID, "/test/delete")
				return err
			},
			wantMethod: "DELETE",
			wantPath:   "/test/delete",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lastMethod = ""
			lastPath = ""
			lastBody = nil

			err := tt.fn()
			if err != nil {
				t.Errorf("method error: %v", err)
			}

			if lastMethod != tt.wantMethod {
				t.Errorf("method = %v, want %v", lastMethod, tt.wantMethod)
			}

			if lastPath != tt.wantPath {
				t.Errorf("path = %v, want %v", lastPath, tt.wantPath)
			}

			if tt.wantBody != nil {
				if lastBody == nil {
					t.Error("body is nil, want non-nil")
				} else {
					for k, v := range tt.wantBody {
						if lastBody[k] != v {
							t.Errorf("body[%s] = %v, want %v", k, lastBody[k], v)
						}
					}
				}
			}
		})
	}
}
