package oura

import (
	"errors"
	"net/http"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *APIError
		expected string
	}{
		{
			name:     "with detail",
			err:      &APIError{StatusCode: 400, Message: "bad request", Detail: "invalid date format"},
			expected: "oura: bad request (status 400): invalid date format",
		},
		{
			name:     "without detail",
			err:      &APIError{StatusCode: 401, Message: "unauthorized"},
			expected: "oura: unauthorized (status 401)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.expected {
				t.Errorf("APIError.Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestAPIError_Is(t *testing.T) {
	tests := []struct {
		name     string
		err      *APIError
		target   error
		expected bool
	}{
		{
			name:     "same status code",
			err:      &APIError{StatusCode: 401, Message: "custom"},
			target:   ErrUnauthorized,
			expected: true,
		},
		{
			name:     "different status code",
			err:      &APIError{StatusCode: 401, Message: "unauthorized"},
			target:   ErrRateLimited,
			expected: false,
		},
		{
			name:     "non-APIError target",
			err:      &APIError{StatusCode: 401, Message: "unauthorized"},
			target:   errors.New("some error"),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Is(tt.target); got != tt.expected {
				t.Errorf("APIError.Is() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "rate limited",
			err:      ErrRateLimited,
			expected: true,
		},
		{
			name:     "internal server error",
			err:      ErrInternalServer,
			expected: true,
		},
		{
			name:     "bad gateway",
			err:      &APIError{StatusCode: http.StatusBadGateway, Message: "bad gateway"},
			expected: true,
		},
		{
			name:     "service unavailable",
			err:      &APIError{StatusCode: http.StatusServiceUnavailable, Message: "service unavailable"},
			expected: true,
		},
		{
			name:     "gateway timeout",
			err:      &APIError{StatusCode: http.StatusGatewayTimeout, Message: "gateway timeout"},
			expected: true,
		},
		{
			name:     "unauthorized - not retryable",
			err:      ErrUnauthorized,
			expected: false,
		},
		{
			name:     "forbidden - not retryable",
			err:      ErrForbidden,
			expected: false,
		},
		{
			name:     "not found - not retryable",
			err:      ErrNotFound,
			expected: false,
		},
		{
			name:     "context canceled - not retryable",
			err:      ErrContextCanceled,
			expected: false,
		},
		{
			name:     "connection refused - retryable",
			err:      errors.New("dial tcp: connection refused"),
			expected: true,
		},
		{
			name:     "timeout - retryable",
			err:      errors.New("request timeout"),
			expected: true,
		},
		{
			name:     "no such host - retryable",
			err:      errors.New("dial tcp: lookup example.com: no such host"),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRetryable(tt.err); got != tt.expected {
				t.Errorf("IsRetryable() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsRateLimited(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "rate limited sentinel",
			err:      ErrRateLimited,
			expected: true,
		},
		{
			name:     "429 APIError",
			err:      &APIError{StatusCode: http.StatusTooManyRequests, Message: "rate limited"},
			expected: true,
		},
		{
			name:     "other error",
			err:      ErrUnauthorized,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRateLimited(tt.err); got != tt.expected {
				t.Errorf("IsRateLimited() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsUnauthorized(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "unauthorized sentinel",
			err:      ErrUnauthorized,
			expected: true,
		},
		{
			name:     "token expired",
			err:      ErrTokenExpired,
			expected: true,
		},
		{
			name:     "401 APIError",
			err:      &APIError{StatusCode: http.StatusUnauthorized, Message: "unauthorized"},
			expected: true,
		},
		{
			name:     "other error",
			err:      ErrRateLimited,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsUnauthorized(tt.err); got != tt.expected {
				t.Errorf("IsUnauthorized() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: false,
		},
		{
			name:     "not found sentinel",
			err:      ErrNotFound,
			expected: true,
		},
		{
			name:     "404 APIError",
			err:      &APIError{StatusCode: http.StatusNotFound, Message: "not found"},
			expected: true,
		},
		{
			name:     "other error",
			err:      ErrUnauthorized,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsNotFound(tt.err); got != tt.expected {
				t.Errorf("IsNotFound() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestNewAPIError(t *testing.T) {
	err := NewAPIError(400, "bad request", "invalid parameter")

	if err.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", err.StatusCode)
	}
	if err.Message != "bad request" {
		t.Errorf("Message = %q, want %q", err.Message, "bad request")
	}
	if err.Detail != "invalid parameter" {
		t.Errorf("Detail = %q, want %q", err.Detail, "invalid parameter")
	}
}

func TestNewAPIErrorFromResponse(t *testing.T) {
	tests := []struct {
		name           string
		resp           *http.Response
		expectedStatus int
		expectedMsg    string
	}{
		{
			name:           "nil response",
			resp:           nil,
			expectedStatus: 0,
			expectedMsg:    "unknown error",
		},
		{
			name:           "400 response",
			resp:           &http.Response{StatusCode: 400},
			expectedStatus: 400,
			expectedMsg:    "Bad Request",
		},
		{
			name:           "500 response",
			resp:           &http.Response{StatusCode: 500},
			expectedStatus: 500,
			expectedMsg:    "Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewAPIErrorFromResponse(tt.resp)
			if err.StatusCode != tt.expectedStatus {
				t.Errorf("StatusCode = %d, want %d", err.StatusCode, tt.expectedStatus)
			}
			if err.Message != tt.expectedMsg {
				t.Errorf("Message = %q, want %q", err.Message, tt.expectedMsg)
			}
		})
	}
}

func TestSentinelErrors(t *testing.T) {
	// Verify sentinel errors have correct status codes
	tests := []struct {
		name       string
		err        *APIError
		statusCode int
	}{
		{"ErrUnauthorized", ErrUnauthorized, 401},
		{"ErrForbidden", ErrForbidden, 403},
		{"ErrNotFound", ErrNotFound, 404},
		{"ErrUpgradeRequired", ErrUpgradeRequired, 426},
		{"ErrRateLimited", ErrRateLimited, 429},
		{"ErrInternalServer", ErrInternalServer, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.StatusCode != tt.statusCode {
				t.Errorf("%s.StatusCode = %d, want %d", tt.name, tt.err.StatusCode, tt.statusCode)
			}
		})
	}
}

func TestErrorsAs(t *testing.T) {
	// Test that errors.As works correctly with wrapped errors
	wrapped := errors.Join(errors.New("wrapper"), ErrUnauthorized)

	var apiErr *APIError
	if !errors.As(wrapped, &apiErr) {
		t.Error("errors.As should find APIError in wrapped error")
	}

	if apiErr.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
}
