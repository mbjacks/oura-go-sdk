// Package main demonstrates how to perform an initial historical data sync for a new Oura user.
//
// This example shows how to:
// 1. Configure the Oura API client with stored credentials
// 2. Use SyncHistoricalData to fetch 30 days of data concurrently
// 3. Track progress with a callback function
// 4. Handle and display errors gracefully
// 5. Save fetched data to JSON files
//
// Prerequisites:
// - You must have already completed OAuth flow and have valid tokens
// - Tokens should be stored and accessible via environment variables
//
// Usage:
//
//	# Create a .env file with:
//	CLIENT_ID=your_client_id
//	CLIENT_SECRET=your_client_secret
//	REDIRECT_URI=http://localhost:8080/callback
//	ACCESS_TOKEN=your_access_token
//	REFRESH_TOKEN=your_refresh_token
//	USER_ID=your_user_id
//
//	# Run the sync:
//	go run main.go
//
//	# Data will be saved to:
//	./data/sleep.json
//	./data/activity.json
//	./data/readiness.json
//	./data/heartrate.json
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"github.com/mbjacks/oura-go-sdk/oura"
)

const (
	// Number of days to sync
	syncDays = 30

	// Output directory for data files
	outputDir = "./data"
)

func main() {
	log.Println("=== Oura Initial Data Sync ===")
	log.Printf("Syncing last %d days of data\n", syncDays)

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize client
	client, userID, err := initClient()
	if err != nil {
		log.Fatalf("Failed to initialize client: %v", err)
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Calculate date range
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -syncDays)

	log.Printf("Date range: %s to %s\n", startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))

	// Define data types to sync
	dataTypes := []string{"sleep", "activity", "readiness"}

	// Track overall progress
	startTime := time.Now()
	var totalRequests int32

	// Configure batch options with progress tracking
	opts := &oura.BatchOptions{
		MaxWorkers: 5, // Limit concurrent requests
		FailFast:   false, // Continue even if some requests fail
		ProgressFunc: func(completed, total int) {
			percent := float64(completed) / float64(total) * 100
			log.Printf("Progress: %d/%d (%.1f%%)", completed, total, percent)
		},
	}

	// Perform historical sync
	log.Println("\n--- Starting Historical Sync ---")
	ctx := context.Background()

	err = client.SyncHistoricalData(ctx, userID, startDate, endDate, dataTypes, opts)
	if err != nil {
		log.Printf("Warning: Sync completed with errors: %v\n", err)
	} else {
		log.Println("Historical sync completed successfully!")
	}

	elapsed := time.Since(startTime)
	log.Printf("\nSync completed in %v\n", elapsed.Round(time.Millisecond))

	// Now fetch and save the data to files
	log.Println("\n--- Fetching and Saving Data ---")

	params := oura.DateRangeParams{
		StartDate: startDate.Format("2006-01-02"),
		EndDate:   endDate.Format("2006-01-02"),
	}

	// Fetch and save sleep data
	if err := fetchAndSaveSleep(ctx, client, userID, params); err != nil {
		log.Printf("Warning: Failed to save sleep data: %v", err)
	}

	// Fetch and save activity data
	if err := fetchAndSaveActivity(ctx, client, userID, params); err != nil {
		log.Printf("Warning: Failed to save activity data: %v", err)
	}

	// Fetch and save readiness data
	if err := fetchAndSaveReadiness(ctx, client, userID, params); err != nil {
		log.Printf("Warning: Failed to save readiness data: %v", err)
	}

	// Fetch and save heart rate data (uses datetime params)
	if err := fetchAndSaveHeartRate(ctx, client, userID, startDate, endDate); err != nil {
		log.Printf("Warning: Failed to save heart rate data: %v", err)
	}

	totalElapsed := time.Since(startTime)
	log.Printf("\n=== Sync Complete ===")
	log.Printf("Total time: %v", totalElapsed.Round(time.Millisecond))
	log.Printf("Data saved to: %s", outputDir)
	log.Printf("Total API requests: %d (estimate)", totalRequests)
}

