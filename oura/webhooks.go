package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// ListWebhookSubscriptions retrieves all webhook subscriptions for the user.
func (c *Client) ListWebhookSubscriptions(ctx context.Context, userID string) ([]*WebhookSubscription, error) {
	resp, err := c.get(ctx, userID, "/v2/webhook/subscription", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// The API returns an array of subscriptions directly
	var subscriptions []*WebhookSubscription
	if err := json.Unmarshal(body, &subscriptions); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return subscriptions, nil
}

// CreateWebhookSubscription creates a new webhook subscription.
func (c *Client) CreateWebhookSubscription(ctx context.Context, userID string, req CreateWebhookRequest) (*WebhookSubscription, error) {
	resp, err := c.post(ctx, userID, "/v2/webhook/subscription", req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var subscription WebhookSubscription
	if err := json.Unmarshal(body, &subscription); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &subscription, nil
}

// UpdateWebhookSubscription updates an existing webhook subscription.
func (c *Client) UpdateWebhookSubscription(ctx context.Context, userID, subscriptionID string, req UpdateWebhookRequest) (*WebhookSubscription, error) {
	path := fmt.Sprintf("/v2/webhook/subscription/%s", subscriptionID)
	resp, err := c.put(ctx, userID, path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var subscription WebhookSubscription
	if err := json.Unmarshal(body, &subscription); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &subscription, nil
}

// DeleteWebhookSubscription deletes a webhook subscription.
func (c *Client) DeleteWebhookSubscription(ctx context.Context, userID, subscriptionID string) error {
	path := fmt.Sprintf("/v2/webhook/subscription/%s", subscriptionID)
	resp, err := c.delete(ctx, userID, path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Delete returns 204 No Content on success
	if resp.StatusCode != 204 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// RenewWebhookSubscription renews a webhook subscription, extending its expiration time.
func (c *Client) RenewWebhookSubscription(ctx context.Context, userID, subscriptionID string) (*WebhookSubscription, error) {
	path := fmt.Sprintf("/v2/webhook/subscription/renew/%s", subscriptionID)
	resp, err := c.put(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var subscription WebhookSubscription
	if err := json.Unmarshal(body, &subscription); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &subscription, nil
}
