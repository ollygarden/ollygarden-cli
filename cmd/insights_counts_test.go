package cmd

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupInsightsCountsServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	oldGroupBy := insightsCountsGroupBy
	oldServiceID := insightsCountsServiceID
	oldStatus := insightsCountsStatus
	oldInsightType := insightsCountsInsightType
	oldSignalType := insightsCountsSignalType
	oldImpact := insightsCountsImpact
	oldDateFrom := insightsCountsDateFrom
	oldDateTo := insightsCountsDateTo
	setupAPIServer(t, handler)
	t.Cleanup(func() {
		insightsCountsGroupBy = oldGroupBy
		insightsCountsServiceID = oldServiceID
		insightsCountsStatus = oldStatus
		insightsCountsInsightType = oldInsightType
		insightsCountsSignalType = oldSignalType
		insightsCountsImpact = oldImpact
		insightsCountsDateFrom = oldDateFrom
		insightsCountsDateTo = oldDateTo
	})
}

func countsResponse(groups string, capped bool) string {
	return `{"data":[` + groups + `],"meta":{"trace_id":"tr1","capped":` + btoa(capped) + `}}`
}

func TestInsightsCountsGroupByValues(t *testing.T) {
	for _, tt := range []struct {
		groupBy string
		header  string
	}{
		{"insight_type", "TYPE"},
		{"impact", "IMPACT"},
		{"signal_type", "SIGNAL"},
	} {
		t.Run(tt.groupBy, func(t *testing.T) {
			body := countsResponse(`{"key":"a","count":3},{"key":"b","count":1}`, false)
			setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/v1/insights/counts", r.URL.Path)
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, tt.groupBy, r.URL.Query().Get("group_by"))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(body))
			})

			out, stderr, err := executeCommand("insights", "counts", "--group-by", tt.groupBy)
			require.NoError(t, err)
			assert.Contains(t, out, tt.header)
			assert.Contains(t, out, "COUNT")
			assert.Contains(t, out, "a")
			assert.Contains(t, out, "3")
			assert.Contains(t, out, "b")
			assert.Contains(t, out, "1")
			assert.Empty(t, stderr)
		})
	}
}

func TestInsightsCountsFiltersForwarded(t *testing.T) {
	body := countsResponse(`{"key":"Critical","count":2}`, false)
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "impact", q.Get("group_by"))
		assert.Equal(t, "svc-123", q.Get("service_id"))
		assert.Equal(t, "active,muted", q.Get("status"))
		assert.Equal(t, "duplicate-log-records", q.Get("insight_type"))
		assert.Equal(t, "resource", q.Get("signal_type"))
		assert.Equal(t, "Critical,Important", q.Get("impact"))
		assert.Equal(t, "2026-01-01T00:00:00Z", q.Get("date_from"))
		assert.Equal(t, "2026-02-01T00:00:00Z", q.Get("date_to"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	})

	_, _, err := executeCommand("insights", "counts",
		"--group-by", "impact",
		"--service-id", "svc-123",
		"--status", "active,muted",
		"--insight-type", "duplicate-log-records",
		"--signal-type", "resource",
		"--impact", "Critical,Important",
		"--date-from", "2026-01-01T00:00:00Z",
		"--date-to", "2026-02-01T00:00:00Z",
	)
	require.NoError(t, err)
}

func TestInsightsCountsJSONPreservesMetadata(t *testing.T) {
	body := `{"data":[{"key":"missing-service-name","count":12}],"meta":{"trace_id":"tr1","capped":true,"hidden_count":5,"hidden_count_capped":true}}`
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	})

	out, stderr, err := executeCommand("insights", "counts", "--group-by", "insight_type", "--json")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var envelope client.APIResponse
	require.NoError(t, json.Unmarshal([]byte(out), &envelope))
	assert.Equal(t, "tr1", envelope.Meta.TraceID)
	assert.True(t, envelope.Meta.Capped)
	assert.Equal(t, 5, envelope.Meta.HiddenCount)
	assert.True(t, envelope.Meta.HiddenCountCapped)
	assert.Contains(t, string(envelope.Data), "missing-service-name")
}

