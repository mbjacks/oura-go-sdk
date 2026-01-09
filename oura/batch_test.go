package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestGetUserSnapshot_Success tests fetching all data types for a single date
func TestGetUserSnapshot_Success(t *testing.T) {
	var requestCount int32

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)

		// Add small delay to simulate real API
		time.Sleep(10 * time.Millisecond)

		w.WriteHeader(http.StatusOK)

		// Return appropriate response based on path
		switch r.URL.Path {
		case "/v2/usercollection/daily_activity":
			json.NewEncoder(w).Encode(ListResponse[DailyActivity]{
				Data: []DailyActivity{
					{ID: "activity-1", Day: "2024-01-01", Steps: 10000},
				},
			})
		case "/v2/usercollection/daily_sleep":
			json.NewEncoder(w).Encode(ListResponse[DailySleep]{
				Data: []DailySleep{
					{ID: "sleep-1", Day: "2024-01-01"},
				},
			})
		case "/v2/usercollection/daily_readiness":
			json.NewEncoder(w).Encode(ListResponse[DailyReadiness]{
				Data: []DailyReadiness{
					{ID: "readiness-1", Day: "2024-01-01"},
				},
			})
		case "/v2/usercollection/daily_spo2":
			json.NewEncoder(w).Encode(ListResponse[DailySpO2]{
				Data: []DailySpO2{
					{ID: "spo2-1", Day: "2024-01-01"},
				},
			})
		case "/v2/usercollection/daily_stress":
			json.NewEncoder(w).Encode(ListResponse[DailyStress]{
				Data: []DailyStress{
					{ID: "stress-1", Day: "2024-01-01"},
				},
			})
		case "/v2/usercollection/heartrate":
			json.NewEncoder(w).Encode(ListResponse[HeartRate]{
				Data: []HeartRate{
					{BPM: 60, Source: "sleep", Timestamp: time.Now()},
					{BPM: 65, Source: "awake", Timestamp: time.Now()},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	defer server.Close()

	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	snapshot, err := client.GetUserSnapshot(context.Background(), "test-user", date, nil)
	if err != nil {
		t.Fatalf("GetUserSnapshot() error: %v", err)
	}

	// Verify all data types were fetched
	if snapshot.Activity == nil {
		t.Error("expected Activity data")
	} else if snapshot.Activity.Steps != 10000 {
		t.Errorf("unexpected Steps: %d", snapshot.Activity.Steps)
	}

	if snapshot.Sleep == nil {
		t.Error("expected Sleep data")
	}

	if snapshot.Readiness == nil {
		t.Error("expected Readiness data")
	}

	if snapshot.SpO2 == nil {
		t.Error("expected SpO2 data")
	}

	if snapshot.Stress == nil {
		t.Error("expected Stress data")
	}

	if len(snapshot.HeartRate) != 2 {
		t.Errorf("expected 2 HeartRate entries, got %d", len(snapshot.HeartRate))
	}

	// Verify concurrent execution (should have 6 requests)
	if requestCount != 6 {
		t.Errorf("expected 6 requests, got %d", requestCount)
	}

	// Verify no errors
	if len(snapshot.Errors) > 0 {
		t.Errorf("unexpected errors: %v", snapshot.Errors)
	}
}

// TestGetUserSnapshot_PartialFailure tests handling of partial failures
func TestGetUserSnapshot_PartialFailure(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return error for activity, success for others
		if r.URL.Path == "/v2/usercollection/daily_activity" {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"message": "internal error",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		switch r.URL.Path {
		case "/v2/usercollection/daily_sleep":
			json.NewEncoder(w).Encode(ListResponse[DailySleep]{
				Data: []DailySleep{{ID: "sleep-1", Day: "2024-01-01"}},
			})
		default:
			json.NewEncoder(w).Encode(ListResponse[interface{}]{Data: []interface{}{}})
		}
	})
	defer server.Close()

	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	snapshot, err := client.GetUserSnapshot(context.Background(), "test-user", date, nil)

	// Should not fail completely
	if err != nil {
		t.Fatalf("GetUserSnapshot() error: %v", err)
	}

	// Activity should have an error
	if snapshot.Errors["activity"] == nil {
		t.Error("expected error for activity")
	}

	// Sleep should be successful
	if snapshot.Sleep == nil {
		t.Error("expected Sleep data despite activity failure")
	}
}

// TestGetUserSnapshot_FailFast tests FailFast option
func TestGetUserSnapshot_FailFast(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Return error for all requests
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "internal error",
		})
	})
	defer server.Close()

	opts := &BatchOptions{
		MaxWorkers: 5,
		FailFast:   true,
	}

	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := client.GetUserSnapshot(context.Background(), "test-user", date, opts)

	// Should fail fast
	if err == nil {
		t.Error("expected error with FailFast=true")
	}
}

