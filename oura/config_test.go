package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Personal Info Tests

func TestGetPersonalInfo_Success(t *testing.T) {
	age := 30
	weight := 75.5
	height := 180.0
	biologicalSex := "male"
	email := "user@example.com"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/personal_info" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(PersonalInfo{
			ID:            "personal-info-1",
			Age:           &age,
			Weight:        &weight,
			Height:        &height,
			BiologicalSex: &biologicalSex,
			Email:         &email,
		})
	})
	defer server.Close()

	result, err := client.GetPersonalInfo(context.Background(), "test-user")
	if err != nil {
		t.Fatalf("GetPersonalInfo() error: %v", err)
	}

	if result.ID != "personal-info-1" {
		t.Errorf("unexpected ID: %s", result.ID)
	}

	if result.Age == nil || *result.Age != 30 {
		t.Errorf("unexpected Age: %v", result.Age)
	}

	if result.Weight == nil || *result.Weight != 75.5 {
		t.Errorf("unexpected Weight: %v", result.Weight)
	}

	if result.BiologicalSex == nil || *result.BiologicalSex != "male" {
		t.Errorf("unexpected BiologicalSex: %v", result.BiologicalSex)
	}
}

func TestGetPersonalInfo_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetPersonalInfo(context.Background(), "test-user")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

// Ring Configuration Tests

