package oura

import (
	"net/url"
	"time"
)

// ListResponse is a generic wrapper for paginated API responses.
type ListResponse[T any] struct {
	Data      []T     `json:"data"`
	NextToken *string `json:"next_token,omitempty"`
}

// HasMore reports whether there are more pages available.
func (r *ListResponse[T]) HasMore() bool {
	return r.NextToken != nil && *r.NextToken != ""
}

// DailyActivity represents daily activity data from the Oura API.
type DailyActivity struct {
	ID                        string                 `json:"id"`
	Day                       string                 `json:"day"`
	Class5Min                 *string                `json:"class_5_min,omitempty"`
	Score                     *int                   `json:"score,omitempty"`
	ActiveCalories            int                    `json:"active_calories"`
	AverageMetMinutes         float64                `json:"average_met_minutes"`
	Contributors              map[string]interface{} `json:"contributors,omitempty"`
	EquivalentWalkingDistance int                    `json:"equivalent_walking_distance"`
	HighActivityMetMinutes    int                    `json:"high_activity_met_minutes"`
	HighActivityTime          int                    `json:"high_activity_time"`
	InactivityAlerts          int                    `json:"inactivity_alerts"`
	LowActivityMetMinutes     int                    `json:"low_activity_met_minutes"`
	LowActivityTime           int                    `json:"low_activity_time"`
	MediumActivityMetMinutes  int                    `json:"medium_activity_met_minutes"`
	MediumActivityTime        int                    `json:"medium_activity_time"`
	MET                       *METData               `json:"met,omitempty"`
	MetersToTarget            int                    `json:"meters_to_target"`
	NonWearTime               int                    `json:"non_wear_time"`
	RestingTime               int                    `json:"resting_time"`
	SedentaryMetMinutes       int                    `json:"sedentary_met_minutes"`
	SedentaryTime             int                    `json:"sedentary_time"`
	Steps                     int                    `json:"steps"`
	TargetCalories            int                    `json:"target_calories"`
	TargetMeters              int                    `json:"target_meters"`
	TotalCalories             int                    `json:"total_calories"`
	Timestamp                 time.Time              `json:"timestamp"`
}

// METData contains metabolic equivalent data.
type METData struct {
	Interval  float64   `json:"interval"`
	Items     []float64 `json:"items"`
	Timestamp time.Time `json:"timestamp"`
}

// DailySleep represents daily sleep summary data.
type DailySleep struct {
	ID           string                 `json:"id"`
	Day          string                 `json:"day"`
	Score        *int                   `json:"score,omitempty"`
	Contributors map[string]interface{} `json:"contributors,omitempty"`
	Timestamp    time.Time              `json:"timestamp"`
}

// DailyReadiness represents daily readiness data.
type DailyReadiness struct {
	ID                        string                 `json:"id"`
	Day                       string                 `json:"day"`
	Score                     *int                   `json:"score,omitempty"`
	TemperatureDeviation      *float64               `json:"temperature_deviation,omitempty"`
	TemperatureTrendDeviation *float64               `json:"temperature_trend_deviation,omitempty"`
	Contributors              map[string]interface{} `json:"contributors,omitempty"`
	Timestamp                 time.Time              `json:"timestamp"`
}

// DailySpO2 represents daily blood oxygen saturation data.
type DailySpO2 struct {
	ID                        string         `json:"id"`
	Day                       string         `json:"day"`
	SpO2Percentage            SpO2Percentage `json:"spo2_percentage"`
	BreathingDisturbanceIndex *float64       `json:"breathing_disturbance_index,omitempty"`
}

// SpO2Percentage contains SpO2 percentage statistics.
type SpO2Percentage struct {
	Average float64 `json:"average"`
}

// DailyStress represents daily stress data.
type DailyStress struct {
	ID             string  `json:"id"`
	Day            string  `json:"day"`
	StressHigh     *int    `json:"stress_high,omitempty"`
	RecoveryHigh   *int    `json:"recovery_high,omitempty"`
	DaySummary     *string `json:"day_summary,omitempty"`
}

// DailyResilience represents daily resilience data.
type DailyResilience struct {
	ID           string                  `json:"id"`
	Day          string                  `json:"day"`
	Level        *string                 `json:"level,omitempty"`
	Contributors *ResilienceContributors `json:"contributors,omitempty"`
}

// ResilienceContributors contains resilience score contributors.
type ResilienceContributors struct {
	SleepRecovery   float64 `json:"sleep_recovery"`
	DaytimeRecovery float64 `json:"daytime_recovery"`
	Stress          float64 `json:"stress"`
}

// DailyCardiovascularAge represents daily cardiovascular age data.
type DailyCardiovascularAge struct {
	ID          string `json:"id"`
	Day         string `json:"day"`
	VascularAge *int   `json:"vascular_age,omitempty"`
}

