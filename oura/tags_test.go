package oura

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// Enhanced Tag Tests

func TestGetEnhancedTag_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/enhanced_tag" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		text := "Morning coffee"
		tagTypeCode := "caffeine"
		startTime := time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC)
		endTime := time.Date(2024, 1, 1, 8, 30, 0, 0, time.UTC)
		comment := "Felt energized"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[EnhancedTag]{
			Data: []EnhancedTag{
				{
					ID:          "tag-1",
					Day:         "2024-01-01",
					Text:        &text,
					Timestamp:   time.Date(2024, 1, 1, 8, 0, 0, 0, time.UTC),
					Tags:        []string{"coffee", "morning"},
					TagTypeCode: &tagTypeCode,
					StartTime:   &startTime,
					EndTime:     &endTime,
					Comment:     &comment,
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

	result, err := client.GetEnhancedTag(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetEnhancedTag() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "tag-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if len(result.Data[0].Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(result.Data[0].Tags))
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetEnhancedTagByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/enhanced_tag/tag-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		text := "Evening workout"
		tagTypeCode := "exercise"
		comment := "High intensity"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(EnhancedTag{
			ID:          "tag-123",
			Day:         "2024-01-15",
			Text:        &text,
			Timestamp:   time.Date(2024, 1, 15, 18, 0, 0, 0, time.UTC),
			Tags:        []string{"workout", "cardio"},
			TagTypeCode: &tagTypeCode,
			Comment:     &comment,
		})
	})
	defer server.Close()

	result, err := client.GetEnhancedTagByID(context.Background(), "test-user", "tag-123")
	if err != nil {
		t.Fatalf("GetEnhancedTagByID() error: %v", err)
	}

	if result.ID != "tag-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Text == nil || *result.Text != "Evening workout" {
		t.Errorf("unexpected Text: %v", result.Text)
	}
	if result.TagTypeCode == nil || *result.TagTypeCode != "exercise" {
		t.Errorf("unexpected TagTypeCode: %v", result.TagTypeCode)
	}
}

func TestGetEnhancedTagByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetEnhancedTagByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllEnhancedTag_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[EnhancedTag]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[EnhancedTag]{
				Data: []EnhancedTag{
					{ID: "tag-1", Day: "2024-01-01", Timestamp: time.Now(), Tags: []string{"tag1"}},
					{ID: "tag-2", Day: "2024-01-02", Timestamp: time.Now(), Tags: []string{"tag2"}},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page (last)
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[EnhancedTag]{
				Data: []EnhancedTag{
					{ID: "tag-3", Day: "2024-01-03", Timestamp: time.Now(), Tags: []string{"tag3"}},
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

	results, err := client.GetAllEnhancedTag(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllEnhancedTag() error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"tag-1", "tag-2", "tag-3"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Tag Tests (Deprecated)

func TestGetTag_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/tag" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("start_date") != "2024-01-01" {
			t.Errorf("unexpected start_date: %s", r.URL.Query().Get("start_date"))
		}
		if r.URL.Query().Get("end_date") != "2024-01-31" {
			t.Errorf("unexpected end_date: %s", r.URL.Query().Get("end_date"))
		}

		text := "Healthy meal"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ListResponse[Tag]{
			Data: []Tag{
				{
					ID:        "tag-1",
					Day:       "2024-01-01",
					Text:      &text,
					Timestamp: time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC),
					Tags:      []string{"nutrition", "healthy"},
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

	result, err := client.GetTag(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetTag() error: %v", err)
	}

	if len(result.Data) != 1 {
		t.Errorf("expected 1 item, got %d", len(result.Data))
	}

	if result.Data[0].ID != "tag-1" {
		t.Errorf("unexpected ID: %s", result.Data[0].ID)
	}

	if len(result.Data[0].Tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(result.Data[0].Tags))
	}

	if result.HasMore() {
		t.Error("expected no more pages")
	}
}

func TestGetTagByID_Success(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.URL.Path != "/v2/usercollection/tag/tag-123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		text := "Rest day"

		// Return mock response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Tag{
			ID:        "tag-123",
			Day:       "2024-01-15",
			Text:      &text,
			Timestamp: time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
			Tags:      []string{"recovery", "rest"},
		})
	})
	defer server.Close()

	result, err := client.GetTagByID(context.Background(), "test-user", "tag-123")
	if err != nil {
		t.Fatalf("GetTagByID() error: %v", err)
	}

	if result.ID != "tag-123" {
		t.Errorf("unexpected ID: %s", result.ID)
	}
	if result.Text == nil || *result.Text != "Rest day" {
		t.Errorf("unexpected Text: %v", result.Text)
	}
}

func TestGetTagByID_NotFound(t *testing.T) {
	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "not found",
		})
	})
	defer server.Close()

	_, err := client.GetTagByID(context.Background(), "test-user", "nonexistent")
	if err == nil {
		t.Error("expected error for not found")
	}

	if !IsNotFound(err) {
		t.Errorf("expected NotFound error, got: %v", err)
	}
}

func TestGetAllTag_MultiPage(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"
	token2 := "token-page-3"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++

		var response ListResponse[Tag]

		switch requestCount {
		case 1:
			// First page
			response = ListResponse[Tag]{
				Data: []Tag{
					{ID: "tag-1", Day: "2024-01-01", Timestamp: time.Now(), Tags: []string{"tag1"}},
				},
				NextToken: &token1,
			}
		case 2:
			// Second page
			if r.URL.Query().Get("next_token") != token1 {
				t.Errorf("expected next_token=%s, got %s", token1, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Tag]{
				Data: []Tag{
					{ID: "tag-2", Day: "2024-01-02", Timestamp: time.Now(), Tags: []string{"tag2"}},
				},
				NextToken: &token2,
			}
		case 3:
			// Third page (last)
			if r.URL.Query().Get("next_token") != token2 {
				t.Errorf("expected next_token=%s, got %s", token2, r.URL.Query().Get("next_token"))
			}
			response = ListResponse[Tag]{
				Data: []Tag{
					{ID: "tag-3", Day: "2024-01-03", Timestamp: time.Now(), Tags: []string{"tag3"}},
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

	results, err := client.GetAllTag(context.Background(), "test-user", params)
	if err != nil {
		t.Fatalf("GetAllTag() error: %v", err)
	}

	if requestCount != 3 {
		t.Errorf("expected 3 requests, got %d", requestCount)
	}

	if len(results) != 3 {
		t.Errorf("expected 3 total items, got %d", len(results))
	}

	// Verify IDs
	expectedIDs := []string{"tag-1", "tag-2", "tag-3"}
	for i, result := range results {
		if result.ID != expectedIDs[i] {
			t.Errorf("item %d: expected ID %s, got %s", i, expectedIDs[i], result.ID)
		}
	}
}

// Context Cancellation Tests

func TestGetEnhancedTag_ContextCanceled(t *testing.T) {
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

	_, err := client.GetEnhancedTag(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context deadline error")
	}
}

func TestGetAllTag_ContextCanceled(t *testing.T) {
	requestCount := 0
	token1 := "token-page-2"

	client, server, _ := setupTestClient(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			// First page succeeds
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(ListResponse[Tag]{
				Data: []Tag{
					{ID: "tag-1", Day: "2024-01-01", Timestamp: time.Now(), Tags: []string{"tag1"}},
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

	_, err := client.GetAllTag(ctx, "test-user", params)
	if err == nil {
		t.Error("expected context error")
	}
}
