package oura

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuth2 endpoints for Oura API.
const (
	AuthorizationEndpoint = "https://cloud.ouraring.com/oauth/authorize"
	TokenEndpoint         = "https://api.ouraring.com/oauth/token"
	RevocationEndpoint    = "https://api.ouraring.com/oauth/revoke"
)

// Available OAuth2 scopes for Oura API V2.
const (
	ScopeEmail       = "email"
	ScopePersonal    = "personal"
	ScopeDaily       = "daily"
	ScopeHeartrate   = "heartrate"
	ScopeWorkout     = "workout"
	ScopeTag         = "tag"
	ScopeEnhancedTag = "enhanced_tag"
	ScopeSession     = "session"
	ScopeSpo2        = "spo2"
)

// AllScopes returns all available OAuth2 scopes.
func AllScopes() []string {
	return []string{
		ScopeEmail,
		ScopePersonal,
		ScopeDaily,
		ScopeHeartrate,
		ScopeWorkout,
		ScopeTag,
		ScopeEnhancedTag,
		ScopeSession,
		ScopeSpo2,
	}
}

// OAuthConfig holds OAuth2 configuration for the Oura API.
type OAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
}

// OAuthClient handles OAuth2 operations for the Oura API.
type OAuthClient struct {
	config     *OAuthConfig
	httpClient *http.Client
}

// NewOAuthClient creates a new OAuth client with the given configuration.
func NewOAuthClient(cfg *OAuthConfig) *OAuthClient {
	return &OAuthClient{
		config:     cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// NewOAuthClientWithHTTPClient creates a new OAuth client with a custom HTTP client.
func NewOAuthClientWithHTTPClient(cfg *OAuthConfig, httpClient *http.Client) *OAuthClient {
	return &OAuthClient{
		config:     cfg,
		httpClient: httpClient,
	}
}

// AuthCodeURL generates the OAuth2 authorization URL.
// The state parameter should be a random string for CSRF protection.
func (c *OAuthClient) AuthCodeURL(state string) string {
	params := url.Values{}
	params.Set("client_id", c.config.ClientID)
	params.Set("redirect_uri", c.config.RedirectURI)
	params.Set("response_type", "code")
	params.Set("state", state)

	if len(c.config.Scopes) > 0 {
		params.Set("scope", strings.Join(c.config.Scopes, " "))
	}

	return AuthorizationEndpoint + "?" + params.Encode()
}

// PKCEParams holds PKCE (Proof Key for Code Exchange) parameters.
type PKCEParams struct {
	CodeVerifier  string
	CodeChallenge string
}

// GeneratePKCE generates PKCE parameters for enhanced OAuth2 security.
func GeneratePKCE() (*PKCEParams, error) {
	// Generate a random 32-byte verifier
	verifierBytes := make([]byte, 32)
	if _, err := rand.Read(verifierBytes); err != nil {
		return nil, fmt.Errorf("failed to generate PKCE verifier: %w", err)
	}

	// Base64 URL encode the verifier (without padding)
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes)

	// Create the challenge by SHA256 hashing the verifier
	hash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(hash[:])

	return &PKCEParams{
		CodeVerifier:  verifier,
		CodeChallenge: challenge,
	}, nil
}

// AuthCodeURLWithPKCE generates the OAuth2 authorization URL with PKCE support.
// Returns the URL and PKCE parameters. Store the verifier to use during token exchange.
func (c *OAuthClient) AuthCodeURLWithPKCE(state string) (string, *PKCEParams, error) {
	pkce, err := GeneratePKCE()
	if err != nil {
		return "", nil, err
	}

	params := url.Values{}
	params.Set("client_id", c.config.ClientID)
	params.Set("redirect_uri", c.config.RedirectURI)
	params.Set("response_type", "code")
	params.Set("state", state)
	params.Set("code_challenge", pkce.CodeChallenge)
	params.Set("code_challenge_method", "S256")

	if len(c.config.Scopes) > 0 {
		params.Set("scope", strings.Join(c.config.Scopes, " "))
	}

	return AuthorizationEndpoint + "?" + params.Encode(), pkce, nil
}

// tokenResponse represents the OAuth2 token response from Oura.
type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// Exchange exchanges an authorization code for tokens.
func (c *OAuthClient) Exchange(ctx context.Context, code string) (*Token, error) {
	return c.exchangeToken(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {c.config.ClientID},
		"client_secret": {c.config.ClientSecret},
		"redirect_uri":  {c.config.RedirectURI},
	})
}

// ExchangeWithPKCE exchanges an authorization code for tokens using PKCE.
func (c *OAuthClient) ExchangeWithPKCE(ctx context.Context, code, verifier string) (*Token, error) {
	return c.exchangeToken(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {c.config.ClientID},
		"client_secret": {c.config.ClientSecret},
		"redirect_uri":  {c.config.RedirectURI},
		"code_verifier": {verifier},
	})
}

// Refresh exchanges a refresh token for new tokens.
// Note: Oura refresh tokens are single-use. After refreshing, the old refresh token
// is invalidated and a new one is returned.
func (c *OAuthClient) Refresh(ctx context.Context, refreshToken string) (*Token, error) {
	return c.exchangeToken(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {c.config.ClientID},
		"client_secret": {c.config.ClientSecret},
	})
}

// exchangeToken performs the actual token exchange request.
func (c *OAuthClient) exchangeToken(ctx context.Context, params url.Values) (*Token, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, TokenEndpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseTokenError(resp.StatusCode, body)
	}

	var tokenResp tokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}

	return &Token{
		AccessToken:  tokenResp.AccessToken,
		TokenType:    tokenResp.TokenType,
		RefreshToken: tokenResp.RefreshToken,
		Expiry:       time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}, nil
}

// parseTokenError parses an error response from the token endpoint.
func (c *OAuthClient) parseTokenError(statusCode int, body []byte) error {
	var errResp struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return NewAPIError(statusCode, "token error", string(body))
	}

	message := errResp.Error
	if message == "" {
		message = "token error"
	}

	return NewAPIError(statusCode, message, errResp.ErrorDescription)
}

// Revoke revokes an access token.
func (c *OAuthClient) Revoke(ctx context.Context, accessToken string) error {
	params := url.Values{
		"token":         {accessToken},
		"client_id":     {c.config.ClientID},
		"client_secret": {c.config.ClientSecret},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, RevocationEndpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create revocation request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("revocation request failed: %w", err)
	}
	defer resp.Body.Close()

	// Revocation endpoint typically returns 200 on success
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return c.parseTokenError(resp.StatusCode, body)
	}

	return nil
}

// GenerateState generates a random state string for CSRF protection.
func GenerateState() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate state: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
