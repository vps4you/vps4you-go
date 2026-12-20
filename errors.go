package vps4you

import (
	"fmt"
	"net/http"
)

// APIError represents a structured error returned by the VPS4You REST API v2
// or raised locally during SDK validation. It never contains the API bearer token.
type APIError struct {
	Status     int    `json:"status"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	RequestID  string `json:"request_id,omitempty"`
	Details    any    `json:"details,omitempty"`
	RetryAfter int    `json:"retry_after,omitempty"`
}

func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("vps4you api error (status=%d code=%s request_id=%s): %s", e.Status, e.Code, e.RequestID, e.Message)
	}
	if e.Status > 0 {
		return fmt.Sprintf("vps4you api error (status=%d code=%s): %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("vps4you error (code=%s): %s", e.Code, e.Message)
}

// IsAuthError reports whether the error is a 401 or 403 authentication/authorization failure.
func (e *APIError) IsAuthError() bool {
	return e.Status == http.StatusUnauthorized || e.Status == http.StatusForbidden
}

// IsNotFound reports whether the error is a 404 Not Found response.
func (e *APIError) IsNotFound() bool {
	return e.Status == http.StatusNotFound
}

// IsRateLimited reports whether the error is a 429 Too Many Requests response.
func (e *APIError) IsRateLimited() bool {
	return e.Status == http.StatusTooManyRequests
}

// IsConflict reports whether the error is a 409 Conflict response.
func (e *APIError) IsConflict() bool {
	return e.Status == http.StatusConflict
}

// IsValidationError reports whether the error is a 400 or 422 validation error.
func (e *APIError) IsValidationError() bool {
	return e.Status == http.StatusBadRequest || e.Status == http.StatusUnprocessableEntity
}
