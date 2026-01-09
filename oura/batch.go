package oura

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// BatchOptions configures batch operation behavior.
type BatchOptions struct {
	// MaxWorkers limits the number of concurrent operations.
	// Default: 5
	MaxWorkers int

	// FailFast stops processing on the first error if true.
	// Otherwise, continues processing and returns all errors.
	FailFast bool

	// ProgressFunc is called after each completed operation.
	// Parameters: completed count, total count
	ProgressFunc func(completed, total int)
}

// DefaultBatchOptions returns the default batch options.
func DefaultBatchOptions() *BatchOptions {
	return &BatchOptions{
		MaxWorkers: 5,
		FailFast:   false,
	}
}

// UserSnapshot represents a complete snapshot of user data for a specific date.
type UserSnapshot struct {
	Date      time.Time
	Activity  *DailyActivity
	Sleep     *DailySleep
	Readiness *DailyReadiness
	SpO2      *DailySpO2
	Stress    *DailyStress
	HeartRate []*HeartRate
	Errors    map[string]error // Maps data type to error if fetch failed
}

// DateRange represents a date range for batch operations.
type DateRange struct {
	StartDate string
	EndDate   string
}

// GetUserSnapshot fetches all daily data types for a specific date concurrently.
// It returns a UserSnapshot containing all available data for that date.
// Individual data type errors are stored in the Errors map and do not fail the entire operation
// unless FailFast is enabled.
func (c *Client) GetUserSnapshot(ctx context.Context, userID string, date time.Time, opts *BatchOptions) (*UserSnapshot, error) {
	if opts == nil {
		opts = DefaultBatchOptions()
	}

	snapshot := &UserSnapshot{
		Date:   date,
		Errors: make(map[string]error),
	}

	dateStr := date.Format("2006-01-02")
	params := DateRangeParams{
		StartDate: dateStr,
		EndDate:   dateStr,
	}

	// Heart rate uses datetime params
	datetimeParams := DateTimeRangeParams{
		StartDatetime: date.Format("2006-01-02T00:00:00"),
		EndDatetime:   date.Add(24 * time.Hour).Format("2006-01-02T00:00:00"),
	}

	// Define all fetch operations
	type fetchOp struct {
		name string
		fn   func() error
	}

	operations := []fetchOp{
		{
			name: "activity",
			fn: func() error {
				resp, err := c.GetDailyActivity(ctx, userID, params)
				if err != nil {
					return err
				}
				if len(resp.Data) > 0 {
					snapshot.Activity = &resp.Data[0]
				}
				return nil
			},
		},
		{
			name: "sleep",
			fn: func() error {
				resp, err := c.GetDailySleep(ctx, userID, params)
				if err != nil {
					return err
				}
				if len(resp.Data) > 0 {
					snapshot.Sleep = &resp.Data[0]
				}
				return nil
			},
		},
		{
			name: "readiness",
			fn: func() error {
				resp, err := c.GetDailyReadiness(ctx, userID, params)
				if err != nil {
					return err
				}
				if len(resp.Data) > 0 {
					snapshot.Readiness = &resp.Data[0]
				}
				return nil
			},
		},
		{
			name: "spo2",
			fn: func() error {
				resp, err := c.GetDailySpO2(ctx, userID, params)
				if err != nil {
					return err
				}
				if len(resp.Data) > 0 {
					snapshot.SpO2 = &resp.Data[0]
				}
				return nil
			},
		},
		{
			name: "stress",
			fn: func() error {
				resp, err := c.GetDailyStress(ctx, userID, params)
				if err != nil {
					return err
				}
				if len(resp.Data) > 0 {
					snapshot.Stress = &resp.Data[0]
				}
				return nil
			},
		},
		{
			name: "heartrate",
			fn: func() error {
				resp, err := c.GetHeartRate(ctx, userID, datetimeParams)
				if err != nil {
					return err
				}
				snapshot.HeartRate = make([]*HeartRate, len(resp.Data))
				for i := range resp.Data {
					snapshot.HeartRate[i] = &resp.Data[i]
				}
				return nil
			},
		},
	}

	// Execute operations concurrently
	var mu sync.Mutex
	var firstError error
	sem := make(chan struct{}, opts.MaxWorkers)
	var wg sync.WaitGroup

	for _, op := range operations {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Check if we should stop due to FailFast
		if opts.FailFast && firstError != nil {
			break
		}

		wg.Add(1)
		go func(operation fetchOp) {
			defer wg.Done()

			// Acquire semaphore
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				mu.Lock()
				snapshot.Errors[operation.name] = ctx.Err()
				mu.Unlock()
				return
			}

			// Execute operation
			err := operation.fn()
			if err != nil {
				mu.Lock()
				snapshot.Errors[operation.name] = err
				if opts.FailFast && firstError == nil {
					firstError = err
				}
				mu.Unlock()
			}
		}(op)
	}

	wg.Wait()

	if opts.FailFast && firstError != nil {
		return nil, fmt.Errorf("batch operation failed: %w", firstError)
	}

	return snapshot, nil
}

