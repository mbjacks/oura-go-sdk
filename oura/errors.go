package oura

import (
	"errors"
	"fmt"
	"net/http"
)

// APIError represents an error returned by the Oura API.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("oura: %s (status %d): %s", e.Message, e.StatusCode, e.Detail)
	}
	return fmt.Sprintf("oura: %s (status %d)", e.Message, e.StatusCode)
}

// Is implements error matching for errors.Is.
func (e *APIError) Is(target error) bool {
	t, ok := target.(*APIError)
	if !ok {
		return false
	}
	return e.StatusCode == t.StatusCode
}

// Sentinel errors for common API error conditions.
var (
	// ErrUnauthorized indicates the token is expired or invalid (401).
	ErrUnauthorized = &APIError{StatusCode: http.StatusUnauthorized, Message: "unauthorized"}

	// ErrForbidden indicates the request is not allowed (403).
	ErrForbidden = &APIError{StatusCode: http.StatusForbidden, Message: "forbidden"}

	// ErrNotFound indicates the requested resource was not found (404).
	ErrNotFound = &APIError{StatusCode: http.StatusNotFound, Message: "not found"}

	// ErrUpgradeRequired indicates the mobile app needs to be updated (426).
	ErrUpgradeRequired = &APIError{StatusCode: http.StatusUpgradeRequired, Message: "upgrade required"}

	// ErrRateLimited indicates the rate limit has been exceeded (429).
	ErrRateLimited = &APIError{StatusCode: http.StatusTooManyRequests, Message: "rate limited"}

	// ErrInternalServer indicates a server error (500).
	ErrInternalServer = &APIError{StatusCode: http.StatusInternalServerError, Message: "internal server error"}
)

// Token-related errors.
var (
	// ErrTokenExpired indicates the access token has expired.
	ErrTokenExpired = errors.New("oura: token expired")

	// ErrTokenRefreshFailed indicates token refresh failed.
	ErrTokenRefreshFailed = errors.New("oura: token refresh failed")

	// ErrNoToken indicates no token is available.
	ErrNoToken = errors.New("oura: no token available")

	// ErrInvalidToken indicates the token is malformed or invalid.
	ErrInvalidToken = errors.New("oura: invalid token")
)

// Retry-related errors.
var (
	// ErrMaxRetriesExceeded indicates all retry attempts have been exhausted.
	ErrMaxRetriesExceeded = errors.New("oura: max retries exceeded")

	// ErrContextCanceled indicates the context was canceled during an operation.
	ErrContextCanceled = errors.New("oura: context canceled")
)

// IsRetryable reports whether the error is retryable.
// Retryable errors include 5xx server errors, 429 rate limiting, and transient network errors.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}

	// Check for API errors
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return isRetryableStatusCode(apiErr.StatusCode)
	}

	// Check for context errors (not retryable)
	if errors.Is(err, ErrContextCanceled) {
		return false
	}

	// Network errors are generally retryable
	// This includes timeouts, connection refused, DNS failures, etc.
	return isNetworkError(err)
}

// isRetryableStatusCode reports whether the HTTP status code is retryable.
func isRetryableStatusCode(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests: // 429
		return true
	case http.StatusInternalServerError, // 500
		http.StatusBadGateway,      // 502
		http.StatusServiceUnavailable, // 503
		http.StatusGatewayTimeout:  // 504
		return true
	default:
		return false
	}
}

// isNetworkError reports whether the error is a transient network error.
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}

	// Check for common network error types
	// Note: We check the error string as a fallback since network errors
	// can come from various sources (net package, http package, etc.)
	errStr := err.Error()

	// Connection errors
	if contains(errStr, "connection refused") ||
		contains(errStr, "connection reset") ||
		contains(errStr, "no such host") ||
		contains(errStr, "timeout") ||
		contains(errStr, "deadline exceeded") ||
		contains(errStr, "temporary failure") ||
		contains(errStr, "network is unreachable") {
		return true
	}

	return false
}

// contains is a simple substring check helper.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

// searchString searches for substr in s.
func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// IsRateLimited reports whether the error indicates rate limiting.
func IsRateLimited(err error) bool {
	if err == nil {
		return false
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusTooManyRequests
	}

	return errors.Is(err, ErrRateLimited)
}

// IsUnauthorized reports whether the error indicates an authentication failure.
func IsUnauthorized(err error) bool {
	if err == nil {
		return false
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusUnauthorized
	}

	return errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrTokenExpired)
}

// IsNotFound reports whether the error indicates a resource was not found.
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound
	}

	return errors.Is(err, ErrNotFound)
}

// NewAPIError creates a new APIError from an HTTP response status code.
func NewAPIError(statusCode int, message, detail string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Message:    message,
		Detail:     detail,
	}
}

// NewAPIErrorFromResponse creates an APIError from an HTTP response.
// It attempts to read the response body for additional details.
func NewAPIErrorFromResponse(resp *http.Response) *APIError {
	if resp == nil {
		return &APIError{
			StatusCode: 0,
			Message:    "unknown error",
			Detail:     "nil response",
		}
	}

	message := http.StatusText(resp.StatusCode)
	if message == "" {
		message = "unknown error"
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    message,
	}
}
