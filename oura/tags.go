package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Enhanced Tag endpoints

// GetEnhancedTag retrieves enhanced tag data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetEnhancedTag(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[EnhancedTag], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/enhanced_tag", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[EnhancedTag]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetEnhancedTagByID retrieves a specific enhanced tag document by ID.
func (c *Client) GetEnhancedTagByID(ctx context.Context, userID, documentID string) (*EnhancedTag, error) {
	path := fmt.Sprintf("/v2/usercollection/enhanced_tag/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result EnhancedTag
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllEnhancedTag retrieves all enhanced tag data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllEnhancedTag(ctx context.Context, userID string, params DateRangeParams) ([]*EnhancedTag, error) {
	var allData []*EnhancedTag

	for {
		result, err := c.GetEnhancedTag(ctx, userID, params)
		if err != nil {
			return nil, err
		}

		// Convert slice elements to pointers and append
		for i := range result.Data {
			allData = append(allData, &result.Data[i])
		}

		// Check if there are more pages
		if !result.HasMore() {
			break
		}

		// Set next token for next iteration
		params.NextToken = *result.NextToken
	}

	return allData, nil
}

// Tag endpoints (deprecated)

// GetTag retrieves tag data for the specified date range.
// Deprecated: Use GetEnhancedTag instead. This endpoint is maintained for backward compatibility.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetTag(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[Tag], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/tag", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[Tag]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetTagByID retrieves a specific tag document by ID.
// Deprecated: Use GetEnhancedTagByID instead. This endpoint is maintained for backward compatibility.
func (c *Client) GetTagByID(ctx context.Context, userID, documentID string) (*Tag, error) {
	path := fmt.Sprintf("/v2/usercollection/tag/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result Tag
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllTag retrieves all tag data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
// Deprecated: Use GetAllEnhancedTag instead. This endpoint is maintained for backward compatibility.
func (c *Client) GetAllTag(ctx context.Context, userID string, params DateRangeParams) ([]*Tag, error) {
	var allData []*Tag

	for {
		result, err := c.GetTag(ctx, userID, params)
		if err != nil {
			return nil, err
		}

		// Convert slice elements to pointers and append
		for i := range result.Data {
			allData = append(allData, &result.Data[i])
		}

		// Check if there are more pages
		if !result.HasMore() {
			break
		}

		// Set next token for next iteration
		params.NextToken = *result.NextToken
	}

	return allData, nil
}
