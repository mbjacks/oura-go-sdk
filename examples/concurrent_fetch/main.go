// Concurrent Fetch Example
//
// This example demonstrates how to:
// - Fetch data for multiple users concurrently
// - Use worker pools for efficient parallel processing
// - Track progress with callbacks
// - Compare sequential vs concurrent performance
// - Use GetUserSnapshot for efficient multi-data-type queries
// - Display results in formatted tables
//
// Setup:
// 1. Copy .env.example to .env
// 2. Set OURA_CLIENT_ID, OURA_CLIENT_SECRET, OURA_REDIRECT_URI for OAuth
// 3. Set USER_IDS (comma-separated list of user IDs for batch operations)
// 4. Run: go run main.go

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"text/tabwriter"
	"time"

	"github.com/joho/godotenv"
	"github.com/mbjacks/oura-sdk/oura"
)

const (
	// Number of concurrent workers
	workerCount = 5
)

type FetchResult struct {
	UserID   string
	Success  bool
	Duration time.Duration
	Error    error
	Data     *oura.UserSnapshot
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	clientID := os.Getenv("OURA_CLIENT_ID")
	if clientID == "" {
		log.Fatal("OURA_CLIENT_ID environment variable is required")
	}

	clientSecret := os.Getenv("OURA_CLIENT_SECRET")
	if clientSecret == "" {
		log.Fatal("OURA_CLIENT_SECRET environment variable is required")
	}

	redirectURI := os.Getenv("OURA_REDIRECT_URI")
	if redirectURI == "" {
		log.Fatal("OURA_REDIRECT_URI environment variable is required")
	}

	// Create in-memory token store (in production, use a persistent store)
	tokenStore := oura.NewMemoryTokenStore()

	// Create SDK client
	cfg := &oura.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURI:  redirectURI,
		TokenStore:   tokenStore,
	}

	client, err := oura.NewClient(cfg)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	fmt.Println("=== Oura SDK Concurrent Fetch Example ===\n")

	// Example 1: Single user snapshot (for comparison)
	userIDs := getUserIDs()
	if len(userIDs) == 0 {
		log.Fatal("USER_IDS environment variable is required (comma-separated user IDs)")
	}

	// Use first user for single snapshot example
	fmt.Println("1. Single User Snapshot")
	fmt.Println("------------------------")
	if err := fetchSingleUser(ctx, client, userIDs[0]); err != nil {
		log.Printf("Error: %v", err)
	}
	fmt.Println()

	// Example 2: Sequential vs Concurrent comparison
	if len(userIDs) > 1 {
		fmt.Println("2. Sequential vs Concurrent Fetch")
		fmt.Println("----------------------------------")
		comparePerformance(ctx, client, userIDs)
		fmt.Println()
	}

	// Example 3: Batch operations with progress tracking
	fmt.Println("3. Batch Fetch with Progress Tracking")
	fmt.Println("--------------------------------------")
	batchFetchWithProgress(ctx, client, userIDs)
}

func fetchSingleUser(ctx context.Context, client *oura.Client, userID string) error {
	start := time.Now()

	// Fetch today's snapshot
	today := time.Now()
	snapshot, err := client.GetUserSnapshot(ctx, userID, today, nil)
	if err != nil {
		return fmt.Errorf("fetch snapshot: %w", err)
	}

	duration := time.Since(start)

	// Display results in table
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Metric\tValue")
	fmt.Fprintln(w, "------\t-----")
	fmt.Fprintf(w, "User ID\t%s\n", userID)
	fmt.Fprintf(w, "Date\t%s\n", today.Format("2006-01-02"))
	fmt.Fprintf(w, "Duration\t%v\n", duration)

	if snapshot.Readiness != nil && snapshot.Readiness.Score != nil {
		fmt.Fprintf(w, "Readiness Score\t%d\n", *snapshot.Readiness.Score)
		fmt.Fprintf(w, "Readiness Contributors\t%d items\n", len(snapshot.Readiness.Contributors))
	} else {
		fmt.Fprintf(w, "Readiness Score\t-\n")
	}

	if snapshot.Sleep != nil && snapshot.Sleep.Score != nil {
		fmt.Fprintf(w, "Sleep Score\t%d\n", *snapshot.Sleep.Score)
	} else {
		fmt.Fprintf(w, "Sleep Score\t-\n")
	}

	if snapshot.Activity != nil && snapshot.Activity.Score != nil {
		fmt.Fprintf(w, "Activity Score\t%d\n", *snapshot.Activity.Score)
		fmt.Fprintf(w, "Active Calories\t%d\n", snapshot.Activity.ActiveCalories)
	} else {
		fmt.Fprintf(w, "Activity Score\t-\n")
	}

	if len(snapshot.Errors) > 0 {
		fmt.Fprintf(w, "\nErrors:\t\n")
		for dataType, err := range snapshot.Errors {
			fmt.Fprintf(w, "  %s\t%v\n", dataType, err)
		}
	}

	w.Flush()
	return nil
}