// BatchGetDailySleepRanges fetches sleep data for multiple date ranges concurrently.
// Returns results in the same order as input ranges, with corresponding errors.
func (c *Client) BatchGetDailySleepRanges(ctx context.Context, userID string, dateRanges []DateRange, opts *BatchOptions) ([]*DailySleep, []error) {
	if opts == nil {
		opts = DefaultBatchOptions()
	}

	results := make([]*DailySleep, len(dateRanges))
	errors := make([]error, len(dateRanges))

	var mu sync.Mutex
	var firstError error
	sem := make(chan struct{}, opts.MaxWorkers)
	var wg sync.WaitGroup

	for i, dateRange := range dateRanges {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			for j := i; j < len(dateRanges); j++ {
				errors[j] = ctx.Err()
			}
			return results, errors
		default:
		}

		// Check if we should stop due to FailFast
		mu.Lock()
		shouldStop := opts.FailFast && firstError != nil
		mu.Unlock()

		if shouldStop {
			for j := i; j < len(dateRanges); j++ {
				errors[j] = fmt.Errorf("stopped due to previous error")
			}
			break
		}

		wg.Add(1)
		go func(index int, dr DateRange) {
			defer wg.Done()

			// Acquire semaphore
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				mu.Lock()
				errors[index] = ctx.Err()
				mu.Unlock()
				return
			}

			// Fetch data
			params := DateRangeParams{
				StartDate: dr.StartDate,
				EndDate:   dr.EndDate,
			}

			resp, err := c.GetDailySleep(ctx, userID, params)
			mu.Lock()
			if err != nil {
				errors[index] = err
				if opts.FailFast && firstError == nil {
					firstError = err
				}
			} else if len(resp.Data) > 0 {
				results[index] = &resp.Data[0]
			}
			mu.Unlock()

			// Call progress callback
			if opts.ProgressFunc != nil {
				mu.Lock()
				completed := 0
				for _, e := range errors {
					if e != nil || results[index] != nil {
						completed++
					}
				}
				mu.Unlock()
				opts.ProgressFunc(completed, len(dateRanges))
			}
		}(i, dateRange)
	}

	wg.Wait()

	return results, errors
}

// SyncHistoricalData fetches historical data for specified data types over a date range.
// It splits the date range into chunks and fetches data concurrently, calling the progress
// callback after each chunk is completed.
func (c *Client) SyncHistoricalData(ctx context.Context, userID string, startDate, endDate time.Time, dataTypes []string, opts *BatchOptions) error {
	if opts == nil {
		opts = DefaultBatchOptions()
	}

	// Split date range into 7-day chunks
	chunks := splitDateRange(startDate, endDate, 7)

	// Track progress
	var mu sync.Mutex
	completed := 0
	total := len(chunks) * len(dataTypes)

	// Process each chunk
	sem := make(chan struct{}, opts.MaxWorkers)
	var wg sync.WaitGroup
	var firstError error

	for _, chunk := range chunks {
		// Check for context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Check if we should stop due to FailFast
		mu.Lock()
		shouldStop := opts.FailFast && firstError != nil
		mu.Unlock()

		if shouldStop {
			break
		}

		// Process all data types for this chunk
		for _, dataType := range dataTypes {
			wg.Add(1)

			go func(dr DateRange, dt string) {
				defer wg.Done()

				// Acquire semaphore
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					mu.Lock()
					if firstError == nil {
						firstError = ctx.Err()
					}
					mu.Unlock()
					return
				}

				// Fetch data based on type
				params := DateRangeParams{
					StartDate: dr.StartDate,
					EndDate:   dr.EndDate,
				}

				var err error
				switch dt {
				case "activity":
					_, err = c.GetDailyActivity(ctx, userID, params)
				case "sleep":
					_, err = c.GetDailySleep(ctx, userID, params)
				case "readiness":
					_, err = c.GetDailyReadiness(ctx, userID, params)
				case "spo2":
					_, err = c.GetDailySpO2(ctx, userID, params)
				case "stress":
					_, err = c.GetDailyStress(ctx, userID, params)
				default:
					err = fmt.Errorf("unsupported data type: %s", dt)
				}

				mu.Lock()
				if err != nil {
					if c.config.Debug {
						c.logger.Printf("Failed to sync %s for range %s - %s: %v", dt, dr.StartDate, dr.EndDate, err)
					}
					if opts.FailFast && firstError == nil {
						firstError = err
					}
				} else {
					if c.config.Debug {
						c.logger.Printf("Synced %s for range %s - %s", dt, dr.StartDate, dr.EndDate)
					}
				}
				completed++
				mu.Unlock()

				// Call progress callback
				if opts.ProgressFunc != nil {
					mu.Lock()
					opts.ProgressFunc(completed, total)
					mu.Unlock()
				}
			}(chunk, dataType)
		}
	}

	wg.Wait()

	if opts.FailFast && firstError != nil {
		return fmt.Errorf("historical sync failed: %w", firstError)
	}

	return nil
}

// splitDateRange splits a date range into smaller chunks of the specified number of days.
func splitDateRange(start, end time.Time, chunkDays int) []DateRange {
	var ranges []DateRange

	current := start
	for current.Before(end) || current.Equal(end) {
		chunkEnd := current.AddDate(0, 0, chunkDays-1)
		if chunkEnd.After(end) {
			chunkEnd = end
		}

		ranges = append(ranges, DateRange{
			StartDate: current.Format("2006-01-02"),
			EndDate:   chunkEnd.Format("2006-01-02"),
		})

		current = chunkEnd.AddDate(0, 0, 1)
	}

	return ranges
}