// initClient initializes the Oura API client and loads tokens from environment.
func initClient() (*oura.Client, string, error) {
	clientID := os.Getenv("CLIENT_ID")
	clientSecret := os.Getenv("CLIENT_SECRET")
	redirectURI := os.Getenv("REDIRECT_URI")
	accessToken := os.Getenv("ACCESS_TOKEN")
	refreshToken := os.Getenv("REFRESH_TOKEN")
	userID := os.Getenv("USER_ID")

	if clientID == "" || clientSecret == "" || redirectURI == "" {
		return nil, "", fmt.Errorf("missing required credentials: CLIENT_ID, CLIENT_SECRET, REDIRECT_URI")
	}

	if accessToken == "" || refreshToken == "" {
		return nil, "", fmt.Errorf("missing tokens: ACCESS_TOKEN, REFRESH_TOKEN (complete OAuth flow first)")
	}

	if userID == "" {
		userID = "demo-user"
		log.Printf("USER_ID not set, using default: %s", userID)
	}

	// Create token store and populate with existing tokens
	tokenStore := oura.NewMemoryTokenStore()

	// Calculate token expiry (assume 1 hour if not specified)
	expiry := time.Now().Add(1 * time.Hour)
	if expiryStr := os.Getenv("TOKEN_EXPIRY"); expiryStr != "" {
		if t, err := time.Parse(time.RFC3339, expiryStr); err == nil {
			expiry = t
		}
	}

	// Store the token
	token := &oura.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		Expiry:       expiry,
	}

	if err := tokenStore.SaveToken(context.Background(), userID, token); err != nil {
		return nil, "", fmt.Errorf("failed to save token: %w", err)
	}

	// Configure client
	config := &oura.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		Scopes: []string{
			oura.ScopeDaily,
			oura.ScopeHeartrate,
			oura.ScopeWorkout,
			oura.ScopeTag,
			oura.ScopePersonal,
			oura.ScopeSession,
		},
		TokenStore:            tokenStore,
		MaxConcurrentRequests: 10,
		Debug:                 false, // Set to true for detailed logging
	}

	client, err := oura.NewClient(config)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create client: %w", err)
	}

	log.Println("Client initialized successfully")
	return client, userID, nil
}

// fetchAndSaveSleep fetches all sleep data and saves to JSON file.
func fetchAndSaveSleep(ctx context.Context, client *oura.Client, userID string, params oura.DateRangeParams) error {
	log.Println("Fetching sleep data...")

	// Use GetAllDailySleep to automatically handle pagination
	sleepData, err := client.GetAllDailySleep(ctx, userID, params)
	if err != nil {
		return fmt.Errorf("failed to fetch sleep data: %w", err)
	}

	log.Printf("Fetched %d sleep records", len(sleepData))

	// Save to JSON file
	filePath := filepath.Join(outputDir, "sleep.json")
	if err := saveJSON(filePath, sleepData); err != nil {
		return err
	}

	log.Printf("Saved sleep data to %s", filePath)
	return nil
}

// fetchAndSaveActivity fetches all activity data and saves to JSON file.
func fetchAndSaveActivity(ctx context.Context, client *oura.Client, userID string, params oura.DateRangeParams) error {
	log.Println("Fetching activity data...")

	activityData, err := client.GetAllDailyActivity(ctx, userID, params)
	if err != nil {
		return fmt.Errorf("failed to fetch activity data: %w", err)
	}

	log.Printf("Fetched %d activity records", len(activityData))

	filePath := filepath.Join(outputDir, "activity.json")
	if err := saveJSON(filePath, activityData); err != nil {
		return err
	}

	log.Printf("Saved activity data to %s", filePath)
	return nil
}

// fetchAndSaveReadiness fetches all readiness data and saves to JSON file.
func fetchAndSaveReadiness(ctx context.Context, client *oura.Client, userID string, params oura.DateRangeParams) error {
	log.Println("Fetching readiness data...")

	readinessData, err := client.GetAllDailyReadiness(ctx, userID, params)
	if err != nil {
		return fmt.Errorf("failed to fetch readiness data: %w", err)
	}

	log.Printf("Fetched %d readiness records", len(readinessData))

	filePath := filepath.Join(outputDir, "readiness.json")
	if err := saveJSON(filePath, readinessData); err != nil {
		return err
	}

	log.Printf("Saved readiness data to %s", filePath)
	return nil
}

// fetchAndSaveHeartRate fetches all heart rate data and saves to JSON file.
func fetchAndSaveHeartRate(ctx context.Context, client *oura.Client, userID string, start, end time.Time) error {
	log.Println("Fetching heart rate data...")

	params := oura.DateTimeRangeParams{
		StartDatetime: start.Format("2006-01-02T15:04:05"),
		EndDatetime:   end.Format("2006-01-02T15:04:05"),
	}

	heartRateData, err := client.GetAllHeartRate(ctx, userID, params)
	if err != nil {
		return fmt.Errorf("failed to fetch heart rate data: %w", err)
	}

	log.Printf("Fetched %d heart rate samples", len(heartRateData))

	filePath := filepath.Join(outputDir, "heartrate.json")
	if err := saveJSON(filePath, heartRateData); err != nil {
		return err
	}

	log.Printf("Saved heart rate data to %s", filePath)
	return nil
}

// saveJSON saves data to a JSON file with pretty printing.
func saveJSON(filePath string, data interface{}) error {
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Pretty print

	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("failed to encode JSON: %w", err)
	}

	return nil
}
