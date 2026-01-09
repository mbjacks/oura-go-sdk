package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Workout Tests

func TestGetWorkout_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/workout" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		calories := 450.5
		distance := 5000.0
		label := "Morning Run"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[Workout]{
			Data: []Workout{
				{
					ID:            "workout-1",
					Activity:      "running",
					Calories:      &calories,
					Day:           "2024-01-01",
					Distance:      &distance,
					EndDatetime:   time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
					Intensity:     "moderate",
					Label:         &label,
					Source:        "manual",
					StartDatetime: time.Date(2024, 1, 1, 7, 0, 0, 0, time.UTC),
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

	result, err := client.GetWorkout(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetWorkout() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "workout-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.Data[0].Activity != "running" {
		t.Errorf("unexpected Activity: %s", result.Data[0].Activity)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetWorkoutByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/workout/workout-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		calories := 550.0
		distance := 7500.0
		label := "Evening Workout"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Workout{
			ID:            "workout-123",
			Activity:      "cycling",
			Calories:      &calories,
			Day:           "2024-01-15",
			Distance:      &distance,
			EndDatetime:   time.Date(2024, 1, 15, 19, 30, 0, 0, time.UTC),
			Intensity:     "high",
			Label:         &label,
			Source:        "autodetected",
			StartDatetime: time.Date(2024, 1, 15, 18, 0, 0, 0, time.UTC),
		})
	})
	defer server.Close()

	result, err := client.GetWorkoutByID(context.Background(), "test-user", "workout-123")
	if err != nil {
		t.Fatalf("GetWorkoutByID() error: %v", err)
	}

	if result.ID != "workout-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Activity != "cycling" {
		t.Errorf("unexpected Activity: %s", result.Activity)
	}
	if result.Intensity != "high" {
		t.Errorf("unexpected Intensity: %s", result.Intensity)
	}
}

func TestGetWorkoutByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetWorkoutByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllWorkout_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[Workout]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[Workout]{
				Data: []Workout{
					{ID: "workout-1", Activity: "running", Day: "2024-01-01", StartDatetime: time.Now(), EndDatetime: time.Now(), Intensity: "moderate", Source: "manual"},
					{ID: "workout-2", Activity: "cycling", Day: "2024-01-02", StartDatetime: time.Now(), EndDatetime: time.Now(), Intensity: "high", Source: "manual"},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page (last)
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Workout]{
				Data: []Workout{
					{ID: "workout-3", Activity: "swimming", Day: "2024-01-03", StartDatetime: time.Now(), EndDatetime: time.Now(), Intensity: "moderate", Source: "manual"},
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

	results, err := client.GetAllWorkout(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllWorkout() error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"workout-1", "workout-2", "workout-3"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Session Tests

func TestGetSession_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/session" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		heartRateDelta := 5
		hrvDelta := 10
		moodDelta := 3
		motionCount := 15

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[Session]{
			Data: []Session{
				{
					ID:             "session-1",
					Day:            "2024-01-01",
					StartDatetime:  time.Date(2024, 1, 1, 14, 0, 0, 0, time.UTC),
					EndDatetime:    time.Date(2024, 1, 1, 14, 15, 0, 0, time.UTC),
					Type:           "meditation",
					HeartRateDelta: &heartRateDelta,
					HRVDelta:       &hrvDelta,
					MoodDelta:      &moodDelta,
					MotionCount:    &motionCount,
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

	result, err := client.GetSession(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetSession() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "session-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if result.Data[0].Type != "meditation" {
		t.Errorf("unexpected Type: %s", result.Data[0].Type)
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetSessionByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/session/session-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		heartRateDelta := -8
		hrvDelta := 20
		moodDelta := 5

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Session{
			ID:             "session-123",
			Day:            "2024-01-15",
			StartDatetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			EndDatetime:    time.Date(2024, 1, 15, 10, 20, 0, 0, time.UTC),
			Type:           "breathing",
			HeartRateDelta: &heartRateDelta,
			HRVDelta:       &hrvDelta,
			MoodDelta:      &moodDelta,
		})
	})
	defer server.Close()

	result, err := client.GetSessionByID(context.Background(), "test-user", "session-123")
	if err != nil {
		t.Fatalf("GetSessionByID() error: %v", err)
	}

	if result.ID != "session-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Type != "breathing" {
		t.Errorf("unexpected Type: %s", result.Type)
	}
	if result.HRVDelta == nil || *result.HRVDelta != 20 {
		t.Errorf("unexpected HRVDelta: %v", result.HRVDelta)
	}
}

func TestGetSessionByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetSessionByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllSession_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"
	token2 := "token-page-3"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[Session]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[Session]{
				Data: []Session{
					{ID: "session-1", Day: "2024-01-01", Type: "meditation", StartDatetime: time.Now(), EndDatetime: time.Now()},
					{ID: "session-2", Day: "2024-01-02", Type: "breathing", StartDatetime: time.Now(), EndDatetime: time.Now()},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Session]{
				Data: []Session{
					{ID: "session-3", Day: "2024-01-03", Type: "meditation", StartDatetime: time.Now(), EndDatetime: time.Now()},
				},
				NextToken: &token2,
			}
		case 3:
			// Third page (last)
			if r.URL.Query().Get("next_token") != token2 {
				t.Errorf("expected next_token=%s, got %s", token2, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Session]{
				Data: []Session{
					{ID: "session-4", Day: "2024-01-04", Type: "breathing", StartDatetime: time.Now(), EndDatetime: time.Now()},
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

	results, err := client.GetAllSession(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllSession() error: %v", err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}

	if len(results) != 4 {
		t.Errorf("expected 4 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"session-1", "session-2", "session-3", "session-4"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Context Cancellation Tests

func TestGetWorkout_ContextCanceled(t *testing.T) {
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

	_, err := client.GetWorkout(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetAllSession_ContextCanceled(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First page succeeds
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(ListResponse[Session]{
				Data: []Session{
					{ID: "session-1", Day: "2024-01-01", Type: "meditation", StartDatetime: time.Now(), EndDatetime: time.Now()},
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

	_, err := client.GetAllSession(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context error")
	}
}
