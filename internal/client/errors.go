package client

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ollygarden/ollygarden-cli/internal/exitcode"
)

// APIError represents an error returned by the OllyGarden API.
type APIError struct {
	StatusCode    int
	ErrorResponse *ErrorResponse
}

func (e *APIError) Error() string {
	if e.ErrorResponse != nil && e.ErrorResponse.Error.Message != "" {
		msg := fmt.Sprintf("Error: %s", e.ErrorResponse.Error.Message)
		if reasons := detailReasons(e.ErrorResponse.Error.Details); reasons != "" {
			msg += ": " + reasons
		}
		if e.ErrorResponse.Meta.TraceID != "" {
			msg += fmt.Sprintf(" (trace_id: %s)", e.ErrorResponse.Meta.TraceID)
		}
		if restart := e.ErrorResponse.Error.Details["restart"]; restart != "" {
			msg += ". " + restart
		} else if retry := e.ErrorResponse.Error.Details["retry"]; retry != "" {
			msg += ". " + retry
		}
		return msg
	}
	return fmt.Sprintf("Error: HTTP %d", e.StatusCode)
}

// detailReasons joins the API's per-parameter reasons, such as "limit must not exceed 100".
// The restart and retry hints are left out: Error prints them after the trace id.
func detailReasons(details map[string]string) string {
	keys := make([]string, 0, len(details))
	for key, reason := range details {
		if key == "restart" || key == "retry" || reason == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	reasons := make([]string, 0, len(keys))
	for _, key := range keys {
		if key == "error" {
			reasons = append(reasons, details[key])
			continue
		}
		reasons = append(reasons, key+" "+details[key])
	}
	return strings.Join(reasons, "; ")
}

// ExitCode maps HTTP status to CLI exit code per CLI.md §5.
func (e *APIError) ExitCode() int {
	switch {
	case e.StatusCode == 400:
		return exitcode.Usage
	case e.StatusCode == 401:
		return exitcode.Auth
	case e.StatusCode == 404:
		return exitcode.NotFound
	case e.StatusCode == 429:
		return exitcode.RateLimit
	case e.StatusCode >= 500:
		return exitcode.Server
	default:
		return exitcode.General
	}
}

// ExitCodeFromError unwraps to *APIError and returns its exit code, or 1.
func ExitCodeFromError(err error) int {
	if err == nil {
		return exitcode.Success
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.ExitCode()
	}
	return exitcode.General
}
