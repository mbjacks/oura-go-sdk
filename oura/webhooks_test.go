package oura

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
)

// ListWebhookSubscriptions Tests

func TestListWebhookSubscriptions_Empty(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Return empty array
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]WebhookSubscription{})
	})
	defer server.Close()

	subscriptions, err := client.ListWebhookSubscriptions(context.Background(), "test-user")
	if err != nil {
		t.Fatalf("ListWebhookSubscriptions() error: %v", err)
	}

	if len(subscriptions) != 0 {
		t.Errorf("expected 0 subscriptions, got %d", len(subscriptions))
	}
}

func TestListWebhookSubscriptions_WithData(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Return subscriptions
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]WebhookSubscription{
			{
				ID:                "sub-1",
				CallbackURL:       "https://example.com/webhook1",
				EventType:         "create",
				DataType:          "sleep",
				VerificationToken: "token-1",
				ExpirationTime:    time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC),
			},
			{
				ID:                "sub-2",
				CallbackURL:       "https://example.com/webhook2",
				EventType:         "update",
				DataType:          "activity",
				VerificationToken: "token-2",
				ExpirationTime:    time.Date(2025, 1, 20, 0, 0, 0, 0, time.UTC),
			},
		})
	})
	defer server.Close()

	subscriptions, err := client.ListWebhookSubscriptions(context.Background(), "test-user")
	if err != nil {
		t.Fatalf("ListWebhookSubscriptions() error: %v", err)
	}

	if len(subscriptions) != 2 {
		t.Errorf("expected 2 subscriptions, got %d", len(subscriptions))
	}

	// Verify first subscription
	if subscriptions[0].ID != "sub-1" {
		t.Errorf("unexpected ID: %s", subscriptions[0].ID)
	}
	if subscriptions[0].CallbackURL != "https://example.com/webhook1" {
		t.Errorf("unexpected CallbackURL: %s", subscriptions[0].CallbackURL)
	}
	if subscriptions[0].EventType != "create" {
		t.Errorf("unexpected EventType: %s", subscriptions[0].EventType)
	}
	if subscriptions[0].DataType != "sleep" {
		t.Errorf("unexpected DataType: %s", subscriptions[0].DataType)
	}

	// Verify second subscription
	if subscriptions[1].ID != "sub-2" {
		t.Errorf("unexpected ID: %s", subscriptions[1].ID)
	}
	if subscriptions[1].EventType != "update" {
		t.Errorf("unexpected EventType: %s", subscriptions[1].EventType)
	}
	if subscriptions[1].DataType != "activity" {
		t.Errorf("unexpected DataType: %s", subscriptions[1].DataType)
	}
}

// CreateWebhookSubscription Tests

func TestCreateWebhookSubscription_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Parse request body
		var req CreateWebhookRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		// Verify request fields
		if req.CallbackURL != "https://example.com/webhook" {
			t.Errorf("unexpected CallbackURL: %s", req.CallbackURL)
		}
		if req.EventType != "create" {
			t.Errorf("unexpected EventType: %s", req.EventType)
		}
		if req.DataType != "sleep" {
			t.Errorf("unexpected DataType: %s", req.DataType)
		}

		// Return created subscription
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(WebhookSubscription{
			ID:                "new-sub-123",
			CallbackURL:       req.CallbackURL,
			EventType:         req.EventType,
			DataType:          req.DataType,
			VerificationToken: "generated-token",
			ExpirationTime:    time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		})
	})
	defer server.Close()

	req := CreateWebhookRequest{
		CallbackURL:       "https://example.com/webhook",
		EventType:         "create",
		DataType:          "sleep",
		VerificationToken: "my-token",
	}

	subscription, err := client.CreateWebhookSubscription(context.Background(), "test-user", req)
	if err != nil {
		t.Fatalf("CreateWebhookSubscription() error: %v", err)
	}

	if subscription.ID != "new-sub-123" {
		t.Errorf("unexpected ID: %s", subscription.ID)
	}
	if subscription.CallbackURL != "https://example.com/webhook" {
		t.Errorf("unexpected CallbackURL: %s", subscription.CallbackURL)
	}
	if subscription.EventType != "create" {
		t.Errorf("unexpected EventType: %s", subscription.EventType)
	}
	if subscription.DataType != "sleep" {
		t.Errorf("unexpected DataType: %s", subscription.DataType)
	}
}

