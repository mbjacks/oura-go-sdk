package oura

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Helper function to create a signed webhook request
func createWebhookRequest(verificationToken string, payload WebhookPayload) (*http.Request, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// Create HMAC signature
	mac := hmac.New(sha256.New, []byte(verificationToken))
	mac.Write(bodyBytes)
	signature := hex.EncodeToString(mac.Sum(nil))

	// Create request
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Oura-Signature", signature)

	return req, nil
}

// TestNewWebhookHandler tests the constructor
func TestNewWebhookHandler(t *testing.T) {
	handler := NewWebhookHandler("test-token")
	if handler == nil {
		t.Fatal("NewWebhookHandler() returned nil")
	}
	if handler.verificationToken != "test-token" {
		t.Errorf("unexpected verification token: %s", handler.verificationToken)
	}
}

// VerifySignature Tests

func TestVerifySignature_Valid(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	req, err := createWebhookRequest("test-verification-token", payload)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	err = handler.VerifySignature(req)
	if err != nil {
		t.Errorf("VerifySignature() unexpected error: %v", err)
	}
}

func TestVerifySignature_InvalidSignature(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	// Create request with wrong token
	req, err := createWebhookRequest("wrong-token", payload)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	err = handler.VerifySignature(req)
	if err == nil {
		t.Error("VerifySignature() expected error for invalid signature")
	}

	if !errors.Is(err, ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got: %v", err)
	}
}

func TestVerifySignature_MissingHeader(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	// Don't set the X-Oura-Signature header

	err = handler.VerifySignature(req)
	if err == nil {
		t.Error("VerifySignature() expected error for missing signature header")
	}

	if !errors.Is(err, ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got: %v", err)
	}
}

func TestVerifySignature_EmptyBody(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader([]byte{}))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	// Create signature for empty body
	mac := hmac.New(sha256.New, []byte("test-verification-token"))
	mac.Write([]byte{})
	signature := hex.EncodeToString(mac.Sum(nil))

	req.Header.Set("X-Oura-Signature", signature)

	err = handler.VerifySignature(req)
	if err != nil {
		t.Errorf("VerifySignature() unexpected error for empty body: %v", err)
	}
}

// ParsePayload Tests

func TestParsePayload_Valid(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	result, err := handler.ParsePayload(req)
	if err != nil {
		t.Fatalf("ParsePayload() unexpected error: %v", err)
	}

	if result.EventType != "create" {
		t.Errorf("unexpected EventType: %s", result.EventType)
	}
	if result.DataType != "sleep" {
		t.Errorf("unexpected DataType: %s", result.DataType)
	}
	if result.ObjectID != "obj-123" {
		t.Errorf("unexpected ObjectID: %s", result.ObjectID)
	}
	if result.UserID != "user-456" {
		t.Errorf("unexpected UserID: %s", result.UserID)
	}
	if result.Timestamp != "2025-01-06T10:00:00Z" {
		t.Errorf("unexpected Timestamp: %s", result.Timestamp)
	}
}

