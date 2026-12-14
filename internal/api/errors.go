package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIError is the documented error payload:
// {"errors":[{"status":"403","code":"insufficient_scope","detail":"..."}]}.
type APIError struct {
	Status     int
	Code       string
	Detail     string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("Bugcrowd API error %d (%s): %s", e.Status, e.Code, e.Detail)
	}
	if e.Detail != "" {
		return fmt.Sprintf("Bugcrowd API error %d: %s", e.Status, e.Detail)
	}
	return fmt.Sprintf("Bugcrowd API error %d", e.Status)
}

// newAPIError builds an APIError from a non-2xx response.
func newAPIError(resp *http.Response, body []byte) *APIError {
	e := &APIError{Status: resp.StatusCode, RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	var payload struct {
		Errors []struct {
			Status string `json:"status"`
			Code   string `json:"code"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && len(payload.Errors) > 0 {
		first := payload.Errors[0]
		e.Code = first.Code
		e.Detail = first.Detail
		return e
	}
	// 429 responses are documented as a plain text body ("Retry later") when the
	// request does not ask for JSON.
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300] + "..."
	}
	e.Detail = text
	return e
}

// parseRetryAfter accepts both documented forms: delay-seconds and HTTP-date.
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if when, err := http.ParseTime(v); err == nil {
		d := time.Until(when)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}

// IsUnauthorized reports whether the token is missing, invalid, revoked or expired.
func IsUnauthorized(err error) bool {
	var e *APIError
	return asAPIError(err, &e) && e.Status == http.StatusUnauthorized
}

// IsForbidden reports whether the caller is not allowed to perform the action.
func IsForbidden(err error) bool {
	var e *APIError
	return asAPIError(err, &e) && e.Status == http.StatusForbidden
}

// IsNotFound reports whether the resource is absent or not visible to the hacker.
func IsNotFound(err error) bool {
	var e *APIError
	return asAPIError(err, &e) && e.Status == http.StatusNotFound
}

// IsRateLimited reports whether the API asked us to retry later.
func IsRateLimited(err error) bool {
	var e *APIError
	return asAPIError(err, &e) && e.Status == http.StatusTooManyRequests
}

// ErrorCode returns the documented machine-readable error code, if any.
func ErrorCode(err error) string {
	var e *APIError
	if asAPIError(err, &e) {
		return e.Code
	}
	return ""
}

func asAPIError(err error, target **APIError) bool {
	for err != nil {
		if e, ok := err.(*APIError); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