func TestInsightsCountsQuiet(t *testing.T) {
	body := countsResponse(`{"key":"missing-service-name","count":4}`, true)
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	})

	out, stderr, err := executeCommand("insights", "counts", "--group-by", "insight_type", "--quiet")
	require.NoError(t, err)
	assert.Empty(t, out)
	assert.Empty(t, stderr)
}

func TestInsightsCountsCappedWarning(t *testing.T) {
	body := countsResponse(`{"key":"missing-service-name","count":4}`, true)
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	})

	out, stderr, err := executeCommand("insights", "counts", "--group-by", "insight_type")
	require.NoError(t, err)
	assert.Contains(t, out, "missing-service-name")
	assert.Contains(t, stderr, "group cap reached")
}

func TestInsightsCountsInvalidFiltersBeforeRequest(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		message string
	}{
		{"missing group-by", nil, "--group-by"},
		{"invalid group-by", []string{"--group-by", "service"}, "--group-by"},
		{"status", []string{"--group-by", "insight_type", "--status", "active,bad"}, "--status"},
		{"empty insight type", []string{"--group-by", "insight_type", "--insight-type", "one,,two"}, "each --insight-type"},
		{"long insight type", []string{"--group-by", "insight_type", "--insight-type", strings.Repeat("x", 129)}, "each --insight-type"},
		{"too many insight types", []string{"--group-by", "insight_type", "--insight-type", strings.Repeat("x,", 100) + "x"}, "between 1 and 100"},
		{"signal type", []string{"--group-by", "insight_type", "--signal-type", "span"}, "--signal-type"},
		{"impact", []string{"--group-by", "insight_type", "--impact", "critical"}, "--impact"},
		{"date from", []string{"--group-by", "insight_type", "--date-from", "yesterday"}, "--date-from"},
		{"date order", []string{"--group-by", "insight_type", "--date-from", "2026-02-02T00:00:00Z", "--date-to", "2026-02-01T00:00:00Z"}, "must not be after"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Error("no request expected")
			})
			args := append([]string{"insights", "counts"}, tt.args...)
			_, _, err := executeCommand(args...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.message)
		})
	}
}

func TestInsightsCounts401(t *testing.T) {
	body := `{"error":{"code":"INVALID_API_KEY","message":"Invalid API key"},"meta":{"trace_id":"t1"}}`
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(body))
	})

	_, stderr, err := executeCommand("insights", "counts", "--group-by", "insight_type")
	require.Error(t, err)
	apiErr, ok := err.(*client.APIError)
	require.True(t, ok)
	assert.Equal(t, 3, apiErr.ExitCode())
	assert.Contains(t, stderr, "Invalid API key")
}

func TestInsightsCounts500(t *testing.T) {
	body := `{"error":{"code":"INTERNAL_ERROR","message":"Internal server error"},"meta":{"trace_id":"t2"}}`
	setupInsightsCountsServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(body))
	})

	_, stderr, err := executeCommand("insights", "counts", "--group-by", "insight_type")
	require.Error(t, err)
	apiErr, ok := err.(*client.APIError)
	require.True(t, ok)
	assert.Equal(t, 6, apiErr.ExitCode())
	assert.Contains(t, stderr, "Internal server error")
}

func TestInsightsCountsHelp(t *testing.T) {
	out, _, err := executeCommand("insights", "counts", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "Count insights grouped by")
	assert.Contains(t, out, "--group-by")
	assert.Contains(t, out, "--service-id")
	assert.Contains(t, out, "--status")
	assert.Contains(t, out, "--insight-type")
	assert.Contains(t, out, "--signal-type")
	assert.Contains(t, out, "--impact")
	assert.Contains(t, out, "--date-from")
	assert.Contains(t, out, "--date-to")
}