// TestBatchGetDailySleepRanges_Success tests fetching multiple date ranges
func TestBatchGetDailySleepRanges_Success(t *testing.T) {
	var requestCount int32
	var mu sync.Mutex
	requestDates := make(map[string]bool)

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)

		startDate := r.URL.Query().Get("start_date")
		mu.Lock()
		requestDates[startDate] = true
		mu.Unlock()

		// Add delay to simulate concurrent execution
		time.Sleep(10 * time.Millisecond)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{
			Data: []DailySleep{
				{ID: "sleep-" + startDate, Day: startDate},
			},
		})
	})
	defer server.Close()

	dateRanges := []DateRange{
		{StartDate: "2024-01-01", EndDate: "2024-01-01"},
		{StartDate: "2024-01-02", EndDate: "2024-01-02"},
		{StartDate: "2024-01-03", EndDate: "2024-01-03"},
	}

	results, errors := client.BatchGetDailySleepRanges(context.Background(), "test-user", dateRanges, nil)

	// Verify results
	if len(results) != 3 {
		t.Errorf("expected 3 results, got %d", len(results))
	}

	for i, result := range results {
		if errors[i] != nil {
			t.Errorf("unexpected error at index %d: %v", i, errors[i])
		}
		if result == nil {
			t.Errorf("expected result at index %d", i)
			continue
		}
		expectedDay := dateRanges[i].StartDate
		if result.Day != expectedDay {
			t.Errorf("result %d: expected Day %s, got %s", i, expectedDay, result.Day)
		}
	}

	// Verify all dates were requested
	if len(requestDates) != 3 {
		t.Errorf("expected 3 unique dates, got %d: %v", len(requestDates), requestDates)
	}
}

// TestBatchGetDailySleepRanges_WithProgress tests progress callback
func TestBatchGetDailySleepRanges_WithProgress(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{
			Data: []DailySleep{{ID: "sleep-1", Day: "2024-01-01"}},
		})
	})
	defer server.Close()

	dateRanges := []DateRange{
		{StartDate: "2024-01-01", EndDate: "2024-01-01"},
		{StartDate: "2024-01-02", EndDate: "2024-01-02"},
		{StartDate: "2024-01-03", EndDate: "2024-01-03"},
	}

	var progressCalls int32
	var maxCompleted int32

	opts := &BatchOptions{
		MaxWorkers: 2,
		ProgressFunc: func(completed, total int) {
			atomic.AddInt32(&progressCalls, 1)
			if int32(completed) > atomic.LoadInt32(&maxCompleted) {
				atomic.StoreInt32(&maxCompleted, int32(completed))
			}
			if total != 3 {
				t.Errorf("expected total=3, got %d", total)
			}
		},
	}

	client.BatchGetDailySleepRanges(context.Background(), "test-user", dateRanges, opts)

	// Progress should be called at least once
	if progressCalls == 0 {
		t.Error("expected progress callback to be called")
	}

	// Should eventually reach completion
	if maxCompleted != 3 {
		t.Errorf("expected maxCompleted=3, got %d", maxCompleted)
	}
}

