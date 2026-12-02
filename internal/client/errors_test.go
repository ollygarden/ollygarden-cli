package client

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIErrorPrintsDetailReasons(t *testing.T) {
	tests := []struct {
		name    string
		details map[string]string
		want    string
	}{
		{
			"one parameter",
			map[string]string{"period_start": "must not be the zero time"},
			"Error: Invalid period_start parameter: period_start must not be the zero time (trace_id: tr1)",
		},
		{
			"several parameters, in a stable order",
			map[string]string{"offset": "must be non-negative", "limit": "must not exceed 100"},
			"Error: Invalid period_start parameter: limit must not exceed 100; offset must be non-negative (trace_id: tr1)",
		},
		{
			"the error key is a reason on its own",
			map[string]string{"error": "unexpected end of JSON input"},
			"Error: Invalid period_start parameter: unexpected end of JSON input (trace_id: tr1)",
		},
		{
			"no details",
			nil,
			"Error: Invalid period_start parameter (trace_id: tr1)",
		},
		{
			"an empty reason is left out",
			map[string]string{"period_start": ""},
			"Error: Invalid period_start parameter (trace_id: tr1)",
		},
		{
			"the retry hint keeps its place after the trace id",
			map[string]string{"retry": "Retry shortly"},
			"Error: Invalid period_start parameter (trace_id: tr1). Retry shortly",
		},
		{
			"the restart hint wins over the retry hint",
			map[string]string{"restart": "Start a new request", "retry": "Retry shortly", "snapshot": "expired"},
			"Error: Invalid period_start parameter: snapshot expired (trace_id: tr1). Start a new request",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &APIError{StatusCode: http.StatusBadRequest, ErrorResponse: &ErrorResponse{
				Error: ErrorDetail{Code: "INVALID_PARAMETERS", Message: "Invalid period_start parameter", Details: tt.details},
				Meta:  ResponseMeta{TraceID: "tr1"},
			}}
			assert.Equal(t, tt.want, err.Error())
		})
	}
}