func comparePerformance(ctx context.Context, client *oura.Client, userIDs []string) {
	today := time.Now()

	// Sequential fetch
	fmt.Printf("Fetching data for %d users sequentially...\n", len(userIDs))
	seqStart := time.Now()
	seqResults := fetchSequential(ctx, client, userIDs, today)
	seqDuration := time.Since(seqStart)

	// Concurrent fetch
	fmt.Printf("Fetching data for %d users concurrently (workers: %d)...\n", len(userIDs), workerCount)
	conStart := time.Now()
	conResults := fetchConcurrent(ctx, client, userIDs, today, workerCount)
	conDuration := time.Since(conStart)

	// Display comparison
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\nApproach\tDuration\tSuccessful\tFailed\tRequests/sec")
	fmt.Fprintln(w, "--------\t--------\t----------\t------\t------------")

	seqSuccess, seqFailed := countResults(seqResults)
	conSuccess, conFailed := countResults(conResults)

	seqRate := float64(len(userIDs)) / seqDuration.Seconds()
	conRate := float64(len(userIDs)) / conDuration.Seconds()

	fmt.Fprintf(w, "Sequential\t%v\t%d\t%d\t%.2f\n",
		seqDuration, seqSuccess, seqFailed, seqRate)
	fmt.Fprintf(w, "Concurrent\t%v\t%d\t%d\t%.2f\n",
		conDuration, conSuccess, conFailed, conRate)

	speedup := float64(seqDuration) / float64(conDuration)
	fmt.Fprintf(w, "\nSpeedup\t%.2fx\t\t\t\n", speedup)

	w.Flush()

	// Show detailed results
	if len(conResults) > 0 && len(conResults) <= 10 {
		fmt.Println("\nDetailed Results (Concurrent):")
		displayDetailedResults(conResults)
	}
}

func fetchSequential(ctx context.Context, client *oura.Client, userIDs []string, date time.Time) []FetchResult {
	results := make([]FetchResult, len(userIDs))

	for i, userID := range userIDs {
		start := time.Now()
		snapshot, err := client.GetUserSnapshot(ctx, userID, date, nil)

		results[i] = FetchResult{
			UserID:   userID,
			Success:  err == nil,
			Duration: time.Since(start),
			Error:    err,
			Data:     snapshot,
		}
	}

	return results
}

func fetchConcurrent(ctx context.Context, client *oura.Client, userIDs []string, date time.Time, workers int) []FetchResult {
	results := make([]FetchResult, len(userIDs))
	jobs := make(chan int, len(userIDs))
	var wg sync.WaitGroup
	var completed atomic.Int32
	total := int32(len(userIDs))

	// Progress reporter
	progressDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				current := completed.Load()
				pct := float64(current) / float64(total) * 100
				fmt.Printf("\rProgress: %d/%d (%.1f%%)", current, total, pct)
			case <-progressDone:
				fmt.Printf("\rProgress: %d/%d (100.0%%)\n", total, total)
				return
			}
		}
	}()

	// Start workers
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for idx := range jobs {
				userID := userIDs[idx]
				start := time.Now()

				snapshot, err := client.GetUserSnapshot(ctx, userID, date, nil)

				results[idx] = FetchResult{
					UserID:   userID,
					Success:  err == nil,
					Duration: time.Since(start),
					Error:    err,
					Data:     snapshot,
				}

				completed.Add(1)
			}
		}()
	}

	// Queue jobs
	for i := range userIDs {
		jobs <- i
	}
	close(jobs)

	// Wait for completion
	wg.Wait()
	close(progressDone)

	return results
}