// TestSyncHistoricalData_Success tests historical data sync
func TestSyncHistoricalData_Success(t *testing.T) {
	var requestCount int32
	var mu sync.Mutex
	requestPaths := make(map[string]int)

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)

		mu.Lock()
		requestPaths[r.URL.Path]++
		mu.Unlock()

		time.Sleep(5 * time.Millisecond)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[interface{}]{
			Data: []interface{}{},
		})
	})
	defer server.Close()

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC) // 15 days
	dataTypes := []string{"activity", "sleep"}

	var progressCalls int32
	opts := &BatchOptions{
		MaxWorkers: 3,
		ProgressFunc: func(completed, total int) {
			atomic.AddInt32(&progressCalls, 1)
		},
	}

	err := client.SyncHistoricalData(context.Background(), "test-user", startDate, endDate, dataTypes, opts)
	if err != nil {
		t.Fatalf("SyncHistoricalData() error: %v", err)
	}

	// Should have made requests for both data types
	mu.Lock()
	activityCount := requestPaths["/v2/usercollection/daily_activity"]
	sleepCount := requestPaths["/v2/usercollection/daily_sleep"]
	mu.Unlock()

	// 15 days split into 7-day chunks = 3 chunks (days 1-7, 8-14, 15)
	// 3 chunks * 2 data types = 6 total requests
	expectedRequests := 6

	if activityCount != 3 {
		t.Errorf("expected 3 activity requests, got %d", activityCount)
	}
	if sleepCount != 3 {
		t.Errorf("expected 3 sleep requests, got %d", sleepCount)
	}

	if int(requestCount) != expectedRequests {
		t.Errorf("expected %d total requests, got %d", expectedRequests, requestCount)
	}

	// Progress callback should be called
	if progressCalls == 0 {
		t.Error("expected progress callback to be called")
	}
}

// TestSyncHistoricalData_30Days tests syncing 30 days with progress
func TestSyncHistoricalData_30Days(t *testing.T) {
	var requestCount int32

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requestCount, 1)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[interface{}]{Data: []interface{}{}})
	})
	defer server.Close()

	startDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(2024, 1, 30, 0, 0, 0, 0, time.UTC) // 30 days
	dataTypes := []string{"activity", "sleep", "readiness"}

	var mu sync.Mutex
	progressUpdates := make(map[int]bool)

	opts := &BatchOptions{
		MaxWorkers: 5,
		ProgressFunc: func(completed, total int) {
			mu.Lock()
			progressUpdates[completed] = true
			mu.Unlock()
		},
	}

	err := client.SyncHistoricalData(context.Background(), "test-user", startDate, endDate, dataTypes, opts)
	if err != nil {
		t.Fatalf("SyncHistoricalData() error: %v", err)
	}

	// 30 days split into 7-day chunks = 5 chunks (1-7, 8-14, 15-21, 22-28, 29-30)
	// 5 chunks * 3 data types = 15 total operations
	expectedOperations := 15

	// Allow some timing variance
	time.Sleep(100 * time.Millisecond)

	if int(requestCount) != expectedOperations {
		t.Errorf("expected %d requests, got %d", expectedOperations, requestCount)
	}

	// Progress should track through to completion
	mu.Lock()
	hasCompletion := progressUpdates[expectedOperations]
	mu.Unlock()

	if !hasCompletion {
		t.Errorf("expected progress to reach %d, got updates for: %v", expectedOperations, progressUpdates)
	}
}

// TestBatchConcurrency_WorkerLimit tests that MaxWorkers is respected
func TestBatchConcurrency_WorkerLimit(t *testing.T) {
	var currentConcurrent int32
	var maxConcurrent int32
	var mu sync.Mutex

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Track concurrency
		current := atomic.AddInt32(&currentConcurrent, 1)

		// Update max
		mu.Lock()
		if current > maxConcurrent {
			maxConcurrent = current
		}
		mu.Unlock()

		// Simulate work
		time.Sleep(50 * time.Millisecond)

		atomic.AddInt32(&currentConcurrent, -1)

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{
			Data: []DailySleep{{ID: "sleep-1", Day: "2024-01-01"}},
		})
	})
	defer server.Close()

	// Create 10 ranges but limit to 3 workers
	dateRanges := make([]DateRange, 10)
	for i := 0; i < 10; i++ {
		date := time.Date(2024, 1, i+1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		dateRanges[i] = DateRange{StartDate: date, EndDate: date}
	}

	opts := &BatchOptions{
		MaxWorkers: 3,
	}

	client.BatchGetDailySleepRanges(context.Background(), "test-user", dateRanges, opts)

	// Max concurrent should not exceed MaxWorkers
	if maxConcurrent > 3 {
		t.Errorf("expected max concurrent <= 3, got %d", maxConcurrent)
	}

	// Should have some concurrency
	if maxConcurrent < 2 {
		t.Errorf("expected some concurrency, got max %d", maxConcurrent)
	}
}

