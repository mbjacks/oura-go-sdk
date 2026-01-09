package oura

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// WebhookHandler provides utilities for verifying and parsing incoming webhook requests.
type WebhookHandler struct {
	verificationToken string
}

// Webhook-related errors.
var (
	// ErrInvalidSignature indicates the webhook signature is invalid or missing.
	ErrInvalidSignature = errors.New("oura: invalid webhook signature")

	// ErrInvalidPayload indicates the webhook payload is malformed.
	ErrInvalidPayload = errors.New("oura: invalid webhook payload")

	// ErrInvalidWebhookURL indicates the webhook URL is invalid.
	ErrInvalidWebhookURL = errors.New("oura: invalid webhook URL")

	// ErrHTTPRequired indicates the webhook URL must use HTTPS.
	ErrHTTPRequired = errors.New("oura: webhook URL must use HTTPS")
)

// NewWebhookHandler creates a new webhook handler with the given verification token.
// The verification token should match the token used when creating the webhook subscription.
func NewWebhookHandler(verificationToken string) *WebhookHandler {
	return &WebhookHandler{
		verificationToken: verificationToken,
	}
}

// VerifySignature verifies the HMAC-SHA256 signature of the webhook request.
// The signature is expected in the X-Oura-Signature header and should be a
// hex-encoded HMAC-SHA256 hash of the request body using the verification token as the key.
func (h *WebhookHandler) VerifySignature(r *http.Request) error {
	// Get signature from header
	signature := r.Header.Get("X-Oura-Signature")
	if signature == "" {
		return fmt.Errorf("%w: missing X-Oura-Signature header", ErrInvalidSignature)
	}

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}
	defer r.Body.Close()

	// Restore the body for later reading
	r.Body = io.NopCloser(strings.NewReader(string(body)))

	// Compute HMAC-SHA256
	mac := hmac.New(sha256.New, []byte(h.verificationToken))
	mac.Write(body)
	expectedSignature := hex.EncodeToString(mac.Sum(nil))

	// Compare signatures using constant-time comparison
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("%w: signature mismatch", ErrInvalidSignature)
	}

	return nil
}

// ParsePayload reads and parses the webhook payload from the request body.
// It validates that all required fields are present.
func (h *WebhookHandler) ParsePayload(r *http.Request) (*WebhookPayload, error) {
	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read request body: %w", err)
	}
	defer r.Body.Close()

	// Parse JSON payload
	var payload WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%w: failed to parse JSON: %v", ErrInvalidPayload, err)
	}

	// Validate required fields
	if payload.EventType == "" {
		return nil, fmt.Errorf("%w: missing event_type", ErrInvalidPayload)
	}
	if payload.DataType == "" {
		return nil, fmt.Errorf("%w: missing data_type", ErrInvalidPayload)
	}
	if payload.UserID == "" {
		return nil, fmt.Errorf("%w: missing user_id", ErrInvalidPayload)
	}
	if payload.ObjectID == "" {
		return nil, fmt.Errorf("%w: missing object_id", ErrInvalidPayload)
	}
	if payload.Timestamp == "" {
		return nil, fmt.Errorf("%w: missing timestamp", ErrInvalidPayload)
	}

	return &payload, nil
}

// HandleWebhook is a convenience method that verifies the signature and parses the payload.
// This is the recommended way to process incoming webhook requests.
func (h *WebhookHandler) HandleWebhook(r *http.Request) (*WebhookPayload, error) {
	// First verify the signature
	if err := h.VerifySignature(r); err != nil {
		return nil, err
	}

	// Then parse the payload
	return h.ParsePayload(r)
}

// ValidateWebhookURL validates that a webhook callback URL is properly formatted
// and uses HTTPS as required by the Oura API.
func ValidateWebhookURL(callbackURL string) error {
	if callbackURL == "" {
		return fmt.Errorf("%w: URL cannot be empty", ErrInvalidWebhookURL)
	}

	// Parse the URL
	u, err := url.Parse(callbackURL)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidWebhookURL, err)
	}

	// Check scheme
	if u.Scheme == "" {
		return fmt.Errorf("%w: missing scheme", ErrInvalidWebhookURL)
	}

	// Require HTTPS
	if u.Scheme != "https" {
		return fmt.Errorf("%w: got %s", ErrHTTPRequired, u.Scheme)
	}

	// Check host
	if u.Host == "" {
		return fmt.Errorf("%w: missing host", ErrInvalidWebhookURL)
	}

	return nil
}
