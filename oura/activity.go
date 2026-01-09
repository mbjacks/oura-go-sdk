package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Workout endpoints

// GetWorkout retrieves workout data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetWorkout(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[Workout], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/workout", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[Workout]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetWorkoutByID retrieves a specific workout document by ID.
func (c *Client) GetWorkoutByID(ctx context.Context, userID, documentID string) (*Workout, error) {
	path := fmt.Sprintf("/v2/usercollection/workout/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result Workout
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllWorkout retrieves all workout data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllWorkout(ctx context.Context, userID string, params DateRangeParams) ([]*Workout, error) {
	var allData []*Workout

	for {
		result, err := c.GetWorkout(ctx, userID, params)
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

// Session endpoints

// GetSession retrieves session data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetSession(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[Session], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/session", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[Session]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetSessionByID retrieves a specific session document by ID.
func (c *Client) GetSessionByID(ctx context.Context, userID, documentID string) (*Session, error) {
	path := fmt.Sprintf("/v2/usercollection/session/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result Session
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllSession retrieves all session data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllSession(ctx context.Context, userID string, params DateRangeParams) ([]*Session, error) {
	var allData []*Session

	for {
		result, err := c.GetSession(ctx, userID, params)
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
