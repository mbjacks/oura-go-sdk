package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Personal Info endpoints

// GetPersonalInfo retrieves personal information for the user.
// Unlike other endpoints, this returns a single object, not a paginated list.
func (c *Client) GetPersonalInfo(ctx context.Context, userID string) (*PersonalInfo, error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/personal_info", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result PersonalInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// Ring Configuration endpoints

// GetRingConfiguration retrieves ring configuration data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetRingConfiguration(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[RingConfiguration], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/ring_configuration", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[RingConfiguration]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetRingConfigurationByID retrieves a specific ring configuration document by ID.
func (c *Client) GetRingConfigurationByID(ctx context.Context, userID, documentID string) (*RingConfiguration, error) {
	path := fmt.Sprintf("/v2/usercollection/ring_configuration/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result RingConfiguration
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllRingConfiguration retrieves all ring configuration data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllRingConfiguration(ctx context.Context, userID string, params DateRangeParams) ([]*RingConfiguration, error) {
	var allData []*RingConfiguration

	for {
		result, err := c.GetRingConfiguration(ctx, userID, params)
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

// Rest Mode Period endpoints

// GetRestModePeriod retrieves rest mode period data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetRestModePeriod(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[RestModePeriod], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/rest_mode_period", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[RestModePeriod]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetRestModePeriodByID retrieves a specific rest mode period document by ID.
func (c *Client) GetRestModePeriodByID(ctx context.Context, userID, documentID string) (*RestModePeriod, error) {
	path := fmt.Sprintf("/v2/usercollection/rest_mode_period/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result RestModePeriod
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllRestModePeriod retrieves all rest mode period data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllRestModePeriod(ctx context.Context, userID string, params DateRangeParams) ([]*RestModePeriod, error) {
	var allData []*RestModePeriod

	for {
		result, err := c.GetRestModePeriod(ctx, userID, params)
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

// VO2 Max endpoints

// GetVO2Max retrieves VO2 max data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetVO2Max(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[VO2Max], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/vo2_max", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[VO2Max]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetVO2MaxByID retrieves a specific VO2 max document by ID.
func (c *Client) GetVO2MaxByID(ctx context.Context, userID, documentID string) (*VO2Max, error) {
	path := fmt.Sprintf("/v2/usercollection/vo2_max/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result VO2Max
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllVO2Max retrieves all VO2 max data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllVO2Max(ctx context.Context, userID string, params DateRangeParams) ([]*VO2Max, error) {
	var allData []*VO2Max

	for {
		result, err := c.GetVO2Max(ctx, userID, params)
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