// HeartRate represents a heart rate sample.
type HeartRate struct {
	BPM       int       `json:"bpm"`
	Source    string    `json:"source"`
	Timestamp time.Time `json:"timestamp"`
}

// Sleep represents a detailed sleep period.
type Sleep struct {
	ID                    string         `json:"id"`
	AverageBreath         *float64       `json:"average_breath,omitempty"`
	AverageHeartRate      *float64       `json:"average_heart_rate,omitempty"`
	AverageHRV            *int           `json:"average_hrv,omitempty"`
	AwakeTime             *int           `json:"awake_time,omitempty"`
	BedtimeEnd            time.Time      `json:"bedtime_end"`
	BedtimeStart          time.Time      `json:"bedtime_start"`
	Day                   string         `json:"day"`
	DeepSleepDuration     *int           `json:"deep_sleep_duration,omitempty"`
	Efficiency            *int           `json:"efficiency,omitempty"`
	HeartRate             *HRVData       `json:"heart_rate,omitempty"`
	HRV                   *HRVData       `json:"hrv,omitempty"`
	Latency               *int           `json:"latency,omitempty"`
	LightSleepDuration    *int           `json:"light_sleep_duration,omitempty"`
	LowBatteryAlert       bool           `json:"low_battery_alert"`
	LowestHeartRate       *int           `json:"lowest_heart_rate,omitempty"`
	Movement30Sec         *string        `json:"movement_30_sec,omitempty"`
	Period                int            `json:"period"`
	Readiness             *SleepReadiness `json:"readiness,omitempty"`
	ReadinessScoreDelta   *int           `json:"readiness_score_delta,omitempty"`
	REMSleepDuration      *int           `json:"rem_sleep_duration,omitempty"`
	RestlessPeriods       *int           `json:"restless_periods,omitempty"`
	SleepAlgorithmVersion *string        `json:"sleep_algorithm_version,omitempty"`
	SleepPhase5Min        *string        `json:"sleep_phase_5_min,omitempty"`
	SleepScoreDelta       *int           `json:"sleep_score_delta,omitempty"`
	TimeInBed             int            `json:"time_in_bed"`
	TotalSleepDuration    *int           `json:"total_sleep_duration,omitempty"`
	Type                  string         `json:"type"`
}

// HRVData contains heart rate variability interval data.
type HRVData struct {
	Interval  float64 `json:"interval"`
	Items     []int   `json:"items"`
	Timestamp time.Time `json:"timestamp"`
}

// SleepReadiness contains readiness data associated with sleep.
type SleepReadiness struct {
	Contributors              map[string]int `json:"contributors,omitempty"`
	Score                     *int           `json:"score,omitempty"`
	TemperatureDeviation      *float64       `json:"temperature_deviation,omitempty"`
	TemperatureTrendDeviation *float64       `json:"temperature_trend_deviation,omitempty"`
}

// SleepTime represents recommended bedtime data.
type SleepTime struct {
	ID                  string     `json:"id"`
	Day                 string     `json:"day"`
	OptimalBedtimeStart *time.Time `json:"optimal_bedtime_start,omitempty"`
	OptimalBedtimeEnd   *time.Time `json:"optimal_bedtime_end,omitempty"`
	Recommendation      *string    `json:"recommendation,omitempty"`
	Status              *string    `json:"status,omitempty"`
}

// Workout represents a workout session.
type Workout struct {
	ID            string    `json:"id"`
	Activity      string    `json:"activity"`
	Calories      *float64  `json:"calories,omitempty"`
	Day           string    `json:"day"`
	Distance      *float64  `json:"distance,omitempty"`
	EndDatetime   time.Time `json:"end_datetime"`
	Intensity     string    `json:"intensity"`
	Label         *string   `json:"label,omitempty"`
	Source        string    `json:"source"`
	StartDatetime time.Time `json:"start_datetime"`
}

// Session represents an activity session (meditation, breathing, etc.).
type Session struct {
	ID             string    `json:"id"`
	Day            string    `json:"day"`
	StartDatetime  time.Time `json:"start_datetime"`
	EndDatetime    time.Time `json:"end_datetime"`
	Type           string    `json:"type"`
	HeartRateDelta *int      `json:"heart_rate_delta,omitempty"`
	HRVDelta       *int      `json:"hrv_delta,omitempty"`
	MoodDelta      *int      `json:"mood_delta,omitempty"`
	MotionCount    *int      `json:"motion_count,omitempty"`
}