// TestBatchContextCancellation tests context cancellation during batch operations
func TestBatchContextCancellation(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Slow response
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{Data: []DailySleep{}})
	})
	defer server.Close()

	dateRanges := make([]DateRange, 10)
	for i := 0; i < 10; i++ {
		date := time.Date(2024, 1, i+1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
		dateRanges[i] = DateRange{StartDate: date, EndDate: date}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	results, errors := client.BatchGetDailySleepRanges(ctx, "test-user", dateRanges, nil)

	// Should have some errors (either context errors or nil results)
	hasError := false
	for i, err := range errors {
		if err != nil {
			hasError = true
			break
		}
		// Or nil result due to cancellation
		if results[i] == nil {
			hasError = true
			break
		}
	}

	if !hasError {
		t.Error("expected some errors or incomplete results due to context cancellation")
	}

	// Not all results should be complete
	completeResults := 0
	for _, result := range results {
		if result != nil {
			completeResults++
		}
	}

	if completeResults == len(dateRanges) {
		t.Error("expected incomplete results due to context cancellation")
	}
}

// TestSplitDateRange tests the date range splitting helper
func TestSplitDateRange(t *testing.T) {
	tests := []struct {
		name       string
		start      time.Time
		end        time.Time
		chunkDays  int
		wantChunks int
	}{
		{
			name:       "single day",
			start:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:        time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			chunkDays:  7,
			wantChunks: 1,
		},
		{
			name:       "7 days exactly",
			start:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:        time.Date(2024, 1, 7, 0, 0, 0, 0, time.UTC),
			chunkDays:  7,
			wantChunks: 1,
		},
		{
			name:       "8 days (2 chunks)",
			start:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:        time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
			chunkDays:  7,
			wantChunks: 2,
		},
		{
			name:       "30 days",
			start:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:        time.Date(2024, 1, 30, 0, 0, 0, 0, time.UTC),
			chunkDays:  7,
			wantChunks: 5,
		},
		{
			name:       "15 days with 5-day chunks",
			start:      time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:        time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			chunkDays:  5,
			wantChunks: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ranges := splitDateRange(tt.start, tt.end, tt.chunkDays)

			if len(ranges) != tt.wantChunks {
				t.Errorf("expected %d chunks, got %d", tt.wantChunks, len(ranges))
			}

			// Verify first chunk starts on start date
			if len(ranges) > 0 {
				if ranges[0].StartDate != tt.start.Format("2006-01-02") {
					t.Errorf("first chunk should start on %s, got %s", tt.start.Format("2006-01-02"), ranges[0].StartDate)
				}
			}

			// Verify last chunk ends on end date
			if len(ranges) > 0 {
				lastChunk := ranges[len(ranges)-1]
				if lastChunk.EndDate != tt.end.Format("2006-01-02") {
					t.Errorf("last chunk should end on %s, got %s", tt.end.Format("2006-01-02"), lastChunk.EndDate)
				}
			}

			// Verify chunks are contiguous
			for i := 0; i < len(ranges)-1; i++ {
				currentEnd, _ := time.Parse("2006-01-02", ranges[i].EndDate)
				nextStart, _ := time.Parse("2006-01-02", ranges[i+1].StartDate)

				expectedNextStart := currentEnd.AddDate(0, 0, 1)
				if !nextStart.Equal(expectedNextStart) {
					t.Errorf("chunk %d ends on %s but chunk %d starts on %s (expected %s)",
						i, ranges[i].EndDate, i+1, ranges[i+1].StartDate, expectedNextStart.Format("2006-01-02"))
				}
			}
		})
	}
}

// TestGetUserSnapshot_EmptyData tests handling of empty data responses
func TestGetUserSnapshot_EmptyData(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Return empty data arrays
		json.NewEncoder(w).Encode(ListResponse[interface{}]{
			Data: []interface{}{},
		})
	})
	defer server.Close()

	date := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	snapshot, err := client.GetUserSnapshot(context.Background(), "test-user", date, nil)

	if err != nil {
		t.Fatalf("GetUserSnapshot() error: %v", err)
	}

	// All data fields should be nil when no data is returned
	if snapshot.Activity != nil {
		t.Error("expected nil Activity for empty data")
	}
	if snapshot.Sleep != nil {
		t.Error("expected nil Sleep for empty data")
	}
	if snapshot.Readiness != nil {
		t.Error("expected nil Readiness for empty data")
	}
}