func TestGetRingConfiguration_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/ring_configuration" {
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
		json.NewEncoder(w).Encode(ListResponse[RingConfiguration]{
			Data: []RingConfiguration{
				{
					ID:              "ring-config-1",
					Color:           "silver",
					Design:          "heritage",
					FirmwareVersion: "2.3.1",
					HardwareType:    "gen3",
					SetUpAt:         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					Size:            9,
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

	result, err := client.GetRingConfiguration(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetRingConfiguration() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "ring-config-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.Data[0].Color != "silver" {
		t.Errorf("unexpected Color: %s", result.Data[0].Color)
	}

	if result.Data[0].Size != 9 {
		t.Errorf("unexpected Size: %d", result.Data[0].Size)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetRingConfigurationByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/ring_configuration/ring-config-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(RingConfiguration{
			ID:              "ring-config-123",
			Color:           "black",
			Design:          "balance",
			FirmwareVersion: "2.4.0",
			HardwareType:    "gen3",
			SetUpAt:         time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
			Size:            10,
		})
	})
	defer server.Close()

	result, err := client.GetRingConfigurationByID(context.Background(), "test-user", "ring-config-123")
	if err != nil {
		t.Fatalf("GetRingConfigurationByID() error: %v", err)
	}

	if result.ID != "ring-config-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Color != "black" {
		t.Errorf("unexpected Color: %s", result.Color)
	}
	if result.FirmwareVersion != "2.4.0" {
		t.Errorf("unexpected FirmwareVersion: %s", result.FirmwareVersion)
	}
}

func TestGetRingConfigurationByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetRingConfigurationByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllRingConfiguration_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[RingConfiguration]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[RingConfiguration]{
				Data: []RingConfiguration{
					{ID: "ring-config-1", Color: "silver", Design: "heritage", FirmwareVersion: "2.0.0", HardwareType: "gen3", SetUpAt: time.Now(), Size: 8},
					{ID: "ring-config-2", Color: "black", Design: "balance", FirmwareVersion: "2.1.0", HardwareType: "gen3", SetUpAt: time.Now(), Size: 9},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page (last)
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[RingConfiguration]{
				Data: []RingConfiguration{
					{ID: "ring-config-3", Color: "gold", Design: "horizon", FirmwareVersion: "2.2.0", HardwareType: "gen3", SetUpAt: time.Now(), Size: 10},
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

	results, err := client.GetAllRingConfiguration(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllRingConfiguration() error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"ring-config-1", "ring-config-2", "ring-config-3"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Rest Mode Period Tests

func TestGetRestModePeriod_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/rest_mode_period" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		endDay := "2024-01-05"
		endTime := time.Date(2024, 1, 5, 8, 0, 0, 0, time.UTC)

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[RestModePeriod]{
			Data: []RestModePeriod{
				{
					ID:        "rest-mode-1",
					EndDay:    &endDay,
					EndTime:   &endTime,
					Episodes: []RestModeEpisode{
						{
							Tags:      []string{"sick", "recovering"},
							Timestamp: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
						},
					},
					StartDay:  "2024-01-01",
					StartTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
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

	result, err := client.GetRestModePeriod(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetRestModePeriod() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "rest-mode-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.Data[0].StartDay != "2024-01-01" {
		t.Errorf("unexpected StartDay: %s", result.Data[0].StartDay)
	}

	if len(result.Data[0].Episodes) != 1 {
		t.Errorf("expected 1 episode, got %d", len(result.Data[0].Episodes))
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetRestModePeriodByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/rest_mode_period/rest-mode-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		endDay := "2024-01-10"
		endTime := time.Date(2024, 1, 10, 12, 0, 0, 0, time.UTC)

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(RestModePeriod{
			ID:        "rest-mode-123",
			EndDay:    &endDay,
			EndTime:   &endTime,
			Episodes: []RestModeEpisode{
				{
					Tags:      []string{"vacation"},
					Timestamp: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
				},
			},
			StartDay:  "2024-01-05",
			StartTime: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		})
	})
	defer server.Close()

	result, err := client.GetRestModePeriodByID(context.Background(), "test-user", "rest-mode-123")
	if err != nil {
		t.Fatalf("GetRestModePeriodByID() error: %v", err)
	}

	if result.ID != "rest-mode-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.StartDay != "2024-01-05" {
		t.Errorf("unexpected StartDay: %s", result.StartDay)
	}
}

func TestGetRestModePeriodByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetRestModePeriodByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllRestModePeriod_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[RestModePeriod]{
			Data: []RestModePeriod{
				{ID: "rest-mode-1", StartDay: "2024-01-01", StartTime: time.Now(), Episodes: []RestModeEpisode{}},
				{ID: "rest-mode-2", StartDay: "2024-01-15", StartTime: time.Now(), Episodes: []RestModeEpisode{}},
			},
			NextToken: nil,
		})
	})
	defer server.Close()

	params := DateRangeParams{
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	results, err := client.GetAllRestModePeriod(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllRestModePeriod() error: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("expected 2 items, got %d", len(results))
	}
}

// VO2 Max Tests

func TestGetVO2Max_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/vo2_max" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		vo2max := 42.5

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[VO2Max]{
			Data: []VO2Max{
				{
					ID:        "vo2max-1",
					Day:       "2024-01-01",
					VO2Max:    &vo2max,
					Timestamp: time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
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

	result, err := client.GetVO2Max(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetVO2Max() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "vo2max-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.Data[0].VO2Max == nil || *result.Data[0].VO2Max != 42.5 {
		t.Errorf("unexpected VO2Max: %v", result.Data[0].VO2Max)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetVO2MaxByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/vo2_max/vo2max-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		vo2max := 45.8

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(VO2Max{
			ID:        "vo2max-123",
			Day:       "2024-01-15",
			VO2Max:    &vo2max,
			Timestamp: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
		})
	})
	defer server.Close()

	result, err := client.GetVO2MaxByID(context.Background(), "test-user", "vo2max-123")
	if err != nil {
		t.Fatalf("GetVO2MaxByID() error: %v", err)
	}

	if result.ID != "vo2max-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.VO2Max == nil || *result.VO2Max != 45.8 {
		t.Errorf("unexpected VO2Max: %v", result.VO2Max)
	}
}

func TestGetVO2MaxByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetVO2MaxByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllVO2Max_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"
	token2 := "token-page-3"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[VO2Max]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[VO2Max]{
				Data: []VO2Max{
					{ID: "vo2max-1", Day: "2024-01-01", Timestamp: time.Now()},
					{ID: "vo2max-2", Day: "2024-01-02", Timestamp: time.Now()},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[VO2Max]{
				Data: []VO2Max{
					{ID: "vo2max-3", Day: "2024-01-03", Timestamp: time.Now()},
				},
				NextToken: &token2,
			}
		case 3:
			// Third page (last)
			if r.URL.Query().Get("next_token") != token2 {
				t.Errorf("expected next_token=%s, got %s", token2, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[VO2Max]{
				Data: []VO2Max{
					{ID: "vo2max-4", Day: "2024-01-04", Timestamp: time.Now()},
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

	results, err := client.GetAllVO2Max(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllVO2Max() error: %v", err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}

	if len(results) != 4 {
		t.Errorf("expected 4 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"vo2max-1", "vo2max-2", "vo2max-3", "vo2max-4"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Context Cancellation Tests

func TestGetPersonalInfo_ContextCanceled(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := client.GetPersonalInfo(ctx, "test-user")
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetRingConfiguration_ContextCanceled(t *testing.T) {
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

	_, err := client.GetRingConfiguration(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetAllVO2Max_ContextCanceled(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First page succeeds
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(ListResponse[VO2Max]{
				Data: []VO2Max{
					{ID: "vo2max-1", Day: "2024-01-01", Timestamp: time.Now()},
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

	_, err := client.GetAllVO2Max(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context error")
	}
}
