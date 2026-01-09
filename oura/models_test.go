package oura

import (
	"encoding/json"
	"testing"
	"time"
)

func TestListResponse_HasMore(t *testing.T) {
	tests := []struct {
		name      string
		nextToken *string
		expected  bool
	}{
		{
			name:      "nil token",
			nextToken: nil,
			expected:  false,
		},
		{
			name:      "empty token",
			nextToken: ptr(""),
			expected:  false,
		},
		{
			name:      "valid token",
			nextToken: ptr("abc123"),
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := &ListResponse[DailyActivity]{
				Data:      []DailyActivity{},
				NextToken: tt.nextToken,
			}
			if got := resp.HasMore(); got != tt.expected {
				t.Errorf("HasMore() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestDailyActivity_JSON(t *testing.T) {
	jsonData := `{
		"id": "abc123",
		"day": "2024-01-15",
		"score": 85,
		"active_calories": 450,
		"average_met_minutes": 1.5,
		"steps": 8500,
		"total_calories": 2100,
		"timestamp": "2024-01-15T00:00:00Z"
	}`

	var activity DailyActivity
	if err := json.Unmarshal([]byte(jsonData), &activity); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if activity.ID != "abc123" {
		t.Errorf("ID = %q, want %q", activity.ID, "abc123")
	}
	if activity.Day != "2024-01-15" {
		t.Errorf("Day = %q, want %q", activity.Day, "2024-01-15")
	}
	if activity.Score == nil || *activity.Score != 85 {
		t.Errorf("Score = %v, want 85", activity.Score)
	}
	if activity.ActiveCalories != 450 {
		t.Errorf("ActiveCalories = %d, want 450", activity.ActiveCalories)
	}
	if activity.Steps != 8500 {
		t.Errorf("Steps = %d, want 8500", activity.Steps)
	}
}

func TestDailySleep_JSON(t *testing.T) {
	jsonData := `{
		"id": "sleep123",
		"day": "2024-01-15",
		"score": 78,
		"contributors": {
			"deep_sleep": 80,
			"efficiency": 75
		},
		"timestamp": "2024-01-15T08:00:00Z"
	}`

	var sleep DailySleep
	if err := json.Unmarshal([]byte(jsonData), &sleep); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if sleep.ID != "sleep123" {
		t.Errorf("ID = %q, want %q", sleep.ID, "sleep123")
	}
	if sleep.Score == nil || *sleep.Score != 78 {
		t.Errorf("Score = %v, want 78", sleep.Score)
	}
	if sleep.Contributors == nil {
		t.Error("Contributors should not be nil")
	}
}

func TestDailyReadiness_JSON(t *testing.T) {
	jsonData := `{
		"id": "readiness123",
		"day": "2024-01-15",
		"score": 82,
		"temperature_deviation": 0.15,
		"temperature_trend_deviation": -0.05,
		"timestamp": "2024-01-15T06:00:00Z"
	}`

	var readiness DailyReadiness
	if err := json.Unmarshal([]byte(jsonData), &readiness); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if readiness.Score == nil || *readiness.Score != 82 {
		t.Errorf("Score = %v, want 82", readiness.Score)
	}
	if readiness.TemperatureDeviation == nil || *readiness.TemperatureDeviation != 0.15 {
		t.Errorf("TemperatureDeviation = %v, want 0.15", readiness.TemperatureDeviation)
	}
}

func TestDailySpO2_JSON(t *testing.T) {
	jsonData := `{
		"id": "spo2-123",
		"day": "2024-01-15",
		"spo2_percentage": {
			"average": 97.5
		},
		"breathing_disturbance_index": 2.3
	}`

	var spo2 DailySpO2
	if err := json.Unmarshal([]byte(jsonData), &spo2); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if spo2.SpO2Percentage.Average != 97.5 {
		t.Errorf("SpO2Percentage.Average = %f, want 97.5", spo2.SpO2Percentage.Average)
	}
	if spo2.BreathingDisturbanceIndex == nil || *spo2.BreathingDisturbanceIndex != 2.3 {
		t.Errorf("BreathingDisturbanceIndex = %v, want 2.3", spo2.BreathingDisturbanceIndex)
	}
}

func TestHeartRate_JSON(t *testing.T) {
	jsonData := `{
		"bpm": 72,
		"source": "awake",
		"timestamp": "2024-01-15T14:30:00Z"
	}`

	var hr HeartRate
	if err := json.Unmarshal([]byte(jsonData), &hr); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if hr.BPM != 72 {
		t.Errorf("BPM = %d, want 72", hr.BPM)
	}
	if hr.Source != "awake" {
		t.Errorf("Source = %q, want %q", hr.Source, "awake")
	}
}

func TestSleep_JSON(t *testing.T) {
	jsonData := `{
		"id": "sleep-period-123",
		"day": "2024-01-15",
		"bedtime_start": "2024-01-14T23:00:00Z",
		"bedtime_end": "2024-01-15T07:00:00Z",
		"type": "long_sleep",
		"period": 0,
		"time_in_bed": 28800,
		"total_sleep_duration": 25200,
		"deep_sleep_duration": 5400,
		"light_sleep_duration": 14400,
		"rem_sleep_duration": 5400,
		"efficiency": 88,
		"average_heart_rate": 58.5,
		"average_hrv": 45,
		"low_battery_alert": false
	}`

	var sleep Sleep
	if err := json.Unmarshal([]byte(jsonData), &sleep); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if sleep.ID != "sleep-period-123" {
		t.Errorf("ID = %q, want %q", sleep.ID, "sleep-period-123")
	}
	if sleep.Type != "long_sleep" {
		t.Errorf("Type = %q, want %q", sleep.Type, "long_sleep")
	}
	if sleep.TimeInBed != 28800 {
		t.Errorf("TimeInBed = %d, want 28800", sleep.TimeInBed)
	}
	if sleep.TotalSleepDuration == nil || *sleep.TotalSleepDuration != 25200 {
		t.Errorf("TotalSleepDuration = %v, want 25200", sleep.TotalSleepDuration)
	}
	if sleep.Efficiency == nil || *sleep.Efficiency != 88 {
		t.Errorf("Efficiency = %v, want 88", sleep.Efficiency)
	}
	if sleep.LowBatteryAlert != false {
		t.Errorf("LowBatteryAlert = %v, want false", sleep.LowBatteryAlert)
	}
}

func TestWorkout_JSON(t *testing.T) {
	jsonData := `{
		"id": "workout-123",
		"activity": "running",
		"calories": 350.5,
		"day": "2024-01-15",
		"distance": 5000.0,
		"start_datetime": "2024-01-15T07:00:00Z",
		"end_datetime": "2024-01-15T07:45:00Z",
		"intensity": "moderate",
		"source": "manual"
	}`

	var workout Workout
	if err := json.Unmarshal([]byte(jsonData), &workout); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if workout.Activity != "running" {
		t.Errorf("Activity = %q, want %q", workout.Activity, "running")
	}
	if workout.Calories == nil || *workout.Calories != 350.5 {
		t.Errorf("Calories = %v, want 350.5", workout.Calories)
	}
	if workout.Distance == nil || *workout.Distance != 5000.0 {
		t.Errorf("Distance = %v, want 5000.0", workout.Distance)
	}
	if workout.Intensity != "moderate" {
		t.Errorf("Intensity = %q, want %q", workout.Intensity, "moderate")
	}
}

func TestPersonalInfo_JSON(t *testing.T) {
	jsonData := `{
		"id": "user-123",
		"age": 35,
		"weight": 70.5,
		"height": 175.0,
		"biological_sex": "male",
		"email": "user@example.com"
	}`

	var info PersonalInfo
	if err := json.Unmarshal([]byte(jsonData), &info); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if info.ID != "user-123" {
		t.Errorf("ID = %q, want %q", info.ID, "user-123")
	}
	if info.Age == nil || *info.Age != 35 {
		t.Errorf("Age = %v, want 35", info.Age)
	}
	if info.Weight == nil || *info.Weight != 70.5 {
		t.Errorf("Weight = %v, want 70.5", info.Weight)
	}
}

func TestRingConfiguration_JSON(t *testing.T) {
	jsonData := `{
		"id": "ring-123",
		"color": "silver",
		"design": "heritage",
		"firmware_version": "2.0.0",
		"hardware_type": "gen3",
		"set_up_at": "2024-01-01T10:00:00Z",
		"size": 10
	}`

	var config RingConfiguration
	if err := json.Unmarshal([]byte(jsonData), &config); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if config.Color != "silver" {
		t.Errorf("Color = %q, want %q", config.Color, "silver")
	}
	if config.HardwareType != "gen3" {
		t.Errorf("HardwareType = %q, want %q", config.HardwareType, "gen3")
	}
	if config.Size != 10 {
		t.Errorf("Size = %d, want 10", config.Size)
	}
}

func TestWebhookSubscription_JSON(t *testing.T) {
	jsonData := `{
		"id": "webhook-123",
		"callback_url": "https://example.com/webhook",
		"event_type": "create",
		"data_type": "daily_sleep",
		"verification_token": "token123",
		"expiration_time": "2024-02-15T00:00:00Z"
	}`

	var sub WebhookSubscription
	if err := json.Unmarshal([]byte(jsonData), &sub); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if sub.ID != "webhook-123" {
		t.Errorf("ID = %q, want %q", sub.ID, "webhook-123")
	}
	if sub.CallbackURL != "https://example.com/webhook" {
		t.Errorf("CallbackURL = %q, want %q", sub.CallbackURL, "https://example.com/webhook")
	}
	if sub.EventType != "create" {
		t.Errorf("EventType = %q, want %q", sub.EventType, "create")
	}
	if sub.DataType != "daily_sleep" {
		t.Errorf("DataType = %q, want %q", sub.DataType, "daily_sleep")
	}
}

func TestListResponse_JSON(t *testing.T) {
	jsonData := `{
		"data": [
			{"id": "1", "day": "2024-01-15", "score": 85, "timestamp": "2024-01-15T00:00:00Z"},
			{"id": "2", "day": "2024-01-16", "score": 90, "timestamp": "2024-01-16T00:00:00Z"}
		],
		"next_token": "page2"
	}`

	var resp ListResponse[DailySleep]
	if err := json.Unmarshal([]byte(jsonData), &resp); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if len(resp.Data) != 2 {
		t.Errorf("len(Data) = %d, want 2", len(resp.Data))
	}
	if !resp.HasMore() {
		t.Error("HasMore() = false, want true")
	}
	if resp.NextToken == nil || *resp.NextToken != "page2" {
		t.Errorf("NextToken = %v, want %q", resp.NextToken, "page2")
	}
}

func TestOptionalFields_Omitempty(t *testing.T) {
	// Test that optional fields are properly omitted when nil
	activity := DailyActivity{
		ID:             "test",
		Day:            "2024-01-15",
		ActiveCalories: 100,
		Steps:          1000,
		Timestamp:      time.Now(),
	}

	data, err := json.Marshal(activity)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Score is nil, so it should be omitted
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if _, exists := result["score"]; exists {
		t.Error("score should be omitted when nil")
	}
}

func TestEnhancedTag_JSON(t *testing.T) {
	jsonData := `{
		"id": "tag-123",
		"day": "2024-01-15",
		"text": "Feeling great",
		"timestamp": "2024-01-15T12:00:00Z",
		"tags": ["mood", "energy"],
		"comment": "Had a good workout"
	}`

	var tag EnhancedTag
	if err := json.Unmarshal([]byte(jsonData), &tag); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if tag.ID != "tag-123" {
		t.Errorf("ID = %q, want %q", tag.ID, "tag-123")
	}
	if len(tag.Tags) != 2 {
		t.Errorf("len(Tags) = %d, want 2", len(tag.Tags))
	}
	if tag.Comment == nil || *tag.Comment != "Had a good workout" {
		t.Errorf("Comment = %v, want %q", tag.Comment, "Had a good workout")
	}
}

func TestSession_JSON(t *testing.T) {
	jsonData := `{
		"id": "session-123",
		"day": "2024-01-15",
		"start_datetime": "2024-01-15T08:00:00Z",
		"end_datetime": "2024-01-15T08:30:00Z",
		"type": "meditation",
		"heart_rate_delta": -5,
		"hrv_delta": 10,
		"mood_delta": 2,
		"motion_count": 3
	}`

	var session Session
	if err := json.Unmarshal([]byte(jsonData), &session); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if session.Type != "meditation" {
		t.Errorf("Type = %q, want %q", session.Type, "meditation")
	}
	if session.HeartRateDelta == nil || *session.HeartRateDelta != -5 {
		t.Errorf("HeartRateDelta = %v, want -5", session.HeartRateDelta)
	}
	if session.HRVDelta == nil || *session.HRVDelta != 10 {
		t.Errorf("HRVDelta = %v, want 10", session.HRVDelta)
	}
}

// Helper function to create a pointer to a string
func ptr(s string) *string {
	return &s
}
