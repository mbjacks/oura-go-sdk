package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Heart Rate endpoints

// GetHeartRate retrieves heart rate data for the specified datetime range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetHeartRate(ctx context.Context, userID string, params DateTimeRangeParams) (*ListResponse[HeartRate], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/heartrate", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[HeartRate]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllHeartRate retrieves all heart rate data for the specified datetime range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllHeartRate(ctx context.Context, userID string, params DateTimeRangeParams) ([]*HeartRate, error) {
	var allData []*HeartRate

	for {
		result, err := c.GetHeartRate(ctx, userID, params)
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

// Sleep endpoints

// GetSleep retrieves sleep data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetSleep(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[Sleep], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/sleep", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[Sleep]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetSleepByID retrieves a specific sleep document by ID.
func (c *Client) GetSleepByID(ctx context.Context, userID, documentID string) (*Sleep, error) {
	path := fmt.Sprintf("/v2/usercollection/sleep/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result Sleep
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllSleep retrieves all sleep data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllSleep(ctx context.Context, userID string, params DateRangeParams) ([]*Sleep, error) {
	var allData []*Sleep

	for {
		result, err := c.GetSleep(ctx, userID, params)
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

// Sleep Time endpoints

// GetSleepTime retrieves sleep time data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetSleepTime(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[SleepTime], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/sleep_time", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[SleepTime]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetSleepTimeByID retrieves a specific sleep time document by ID.
func (c *Client) GetSleepTimeByID(ctx context.Context, userID, documentID string) (*SleepTime, error) {
	path := fmt.Sprintf("/v2/usercollection/sleep_time/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result SleepTime
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllSleepTime retrieves all sleep time data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllSleepTime(ctx context.Context, userID string, params DateRangeParams) ([]*SleepTime, error) {
	var allData []*SleepTime

	for {
		result, err := c.GetSleepTime(ctx, userID, params)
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