func TestCreateWebhookSubscription_ValidationError(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return validation error
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "validation failed",
			"detail":  "callback_url is required",
		})
	})
	defer server.Close()

	req := CreateWebhookRequest{
		CallbackURL: "",
		EventType:   "create",
		DataType:    "sleep",
	}

	_, err := client.CreateWebhookSubscription(context.Background(), "test-user", req)
	if err == nil {
		t.Error("expected error for invalid request")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("expected BadRequest error, got: %v", err)
	}
}

// UpdateWebhookSubscription Tests

func TestUpdateWebhookSubscription_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription/sub-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Parse request body
		var req UpdateWebhookRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		// Verify request fields
		if req.CallbackURL != "https://example.com/new-webhook" {
			t.Errorf("unexpected CallbackURL: %s", req.CallbackURL)
		}
		if req.EventType != "update" {
			t.Errorf("unexpected EventType: %s", req.EventType)
		}

		// Return updated subscription
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(WebhookSubscription{
			ID:                "sub-123",
			CallbackURL:       req.CallbackURL,
			EventType:         req.EventType,
			DataType:          "sleep",
			VerificationToken: "token-123",
			ExpirationTime:    time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		})
	})
	defer server.Close()

	req := UpdateWebhookRequest{
		CallbackURL: "https://example.com/new-webhook",
		EventType:   "update",
	}

	subscription, err := client.UpdateWebhookSubscription(context.Background(), "test-user", "sub-123", req)
	if err != nil {
		t.Fatalf("UpdateWebhookSubscription() error: %v", err)
	}

	if subscription.ID != "sub-123" {
		t.Errorf("unexpected ID: %s", subscription.ID)
	}
	if subscription.CallbackURL != "https://example.com/new-webhook" {
		t.Errorf("unexpected CallbackURL: %s", subscription.CallbackURL)
	}
	if subscription.EventType != "update" {
		t.Errorf("unexpected EventType: %s", subscription.EventType)
	}
}

func TestUpdateWebhookSubscription_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return not found error
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	req := UpdateWebhookRequest{
		CallbackURL: "https://example.com/webhook",
	}

	_, err := client.UpdateWebhookSubscription(context.Background(), "test-user", "nonexistent", req)
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

// DeleteWebhookSubscription Tests

func TestDeleteWebhookSubscription_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription/sub-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Return 204 No Content
		w.WriteHeader(http.StatusNoContent)
	})
	defer server.Close()

	err := client.DeleteWebhookSubscription(context.Background(), "test-user", "sub-123")
	if err != nil {
		t.Fatalf("DeleteWebhookSubscription() error: %v", err)
	}
}

func TestDeleteWebhookSubscription_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return not found error
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	err := client.DeleteWebhookSubscription(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

// RenewWebhookSubscription Tests

func TestRenewWebhookSubscription_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/webhook/subscription/renew/sub-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}

		// Return renewed subscription with extended expiration
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(WebhookSubscription{
			ID:                "sub-123",
			CallbackURL:       "https://example.com/webhook",
			EventType:         "create",
			DataType:          "sleep",
			VerificationToken: "token-123",
			ExpirationTime:    time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), // Extended
		})
	})
	defer server.Close()

	subscription, err := client.RenewWebhookSubscription(context.Background(), "test-user", "sub-123")
	if err != nil {
		t.Fatalf("RenewWebhookSubscription() error: %v", err)
	}

	if subscription.ID != "sub-123" {
		t.Errorf("unexpected ID: %s", subscription.ID)
	}

	expectedExpiry := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	if !subscription.ExpirationTime.Equal(expectedExpiry) {
		t.Errorf("unexpected ExpirationTime: %v, want %v", subscription.ExpirationTime, expectedExpiry)
	}
}

func TestRenewWebhookSubscription_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return not found error
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.RenewWebhookSubscription(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

// Context Cancellation Tests

func TestListWebhookSubscriptions_ContextCanceled(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := client.ListWebhookSubscriptions(ctx, "test-user")
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestCreateWebhookSubscription_ContextCanceled(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	req := CreateWebhookRequest{
		CallbackURL: "https://example.com/webhook",
		EventType:   "create",
		DataType:    "sleep",
	}

	_, err := client.CreateWebhookSubscription(ctx, "test-user", req)
	if err == nil {
		t.Error("expected context deadline error")
	}
}