// EnhancedTag represents an enhanced user-created tag.
type EnhancedTag struct {
	ID              string    `json:"id"`
	Day             string    `json:"day"`
	Text            *string   `json:"text,omitempty"`
	Timestamp       time.Time `json:"timestamp"`
	Tags            []string  `json:"tags"`
	TagTypeCode     *string   `json:"tag_type_code,omitempty"`
	StartTime       *time.Time `json:"start_time,omitempty"`
	EndTime         *time.Time `json:"end_time,omitempty"`
	Comment         *string   `json:"comment,omitempty"`
}

// Tag represents a simple user-created tag.
// Deprecated: Use EnhancedTag instead.
type Tag struct {
	ID        string    `json:"id"`
	Day       string    `json:"day"`
	Text      *string   `json:"text,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Tags      []string  `json:"tags"`
}

// PersonalInfo represents user profile information.
type PersonalInfo struct {
	ID            string   `json:"id"`
	Age           *int     `json:"age,omitempty"`
	Weight        *float64 `json:"weight,omitempty"`
	Height        *float64 `json:"height,omitempty"`
	BiologicalSex *string  `json:"biological_sex,omitempty"`
	Email         *string  `json:"email,omitempty"`
}

// RingConfiguration represents ring hardware settings.
type RingConfiguration struct {
	ID              string    `json:"id"`
	Color           string    `json:"color"`
	Design          string    `json:"design"`
	FirmwareVersion string    `json:"firmware_version"`
	HardwareType    string    `json:"hardware_type"`
	SetUpAt         time.Time `json:"set_up_at"`
	Size            int       `json:"size"`
}

// RestModePeriod represents a rest mode activation period.
type RestModePeriod struct {
	ID        string             `json:"id"`
	EndDay    *string            `json:"end_day,omitempty"`
	EndTime   *time.Time         `json:"end_time,omitempty"`
	Episodes  []RestModeEpisode  `json:"episodes"`
	StartDay  string             `json:"start_day"`
	StartTime time.Time          `json:"start_time"`
}

// RestModeEpisode represents an episode within a rest mode period.
type RestModeEpisode struct {
	Tags      []string  `json:"tags"`
	Timestamp time.Time `json:"timestamp"`
}

// VO2Max represents VO2 max measurement data.
type VO2Max struct {
	ID        string    `json:"id"`
	Day       string    `json:"day"`
	VO2Max    *float64  `json:"vo2_max,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// DateRangeParams represents query parameters for date-based endpoints.
type DateRangeParams struct {
	StartDate string
	EndDate   string
	NextToken string
}

// ToQuery converts DateRangeParams to url.Values for API requests.
func (p DateRangeParams) ToQuery() url.Values {
	query := url.Values{}
	if p.StartDate != "" {
		query.Set("start_date", p.StartDate)
	}
	if p.EndDate != "" {
		query.Set("end_date", p.EndDate)
	}
	if p.NextToken != "" {
		query.Set("next_token", p.NextToken)
	}
	return query
}

// DateTimeRangeParams represents query parameters for datetime-based endpoints.
type DateTimeRangeParams struct {
	StartDatetime string
	EndDatetime   string
	NextToken     string
}

// ToQuery converts DateTimeRangeParams to url.Values for API requests.
func (p DateTimeRangeParams) ToQuery() url.Values {
	query := url.Values{}
	if p.StartDatetime != "" {
		query.Set("start_datetime", p.StartDatetime)
	}
	if p.EndDatetime != "" {
		query.Set("end_datetime", p.EndDatetime)
	}
	if p.NextToken != "" {
		query.Set("next_token", p.NextToken)
	}
	return query
}

// WebhookSubscription represents a webhook subscription.
type WebhookSubscription struct {
	ID                string    `json:"id"`
	CallbackURL       string    `json:"callback_url"`
	EventType         string    `json:"event_type"`
	DataType          string    `json:"data_type"`
	VerificationToken string    `json:"verification_token,omitempty"`
	ExpirationTime    time.Time `json:"expiration_time"`
}

// WebhookPayload represents an incoming webhook event payload.
type WebhookPayload struct {
	EventType string `json:"event_type"`
	DataType  string `json:"data_type"`
	ObjectID  string `json:"object_id"`
	UserID    string `json:"user_id"`
	Timestamp string `json:"timestamp"`
}

// CreateWebhookRequest represents a request to create a webhook subscription.
type CreateWebhookRequest struct {
	CallbackURL       string `json:"callback_url"`
	EventType         string `json:"event_type"`
	DataType          string `json:"data_type"`
	VerificationToken string `json:"verification_token"`
}

// UpdateWebhookRequest represents a request to update a webhook subscription.
type UpdateWebhookRequest struct {
	CallbackURL       string `json:"callback_url,omitempty"`
	EventType         string `json:"event_type,omitempty"`
	DataType          string `json:"data_type,omitempty"`
	VerificationToken string `json:"verification_token,omitempty"`
}