func TestParsePayload_InvalidJSON(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	req, err := http.NewRequest(http.MethodPost, "/webhook", strings.NewReader("invalid json"))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for invalid JSON")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

func TestParsePayload_MissingEventType(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		// EventType missing
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for missing event_type")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

func TestParsePayload_MissingDataType(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		EventType: "create",
		// DataType missing
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for missing data_type")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

func TestParsePayload_MissingUserID(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		// UserID missing
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for missing user_id")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

func TestParsePayload_MissingObjectID(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		// ObjectID missing
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for missing object_id")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

func TestParsePayload_MissingTimestamp(t *testing.T) {
	handler := NewWebhookHandler("test-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		// Timestamp missing
	}

	bodyBytes, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(bodyBytes))
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.ParsePayload(req)
	if err == nil {
		t.Error("ParsePayload() expected error for missing timestamp")
	}

	if !errors.Is(err, ErrInvalidPayload) {
		t.Errorf("expected ErrInvalidPayload, got: %v", err)
	}
}

// HandleWebhook Tests

func TestHandleWebhook_Success(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	req, err := createWebhookRequest("test-verification-token", payload)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	result, err := handler.HandleWebhook(req)
	if err != nil {
		t.Fatalf("HandleWebhook() unexpected error: %v", err)
	}

	if result.EventType != "create" {
		t.Errorf("unexpected EventType: %s", result.EventType)
	}
	if result.DataType != "sleep" {
		t.Errorf("unexpected DataType: %s", result.DataType)
	}
	if result.ObjectID != "obj-123" {
		t.Errorf("unexpected ObjectID: %s", result.ObjectID)
	}
	if result.UserID != "user-456" {
		t.Errorf("unexpected UserID: %s", result.UserID)
	}
}

func TestHandleWebhook_InvalidSignature(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	// Create request with wrong token
	req, err := createWebhookRequest("wrong-token", payload)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	_, err = handler.HandleWebhook(req)
	if err == nil {
		t.Error("HandleWebhook() expected error for invalid signature")
	}

	if !errors.Is(err, ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got: %v", err)
	}
}

func TestHandleWebhook_MultipleEventTypes(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	testCases := []struct {
		name      string
		eventType string
		dataType  string
	}{
		{"create event", "create", "sleep"},
		{"update event", "update", "activity"},
		{"delete event", "delete", "workout"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			payload := WebhookPayload{
				EventType: tc.eventType,
				DataType:  tc.dataType,
				ObjectID:  "obj-123",
				UserID:    "user-456",
				Timestamp: "2025-01-06T10:00:00Z",
			}

			req, err := createWebhookRequest("test-verification-token", payload)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			result, err := handler.HandleWebhook(req)
			if err != nil {
				t.Fatalf("HandleWebhook() unexpected error: %v", err)
			}

			if result.EventType != tc.eventType {
				t.Errorf("unexpected EventType: %s, want %s", result.EventType, tc.eventType)
			}
			if result.DataType != tc.dataType {
				t.Errorf("unexpected DataType: %s, want %s", result.DataType, tc.dataType)
			}
		})
	}
}

// ValidateWebhookURL Tests

func TestValidateWebhookURL_Valid(t *testing.T) {
	validURLs := []string{
		"https://example.com/webhook",
		"https://api.example.com/webhooks/oura",
		"https://example.com:8443/webhook",
		"https://subdomain.example.com/path/to/webhook",
	}

	for _, url := range validURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateWebhookURL(url)
			if err != nil {
				t.Errorf("ValidateWebhookURL(%s) unexpected error: %v", url, err)
			}
		})
	}
}

func TestValidateWebhookURL_HTTP(t *testing.T) {
	err := ValidateWebhookURL("http://example.com/webhook")
	if err == nil {
		t.Error("ValidateWebhookURL() expected error for HTTP URL")
	}

	if !errors.Is(err, ErrHTTPRequired) {
		t.Errorf("expected ErrHTTPRequired, got: %v", err)
	}
}

func TestValidateWebhookURL_Empty(t *testing.T) {
	err := ValidateWebhookURL("")
	if err == nil {
		t.Error("ValidateWebhookURL() expected error for empty URL")
	}

	if !errors.Is(err, ErrInvalidWebhookURL) {
		t.Errorf("expected ErrInvalidWebhookURL, got: %v", err)
	}
}

func TestValidateWebhookURL_InvalidFormat(t *testing.T) {
	invalidURLs := []string{
		"not-a-url",
		"://missing-scheme",
		"https://",
		"ftp://example.com/webhook",
	}

	for _, url := range invalidURLs {
		t.Run(url, func(t *testing.T) {
			err := ValidateWebhookURL(url)
			if err == nil {
				t.Errorf("ValidateWebhookURL(%s) expected error for invalid URL", url)
			}
		})
	}
}

func TestValidateWebhookURL_MissingScheme(t *testing.T) {
	err := ValidateWebhookURL("example.com/webhook")
	if err == nil {
		t.Error("ValidateWebhookURL() expected error for missing scheme")
	}

	// URL without explicit scheme may be parsed differently
	if !errors.Is(err, ErrInvalidWebhookURL) && !errors.Is(err, ErrHTTPRequired) {
		t.Errorf("expected ErrInvalidWebhookURL or ErrHTTPRequired, got: %v", err)
	}
}

// Test that body can be read multiple times after VerifySignature
func TestVerifySignature_BodyRestoration(t *testing.T) {
	handler := NewWebhookHandler("test-verification-token")

	payload := WebhookPayload{
		EventType: "create",
		DataType:  "sleep",
		ObjectID:  "obj-123",
		UserID:    "user-456",
		Timestamp: "2025-01-06T10:00:00Z",
	}

	req, err := createWebhookRequest("test-verification-token", payload)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}

	// Verify signature (reads body)
	err = handler.VerifySignature(req)
	if err != nil {
		t.Fatalf("VerifySignature() unexpected error: %v", err)
	}

	// Try to read body again
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("failed to read body after VerifySignature: %v", err)
	}

	// Verify body is not empty
	if len(body) == 0 {
		t.Error("body is empty after VerifySignature")
	}

	// Verify we can parse the body
	var parsedPayload WebhookPayload
	if err := json.Unmarshal(body, &parsedPayload); err != nil {
		t.Errorf("failed to parse body after VerifySignature: %v", err)
	}
}