func batchFetchWithProgress(ctx context.Context, client *oura.Client, userIDs []string) {
	if len(userIDs) == 0 {
		fmt.Println("No user IDs provided")
		return
	}

	today := time.Now()

	fmt.Printf("Fetching snapshots for %d users with progress tracking...\n", len(userIDs))

	// Use BatchOptions with progress callback
	opts := &oura.BatchOptions{
		MaxWorkers: workerCount,
		FailFast:   false,
		ProgressFunc: func(completed, total int) {
			pct := float64(completed) / float64(total) * 100
			fmt.Printf("\rProgress: %d/%d (%.1f%%)", completed, total, pct)
		},
	}

	start := time.Now()

	// Fetch for the first user as an example of GetUserSnapshot with options
	snapshot, err := client.GetUserSnapshot(ctx, userIDs[0], today, opts)
	duration := time.Since(start)

	fmt.Printf("\nCompleted in %v\n\n", duration)

	if err != nil {
		log.Printf("Error fetching snapshot: %v", err)
		return
	}

	// Display results
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Data Type\tStatus\tDetails")
	fmt.Fprintln(w, "---------\t------\t-------")

	if snapshot.Activity != nil && snapshot.Activity.Score != nil {
		fmt.Fprintf(w, "Activity\t✓\tScore: %d, Calories: %d\n",
			*snapshot.Activity.Score, snapshot.Activity.ActiveCalories)
	} else if err, ok := snapshot.Errors["activity"]; ok {
		fmt.Fprintf(w, "Activity\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "Activity\t-\tNo data\n")
	}

	if snapshot.Sleep != nil && snapshot.Sleep.Score != nil {
		fmt.Fprintf(w, "Sleep\t✓\tScore: %d\n", *snapshot.Sleep.Score)
	} else if err, ok := snapshot.Errors["sleep"]; ok {
		fmt.Fprintf(w, "Sleep\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "Sleep\t-\tNo data\n")
	}

	if snapshot.Readiness != nil && snapshot.Readiness.Score != nil {
		fmt.Fprintf(w, "Readiness\t✓\tScore: %d, Contributors: %d\n",
			*snapshot.Readiness.Score, len(snapshot.Readiness.Contributors))
	} else if err, ok := snapshot.Errors["readiness"]; ok {
		fmt.Fprintf(w, "Readiness\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "Readiness\t-\tNo data\n")
	}

	if snapshot.SpO2 != nil {
		fmt.Fprintf(w, "SpO2\t✓\tAvg: %.1f%%\n", snapshot.SpO2.SpO2Percentage.Average)
	} else if err, ok := snapshot.Errors["spo2"]; ok {
		fmt.Fprintf(w, "SpO2\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "SpO2\t-\tNo data\n")
	}

	if snapshot.Stress != nil {
		fmt.Fprintf(w, "Stress\t✓\tDay Summary: %s\n", snapshot.Stress.DaySummary)
	} else if err, ok := snapshot.Errors["stress"]; ok {
		fmt.Fprintf(w, "Stress\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "Stress\t-\tNo data\n")
	}

	if len(snapshot.HeartRate) > 0 {
		fmt.Fprintf(w, "Heart Rate\t✓\t%d samples\n", len(snapshot.HeartRate))
	} else if err, ok := snapshot.Errors["heartrate"]; ok {
		fmt.Fprintf(w, "Heart Rate\t✗\t%v\n", err)
	} else {
		fmt.Fprintf(w, "Heart Rate\t-\tNo data\n")
	}

	w.Flush()
}

func countResults(results []FetchResult) (success, failed int) {
	for _, r := range results {
		if r.Success {
			success++
		} else {
			failed++
		}
	}
	return
}

func displayDetailedResults(results []FetchResult) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "User ID\tDuration\tStatus\tReadiness\tSleep\tActivity")
	fmt.Fprintln(w, "-------\t--------\t------\t---------\t-----\t--------")

	for _, r := range results {
		status := "✓"
		if !r.Success {
			status = "✗"
		}

		readiness := "-"
		sleep := "-"
		activity := "-"

		if r.Data != nil {
			if r.Data.Readiness != nil && r.Data.Readiness.Score != nil {
				readiness = fmt.Sprintf("%d", *r.Data.Readiness.Score)
			}
			if r.Data.Sleep != nil && r.Data.Sleep.Score != nil {
				sleep = fmt.Sprintf("%d", *r.Data.Sleep.Score)
			}
			if r.Data.Activity != nil && r.Data.Activity.Score != nil {
				activity = fmt.Sprintf("%d", *r.Data.Activity.Score)
			}
		}

		fmt.Fprintf(w, "%s\t%v\t%s\t%s\t%s\t%s\n",
			r.UserID, r.Duration, status, readiness, sleep, activity)
	}

	w.Flush()
}

func getUserIDs() []string {
	userIDsStr := os.Getenv("USER_IDS")
	if userIDsStr == "" {
		return nil
	}

	// Split by comma and trim whitespace
	parts := strings.Split(userIDsStr, ",")
	userIDs := make([]string, 0, len(parts))

	for _, part := range parts {
		id := strings.TrimSpace(part)
		if id != "" {
			userIDs = append(userIDs, id)
		}
	}

	return userIDs
}
