package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Test helpers

func setupTestClient(handler http.HandlerFunc) (*Client, *httptest.Server, *MemoryTokenStore) {
	server := httptest.NewServer(handler)
	tokenStore := NewMemoryTokenStore()

	client, _ := NewClient(&Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RedirectURI:  "http://localhost",
		BaseURL:      server.URL,
		TokenStore:   tokenStore,
	})

	// Save a valid token
	token := &Token{
		AccessToken:  "test-token",
		TokenType:    "Bearer",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(1 * time.Hour),
	}
	tokenStore.SaveToken(context.Background(), "test-user", token)

	return client, server, tokenStore
}

// Daily Activity Tests

func TestGetDailyActivity_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/daily_activity" {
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
		json.NewEncoder(w).Encode(ListResponse[DailyActivity]{
			Data: []DailyActivity{
				{
					ID:    "activity-1",
					Day:   "2024-01-01",
					Steps: 10000,
				},
				{
					ID:    "activity-2",
					Day:   "2024-01-02",
					Steps: 8000,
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

	result, err := client.GetDailyActivity(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailyActivity() error: %v", err)
	}

	if len(result.Data) != 2 {
		t.Errorf("expected 2 items, got %d", len(result.Data))
	}

	if result.Data[0].ID != "activity-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetDailyActivityByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/daily_activity/activity-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailyActivity{
			ID:    "activity-123",
			Day:   "2024-01-15",
			Steps: 12000,
		})
	})
	defer server.Close()

	result, err := client.GetDailyActivityByID(context.Background(), "test-user", "activity-123")
	if err != nil {
		t.Fatalf("GetDailyActivityByID() error: %v", err)
	}

	if result.ID != "activity-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Steps != 12000 {
		t.Errorf("unexpected Steps: %d", result.Steps)
	}
}

func TestGetDailyActivityByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetDailyActivityByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllDailyActivity_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"
	token2 := "token-page-3"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[DailyActivity]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[DailyActivity]{
				Data: []DailyActivity{
					{ID: "activity-1", Day: "2024-01-01"},
					{ID: "activity-2", Day: "2024-01-02"},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[DailyActivity]{
				Data: []DailyActivity{
					{ID: "activity-3", Day: "2024-01-03"},
					{ID: "activity-4", Day: "2024-01-04"},
				},
				NextToken: &token2,
			}
		case 3:
			// Third page (last)
			if r.URL.Query().Get("next_token") != token2 {
				t.Errorf("expected next_token=%s, got %s", token2, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[DailyActivity]{
				Data: []DailyActivity{
					{ID: "activity-5", Day: "2024-01-05"},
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

	results, err := client.GetAllDailyActivity(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailyActivity() error: %v", err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}

	if len(results) != 5 {
		t.Errorf("expected 5 total items, got %d", len(results))
	}

	// Verify all items are present
	expectedIDs := []string{"activity-1", "activity-2", "activity-3", "activity-4", "activity-5"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Daily Sleep Tests

func TestGetDailySleep_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_sleep" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{
			Data: []DailySleep{
				{
					ID:  "sleep-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailySleep(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailySleep() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailySleepByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_sleep/sleep-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailySleep{
			ID:  "sleep-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailySleepByID(context.Background(), "test-user", "sleep-123")
	if err != nil {
		t.Fatalf("GetDailySleepByID() error: %v", err)
	}

	if result.ID != "sleep-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailySleep_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySleep]{
			Data: []DailySleep{
				{ID: "sleep-1", Day: "2024-01-01"},
				{ID: "sleep-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailySleep(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailySleep() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Daily Readiness Tests

func TestGetDailyReadiness_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_readiness" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyReadiness]{
			Data: []DailyReadiness{
				{
					ID:  "readiness-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailyReadiness(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailyReadiness() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailyReadinessByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_readiness/readiness-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailyReadiness{
			ID:  "readiness-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailyReadinessByID(context.Background(), "test-user", "readiness-123")
	if err != nil {
		t.Fatalf("GetDailyReadinessByID() error: %v", err)
	}

	if result.ID != "readiness-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailyReadiness_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyReadiness]{
			Data: []DailyReadiness{
				{ID: "readiness-1", Day: "2024-01-01"},
				{ID: "readiness-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailyReadiness(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailyReadiness() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Daily SpO2 Tests

func TestGetDailySpO2_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_spo2" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySpO2]{
			Data: []DailySpO2{
				{
					ID:  "spo2-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailySpO2(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailySpO2() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailySpO2ByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_spo2/spo2-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailySpO2{
			ID:  "spo2-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailySpO2ByID(context.Background(), "test-user", "spo2-123")
	if err != nil {
		t.Fatalf("GetDailySpO2ByID() error: %v", err)
	}

	if result.ID != "spo2-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailySpO2_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailySpO2]{
			Data: []DailySpO2{
				{ID: "spo2-1", Day: "2024-01-01"},
				{ID: "spo2-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailySpO2(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailySpO2() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Context Cancellation Tests

func TestGetDailyActivity_ContextCanceled(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	_, err := client.GetDailyActivity(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetAllDailySleep_ContextCanceled(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First page succeeds
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(ListResponse[DailySleep]{
				Data: []DailySleep{
					{ID: "sleep-1", Day: "2024-01-01"},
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

	_, err := client.GetAllDailySleep(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context error")
	}
}

// DateRangeParams Tests

func TestDateRangeParams_ToQuery(t *testing.T) {
	tests := []struct {
		name   string
		params DateRangeParams
		want   map[string]string
	}{
		{
			name: "all fields",
			params: DateRangeParams{
				StartDate: "2024-01-01",
				EndDate:   "2024-01-31",
				NextToken: "token123",
			},
			want: map[string]string{
				"start_date": "2024-01-01",
				"end_date":   "2024-01-31",
				"next_token": "token123",
			},
		},
		{
			name: "only dates",
			params: DateRangeParams{
				StartDate: "2024-01-01",
				EndDate:   "2024-01-31",
			},
			want: map[string]string{
				"start_date": "2024-01-01",
				"end_date":   "2024-01-31",
			},
		},
		{
			name:   "empty",
			params: DateRangeParams{},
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

// Daily Stress Tests

func TestGetDailyStress_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_stress" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyStress]{
			Data: []DailyStress{
				{
					ID:  "stress-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailyStress(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailyStress() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailyStressByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_stress/stress-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailyStress{
			ID:  "stress-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailyStressByID(context.Background(), "test-user", "stress-123")
	if err != nil {
		t.Fatalf("GetDailyStressByID() error: %v", err)
	}

	if result.ID != "stress-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailyStress_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyStress]{
			Data: []DailyStress{
				{ID: "stress-1", Day: "2024-01-01"},
				{ID: "stress-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailyStress(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailyStress() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Daily Resilience Tests

func TestGetDailyResilience_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_resilience" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyResilience]{
			Data: []DailyResilience{
				{
					ID:  "resilience-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailyResilience(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailyResilience() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailyResilienceByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_resilience/resilience-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailyResilience{
			ID:  "resilience-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailyResilienceByID(context.Background(), "test-user", "resilience-123")
	if err != nil {
		t.Fatalf("GetDailyResilienceByID() error: %v", err)
	}

	if result.ID != "resilience-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailyResilience_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyResilience]{
			Data: []DailyResilience{
				{ID: "resilience-1", Day: "2024-01-01"},
				{ID: "resilience-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailyResilience(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailyResilience() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// Daily Cardiovascular Age Tests

func TestGetDailyCardiovascularAge_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_cardiovascular_age" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyCardiovascularAge]{
			Data: []DailyCardiovascularAge{
				{
					ID:  "cardio-1",
					Day: "2024-01-01",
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

	result, err := client.GetDailyCardiovascularAge(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetDailyCardiovascularAge() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}
}

func TestGetDailyCardiovascularAgeByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/usercollection/daily_cardiovascular_age/cardio-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(DailyCardiovascularAge{
			ID:  "cardio-123",
			Day: "2024-01-15",
		})
	})
	defer server.Close()

	result, err := client.GetDailyCardiovascularAgeByID(context.Background(), "test-user", "cardio-123")
	if err != nil {
		t.Fatalf("GetDailyCardiovascularAgeByID() error: %v", err)
	}

	if result.ID != "cardio-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
}

func TestGetAllDailyCardiovascularAge_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[DailyCardiovascularAge]{
			Data: []DailyCardiovascularAge{
				{ID: "cardio-1", Day: "2024-01-01"},
				{ID: "cardio-2", Day: "2024-01-02"},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllDailyCardiovascularAge(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllDailyCardiovascularAge() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}
