package oura

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
)

// Daily Activity endpoints

// GetDailyActivity retrieves daily activity data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailyActivity(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailyActivity], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_activity", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailyActivity]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailyActivityByID retrieves a specific daily activity document by ID.
func (c *Client) GetDailyActivityByID(ctx context.Context, userID, documentID string) (*DailyActivity, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_activity/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailyActivity
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailyActivity retrieves all daily activity data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailyActivity(ctx context.Context, userID string, params DateRangeParams) ([]*DailyActivity, error) {
	var allData []*DailyActivity

	for {
		result, err := c.GetDailyActivity(ctx, userID, params)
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

// Daily Sleep endpoints

// GetDailySleep retrieves daily sleep data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailySleep(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailySleep], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_sleep", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailySleep]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailySleepByID retrieves a specific daily sleep document by ID.
func (c *Client) GetDailySleepByID(ctx context.Context, userID, documentID string) (*DailySleep, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_sleep/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailySleep
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailySleep retrieves all daily sleep data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailySleep(ctx context.Context, userID string, params DateRangeParams) ([]*DailySleep, error) {
	var allData []*DailySleep

	for {
		result, err := c.GetDailySleep(ctx, userID, params)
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

// Daily Readiness endpoints

// GetDailyReadiness retrieves daily readiness data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailyReadiness(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailyReadiness], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_readiness", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailyReadiness]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailyReadinessByID retrieves a specific daily readiness document by ID.
func (c *Client) GetDailyReadinessByID(ctx context.Context, userID, documentID string) (*DailyReadiness, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_readiness/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailyReadiness
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailyReadiness retrieves all daily readiness data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailyReadiness(ctx context.Context, userID string, params DateRangeParams) ([]*DailyReadiness, error) {
	var allData []*DailyReadiness

	for {
		result, err := c.GetDailyReadiness(ctx, userID, params)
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

// Daily SpO2 endpoints

// GetDailySpO2 retrieves daily SpO2 data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailySpO2(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailySpO2], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_spo2", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailySpO2]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailySpO2ByID retrieves a specific daily SpO2 document by ID.
func (c *Client) GetDailySpO2ByID(ctx context.Context, userID, documentID string) (*DailySpO2, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_spo2/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailySpO2
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailySpO2 retrieves all daily SpO2 data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailySpO2(ctx context.Context, userID string, params DateRangeParams) ([]*DailySpO2, error) {
	var allData []*DailySpO2

	for {
		result, err := c.GetDailySpO2(ctx, userID, params)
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

// Daily Stress endpoints

// GetDailyStress retrieves daily stress data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailyStress(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailyStress], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_stress", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailyStress]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailyStressByID retrieves a specific daily stress document by ID.
func (c *Client) GetDailyStressByID(ctx context.Context, userID, documentID string) (*DailyStress, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_stress/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailyStress
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailyStress retrieves all daily stress data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailyStress(ctx context.Context, userID string, params DateRangeParams) ([]*DailyStress, error) {
	var allData []*DailyStress

	for {
		result, err := c.GetDailyStress(ctx, userID, params)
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

// Daily Resilience endpoints

// GetDailyResilience retrieves daily resilience data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailyResilience(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailyResilience], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_resilience", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailyResilience]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailyResilienceByID retrieves a specific daily resilience document by ID.
func (c *Client) GetDailyResilienceByID(ctx context.Context, userID, documentID string) (*DailyResilience, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_resilience/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailyResilience
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailyResilience retrieves all daily resilience data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailyResilience(ctx context.Context, userID string, params DateRangeParams) ([]*DailyResilience, error) {
	var allData []*DailyResilience

	for {
		result, err := c.GetDailyResilience(ctx, userID, params)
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

// Daily Cardiovascular Age endpoints

// GetDailyCardiovascularAge retrieves daily cardiovascular age data for the specified date range.
// Returns a paginated list response. Use the NextToken to fetch additional pages.
func (c *Client) GetDailyCardiovascularAge(ctx context.Context, userID string, params DateRangeParams) (*ListResponse[DailyCardiovascularAge], error) {
	resp, err := c.get(ctx, userID, "/v2/usercollection/daily_cardiovascular_age", params.ToQuery())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result ListResponse[DailyCardiovascularAge]
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetDailyCardiovascularAgeByID retrieves a specific daily cardiovascular age document by ID.
func (c *Client) GetDailyCardiovascularAgeByID(ctx context.Context, userID, documentID string) (*DailyCardiovascularAge, error) {
	path := fmt.Sprintf("/v2/usercollection/daily_cardiovascular_age/%s", documentID)
	resp, err := c.get(ctx, userID, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result DailyCardiovascularAge
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &result, nil
}

// GetAllDailyCardiovascularAge retrieves all daily cardiovascular age data for the specified date range,
// automatically handling pagination. This will make multiple API calls if necessary.
func (c *Client) GetAllDailyCardiovascularAge(ctx context.Context, userID string, params DateRangeParams) ([]*DailyCardiovascularAge, error) {
	var allData []*DailyCardiovascularAge

	for {
		result, err := c.GetDailyCardiovascularAge(ctx, userID, params)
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
