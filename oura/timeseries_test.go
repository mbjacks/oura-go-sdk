package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Heart Rate Tests

func TestGetHeartRate_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/heartrate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_datetime") != "2024-01-01T00:00:00Z" {
			t.Errorf("unexpected start_datetime: %s", r.URL.Query().Get("start_datetime"))
		}
		if r.URL.Query().Get("end_datetime") != "2024-01-02T00:00:00Z" {
			t.Errorf("unexpected end_datetime: %s", r.URL.Query().Get("end_datetime"))
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[HeartRate]{
			Data: []HeartRate{
				{
					BPM:       72,
					Source:    "ring",
					Timestamp: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
				},
				{
					BPM:       75,
					Source:    "ring",
					Timestamp: time.Date(2024, 1, 1, 13, 0, 0, 0, time.UTC),
				},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateTimeRangeParams{
		StartDatetime: "2024-01-01T00:00:00Z",
		EndDatetime:   "2024-01-02T00:00:00Z",
	}

	result, err := client.GetHeartRate(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetHeartRate() error: %v", err)
	}

	if len(result.Data) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Data))
	}

	if result.Data[0].BPM != 72 {
		t.Errorf("unexpected BPM: %d", result.Data[0].BPM)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetAllHeartRate_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"
	token2 := "token-page-3"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[HeartRate]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[HeartRate]{
				Data: []HeartRate{
					{BPM: 70, Source: "ring", Timestamp: time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)},
					{BPM: 72, Source: "ring", Timestamp: time.Date(2024, 1, 1, 11, 0, 0, 0, time.UTC)},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[HeartRate]{
				Data: []HeartRate{
					{BPM: 74, Source: "ring", Timestamp: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
					{BPM: 76, Source: "ring", Timestamp: time.Date(2024, 1, 1, 13, 0, 0, 0, time.UTC)},
				},
				NextToken: &token2,
			}
		case 3:
			// Third page (last)
			if r.URL.Query().Get("next_token") != token2 {
				t.Errorf("expected next_token=%s, got %s", token2, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[HeartRate]{
				Data: []HeartRate{
					{BPM: 78, Source: "ring", Timestamp: time.Date(2024, 1, 1, 14, 0, 0, 0, time.UTC)},
				},
				NextToken: nil,
			}
		default:
			t.Errorf("unexpected request count: %d", requestCount)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	params := DateTimeRangeParams{
		StartDatetime: "2024-01-01T00:00:00Z",
		EndDatetime:   "2024-01-02T00:00:00Z",
	}

	results, err := client.GetAllHeartRate(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllHeartRate() error: %v", err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}

	if len(results) != 5 {
		t.Errorf("expected 5 total items, got %d", len(results))
	}

	// Verify BPM values are correct
	expectedBPMs := []int{70, 72, 74, 76, 78}
	for i, result := range results {
		if result.BPM != expectedBPMs[i] {
			t.Errorf("item %d: expected BPM %d, got %d", i, expectedBPMs[i], result.BPM)
		}
	}
}

// Sleep Tests

func TestGetSleep_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/sleep" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[Sleep]{
			Data: []Sleep{
				{
					ID:               "sleep-1",
					Day:              "2024-01-01",
					BedtimeStart:     time.Date(2024, 1, 1, 22, 0, 0, 0, time.UTC),
					BedtimeEnd:       time.Date(2024, 1, 2, 6, 0, 0, 0, time.UTC),
					TimeInBed:        28800,
					Type:             "long_sleep",
					Period:           0,
					LowBatteryAlert:  false,
				},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	result, err := client.GetSleep(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetSleep() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "sleep-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetSleepByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/sleep/sleep-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Sleep{
			ID:               "sleep-123",
			Day:              "2024-01-15",
			BedtimeStart:     time.Date(2024, 1, 15, 22, 0, 0, 0, time.UTC),
			BedtimeEnd:       time.Date(2024, 1, 16, 6, 30, 0, 0, time.UTC),
			TimeInBed:        30600,
			Type:             "long_sleep",
			Period:           0,
			LowBatteryAlert:  false,
		})
	})
	defer server.Close()

	result, err := client.GetSleepByID(context.Background(), "test-user", "sleep-123")
	if err != nil {
		t.Fatalf("GetSleepByID() error: %v", err)
	}

	if result.ID != "sleep-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.TimeInBed != 30600 {
		t.Errorf("unexpected TimeInBed: %d", result.TimeInBed)
	}
}

func TestGetSleepByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetSleepByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllSleep_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[Sleep]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[Sleep]{
				Data: []Sleep{
					{ID: "sleep-1", Day: "2024-01-01", BedtimeStart: time.Now(), BedtimeEnd: time.Now(), TimeInBed: 28800, Type: "long_sleep", LowBatteryAlert: false},
					{ID: "sleep-2", Day: "2024-01-02", BedtimeStart: time.Now(), BedtimeEnd: time.Now(), TimeInBed: 27000, Type: "long_sleep", LowBatteryAlert: false},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page (last)
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Sleep]{
				Data: []Sleep{
					{ID: "sleep-3", Day: "2024-01-03", BedtimeStart: time.Now(), BedtimeEnd: time.Now(), TimeInBed: 29000, Type: "long_sleep", LowBatteryAlert: false},
				},
				NextToken: nil,
			}
		default:
			t.Errorf("unexpected request count: %d", requestCount)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllSleep(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllSleep() error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"sleep-1", "sleep-2", "sleep-3"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Sleep Time Tests

func TestGetSleepTime_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/sleep_time" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		optimalStart := time.Date(2024, 1, 1, 22, 0, 0, 0, time.UTC)
		optimalEnd := time.Date(2024, 1, 1, 23, 30, 0, 0, time.UTC)
		recommendation := "improve"
		status := "not_enough_nights"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[SleepTime]{
			Data: []SleepTime{
				{
					ID:                  "sleeptime-1",
					Day:                 "2024-01-01",
					OptimalBedtimeStart: &optimalStart,
					OptimalBedtimeEnd:   &optimalEnd,
					Recommendation:      &recommendation,
					Status:              &status,
				},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	result, err := client.GetSleepTime(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetSleepTime() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "sleeptime-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetSleepTimeByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/sleep_time/sleeptime-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		optimalStart := time.Date(2024, 1, 15, 22, 30, 0, 0, time.UTC)
		optimalEnd := time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC)
		recommendation := "improve"
		status := "good"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(SleepTime{
			ID:                  "sleeptime-123",
			Day:                 "2024-01-15",
			OptimalBedtimeStart: &optimalStart,
			OptimalBedtimeEnd:   &optimalEnd,
			Recommendation:      &recommendation,
			Status:              &status,
		})
	})
	defer server.Close()

	result, err := client.GetSleepTimeByID(context.Background(), "test-user", "sleeptime-123")
	if err != nil {
		t.Fatalf("GetSleepTimeByID() error: %v", err)
	}

	if result.ID != "sleeptime-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Recommendation == nil || *result.Recommendation != "improve" {
		t.Errorf("unexpected Recommendation: %v", result.Recommendation)
	}
}

func TestGetSleepTimeByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetSleepTimeByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllSleepTime_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[SleepTime]{
			Data: []SleepTime{
				{ID: "sleeptime-1", Day: "2024-01-01"},
				{ID: "sleeptime-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllSleepTime(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllSleepTime() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Context Cancellation Tests

func TestGetHeartRate_ContextCanceled(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	params := DateTimeRangeParams{
		StartDatetime: "2024-01-01T00:00:00Z",
		EndDatetime:   "2024-01-02T00:00:00Z",
	}

	_, err := client.GetHeartRate(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetAllSleep_ContextCanceled(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First page succeeds
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(ListResponse[Sleep]{
				Data: []Sleep{
					{ID: "sleep-1", Day: "2024-01-01", BedtimeStart: time.Now(), BedtimeEnd: time.Now(), TimeInBed: 28800, Type: "long_sleep", LowBatteryAlert: false},
				},
				NextToken: &token1,
			})
		} else {
			// Second page is slow
			time.Sleep(100 * time.Millisecond)
			w.WriteHeader(http.StatusOK)
		}
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	_, err := client.GetAllSleep(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context error")
	}
}

// DateTimeRangeParams Tests

func TestDateTimeRangeParams_ToQuery(t *testing.T) {
	tests := []struct {
		name   string
		params DateTimeRangeParams
		want   map[string]string
	}{
		{
			name: "all fields",
			params: DateTimeRangeParams{
				StartDatetime: "2024-01-01T00:00:00Z",
				EndDatetime:   "2024-01-31T23:59:59Z",
				NextToken:     "token123",
			},
			want: map[string]string{
				"start_datetime": "2024-01-01T00:00:00Z",
				"end_datetime":   "2024-01-31T23:59:59Z",
				"next_token":     "token123",
			},
		},
		{
			name: "only datetimes",
			params: DateTimeRangeParams{
				StartDatetime: "2024-01-01T00:00:00Z",
				EndDatetime:   "2024-01-31T23:59:59Z",
			},
			want: map[string]string{
				"start_datetime": "2024-01-01T00:00:00Z",
				"end_datetime":   "2024-01-31T23:59:59Z",
			},
		},
		{
			name:   "empty",
			params: DateTimeRangeParams{},
			want:   map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := tt.params.ToQuery()

			// Check expected values are present
			for key, expectedValue := range tt.want {
				if got := query.Get(key); got != expectedValue {
					t.Errorf("query.Get(%s) = %s, want %s", key, got, expectedValue)
				}
			}

			// Check no extra values
			if len(query) != len(tt.want) {
				t.Errorf("query has %d values, want %d", len(query), len(tt.want))
			}
		})
	}
}
