package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/exitcode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupAnalyticsServicesServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	oldLimit := analyticsServicesLimit
	setupAPIServer(t, handler)
	t.Cleanup(func() {
		analyticsServicesLimit = oldLimit
		analyticsServicesPeriodStart = ""
		analyticsServicesPeriodEnd = ""
		analyticsServicesServiceName = ""
	})
}

func analyticsServicesResponse(services string) string {
	return `{"data":{"period_start":"2024-01-01T00:00:00Z","period_end":"2024-01-08T00:00:00Z","services":[` + services + `]},"meta":{"timestamp":"2026-02-19T12:00:00Z","trace_id":"tr1"}}`
}

func analyticsServiceJSON(name, env string, totalBytes int64, totalPct float64, version string) string {
	versionJSON := "null"
	if version != "" {
		versionJSON = `{"id":"ver-1","version":"` + version + `"}`
	}
	return `{"name":"` + name + `","namespace":"production","environment":"` + env +
		`","total_bytes":` + itoa(int(totalBytes)) + `,"total_percent":` +
		json.Number(func() string { b, _ := json.Marshal(totalPct); return string(b) }()).String() +
		`,"metrics_bytes":500000000,"metrics_percent":40.5,"metrics_count":1000000` +
		`,"traces_bytes":600000000,"traces_percent":48.6,"traces_count":50000` +
		`,"logs_bytes":134567890,"logs_percent":10.9,"logs_count":200000` +
		`,"latest_version":` + versionJSON + `}`
}

func TestAnalyticsServicesHuman(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0")
	s2 := analyticsServiceJSON("auth-service", "staging", 567000000, 22.1, "1.3.0")
	body := analyticsServicesResponse(s1 + "," + s2)

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/analytics/services", r.URL.Path)
		assert.Equal(t, "GET", r.Method)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	out, stderr, err := executeCommand("analytics", "services")
	require.NoError(t, err)
	assert.Contains(t, out, "api-gateway")
	assert.Contains(t, out, "auth-service")
	assert.Contains(t, out, "prod")
	assert.Contains(t, out, "staging")
	assert.Contains(t, out, "1.2 GB")
	assert.Contains(t, out, "567.0 MB")
	assert.Contains(t, out, "45.2%")
	assert.Contains(t, out, "22.1%")
	assert.Contains(t, out, "2.0.0")
	assert.Contains(t, out, "1.3.0")
	assert.Contains(t, stderr, "Period: 2024-01-01T00:00:00Z to 2024-01-08T00:00:00Z")
}

func TestAnalyticsServicesJSON(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0")
	body := analyticsServicesResponse(s1)

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	out, _, err := executeCommand("analytics", "services", "--json")
	require.NoError(t, err)

	var envelope client.APIResponse
	require.NoError(t, json.Unmarshal([]byte(out), &envelope))
	assert.Equal(t, "tr1", envelope.Meta.TraceID)
	assert.Contains(t, string(envelope.Data), "api-gateway")
}

func TestAnalyticsServicesQuiet(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0")
	body := analyticsServicesResponse(s1)

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	out, _, err := executeCommand("analytics", "services", "--quiet")
	require.NoError(t, err)
	assert.Empty(t, out)
}

func TestAnalyticsServicesFlags(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0")
	body := analyticsServicesResponse(s1)

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "10", q.Get("limit"))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	_, _, err := executeCommand("analytics", "services", "--limit", "10")
	require.NoError(t, err)
}

func TestAnalyticsServicesInvalidLimit(t *testing.T) {
	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server with invalid limit")
	})

	_, _, err := executeCommand("analytics", "services", "--limit", "0")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--limit")

	_, _, err = executeCommand("analytics", "services", "--limit", "101")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--limit")
	assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))
}

func TestAnalyticsServicesNilVersion(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "")
	body := analyticsServicesResponse(s1)

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	out, _, err := executeCommand("analytics", "services")
	require.NoError(t, err)
	assert.Contains(t, out, "\u2014") // em dash for nil latest_version
}

func TestAnalyticsServices401(t *testing.T) {
	body := `{"error":{"code":"INVALID_API_KEY","message":"Invalid API key"},"meta":{"trace_id":"t1"}}`
	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(body))
	})

	_, stderr, err := executeCommand("analytics", "services")
	require.Error(t, err)
	apiErr, ok := err.(*client.APIError)
	require.True(t, ok)
	assert.Equal(t, 3, apiErr.ExitCode())
	assert.Contains(t, stderr, "Invalid API key")
}

func TestAnalyticsServices500(t *testing.T) {
	body := `{"error":{"code":"INTERNAL_ERROR","message":"Internal server error"},"meta":{"trace_id":"t2"}}`
	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(body))
	})

	_, stderr, err := executeCommand("analytics", "services")
	require.Error(t, err)
	apiErr, ok := err.(*client.APIError)
	require.True(t, ok)
	assert.Equal(t, 6, apiErr.ExitCode())
	assert.Contains(t, stderr, "Internal server error")
}

func TestAnalyticsServicesHelp(t *testing.T) {
	out, _, err := executeCommand("analytics", "services", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "List service analytics")
	assert.Contains(t, out, "--limit")
	assert.Contains(t, out, "24h, 7d, 30d, or 90d")
	assert.Contains(t, out, "most recent UTC hour boundary")
}

func TestAnalyticsServicesPeriodPreset(t *testing.T) {
	tests := []struct {
		period string
		hours  int
	}{
		{"24h", 24},
		{"7d", 168},
		{"30d", 720},
		{"90d", 2160},
	}
	for _, tt := range tests {
		t.Run(tt.period, func(t *testing.T) {
			firstPossibleEnd := time.Now().UTC().Truncate(time.Hour)
			setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
				lastPossibleEnd := time.Now().UTC().Truncate(time.Hour)
				query := r.URL.Query()
				assert.Len(t, query, 4)
				assert.Equal(t, "10", query.Get("limit"))
				assert.Equal(t, "check out", query.Get("service_name"))
				end, err := time.Parse(time.RFC3339, query.Get("period_end"))
				if assert.NoError(t, err) {
					assert.False(t, end.Before(firstPossibleEnd))
					assert.False(t, end.After(lastPossibleEnd))
					assert.Equal(t, end.UTC().Truncate(time.Hour).Format(time.RFC3339), query.Get("period_end"))
					start := end.Add(-time.Duration(tt.hours) * time.Hour)
					assert.Equal(t, start.UTC().Format(time.RFC3339), query.Get("period_start"))
				}
				w.Write([]byte(analyticsServicesResponse("")))
			})

			_, _, err := executeCommand("analytics", "services", "--period", tt.period,
				"--limit", "10", "--service-name", "check out")
			require.NoError(t, err)
		})
	}
}

func TestAnalyticsServicesPeriodAndServiceName(t *testing.T) {
	body := analyticsServicesResponse(analyticsServiceJSON("check out", "prod", 1234567890, 45.2, "2.0.0"))

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "limit=50&period_end=2026-11-08T00%3A00%3A00%2B01%3A00&period_start=2026-11-01T00%3A00%3A00Z&service_name=check+out", r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	_, _, err := executeCommand("analytics", "services",
		"--period-start", "2026-11-01T00:00:00Z",
		"--period-end", "2026-11-08T00:00:00+01:00",
		"--service-name", "check out")
	require.NoError(t, err)
}

func TestAnalyticsServicesSendsNoFilterByDefault(t *testing.T) {
	body := analyticsServicesResponse(analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0"))

	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "limit=50", r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(body))
	})

	_, _, err := executeCommand("analytics", "services")
	require.NoError(t, err)
}

func TestAnalyticsServicesInvalidPeriod(t *testing.T) {
	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach server with an invalid period")
		w.WriteHeader(http.StatusBadRequest)
	})

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"start without end", []string{"--period-start", "2026-11-01T00:00:00Z"}, "--period-start and --period-end must be set together"},
		{"end without start", []string{"--period-end", "2026-11-08T00:00:00Z"}, "--period-start and --period-end must be set together"},
		{"start not a timestamp", []string{"--period-start", "yesterday", "--period-end", "2026-11-08T00:00:00Z"}, "--period-start must be RFC3339"},
		{"end is a date only", []string{"--period-start", "2026-11-01T00:00:00Z", "--period-end", "2026-11-08"}, "--period-end must be RFC3339"},
		{"both given empty", []string{"--period-start=", "--period-end="}, "--period-start must be RFC3339"},
		{"start given empty", []string{"--period-start=", "--period-end", "2026-11-08T00:00:00Z"}, "--period-start must be RFC3339"},
		{"empty preset", []string{"--period="}, "--period must be one of 24h, 7d, 30d, or 90d"},
		{"unknown preset", []string{"--period", "1h"}, "--period must be one of 24h, 7d, 30d, or 90d"},
		{"preset with only start", []string{"--period", "7d", "--period-start", "2026-11-01T00:00:00Z"}, "--period cannot be combined with --period-start or --period-end"},
		{"preset with only end", []string{"--period", "7d", "--period-end", "2026-11-08T00:00:00Z"}, "--period cannot be combined with --period-start or --period-end"},
		{"preset with both bounds", []string{"--period", "7d", "--period-start", "2026-11-01T00:00:00Z", "--period-end", "2026-11-08T00:00:00Z"}, "--period cannot be combined with --period-start or --period-end"},
		{"preset with empty bound", []string{"--period", "7d", "--period-end="}, "--period cannot be combined with --period-start or --period-end"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analyticsServicesPeriodStart, analyticsServicesPeriodEnd = "", ""
			_, _, err := executeCommand(append([]string{"analytics", "services"}, tt.args...)...)
			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
			assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))
		})
	}
}

func TestAnalyticsServicesPresetValidationPrecedesAuth(t *testing.T) {
	t.Setenv("OLLYGARDEN_API_KEY", "")
	t.Setenv("OLLYGARDEN_CONTEXT", "")
	t.Setenv("OLLYGARDEN_CONFIG", t.TempDir()+"/config.yaml")

	_, _, err := executeCommand("analytics", "services", "--period=1h")
	require.ErrorContains(t, err, "--period must be one of")
	assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))

	_, _, err = executeCommand("analytics", "services", "--period=7d", "--period-end=")
	require.ErrorContains(t, err, "--period cannot be combined")
	assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))
}

func TestAnalyticsServicesOrganizationTotal(t *testing.T) {
	s1 := analyticsServiceJSON("api-gateway", "prod", 1234567890, 45.2, "2.0.0")
	withTotals := `{"data":{"period_start":"2026-11-01T00:00:00Z","period_end":"2026-11-08T00:00:00Z",` +
		`"organization_totals":{"total_bytes":2731344889,"metrics_bytes":1100000000,"metrics_count":2200000,"traces_bytes":1300000000,"traces_count":110000,"logs_bytes":331344889,"logs_count":430000},` +
		`"services":[` + s1 + `]},"meta":{"timestamp":"2026-02-19T12:00:00Z","trace_id":"tr1"}}`

	t.Run("printed when the API sends it", func(t *testing.T) {
		setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(withTotals))
		})

		_, stderr, err := executeCommand("analytics", "services")
		require.NoError(t, err)
		assert.Contains(t, stderr, "Organization total: 2.7 GB (metrics 1.1 GB, traces 1.3 GB, logs 331.3 MB)")
	})

	t.Run("left out when the API does not send it", func(t *testing.T) {
		setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(analyticsServicesResponse(s1)))
		})

		_, stderr, err := executeCommand("analytics", "services")
		require.NoError(t, err)
		assert.NotContains(t, stderr, "Organization total")
	})

	t.Run("kept in json output", func(t *testing.T) {
		setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(withTotals))
		})

		out, _, err := executeCommand("analytics", "services", "--json")
		require.NoError(t, err)
		assert.Contains(t, out, `"organization_totals"`)
		assert.Contains(t, out, `"logs_count":430000`)
	})
}

func TestAnalyticsServicesAPIRejectsPeriod(t *testing.T) {
	setupAnalyticsServicesServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":"INVALID_PARAMETERS","message":"period must not be wider than 90 days"},"meta":{"timestamp":"2026-02-19T12:00:00Z","trace_id":"tr1"}}`))
	})

	_, stderr, err := executeCommand("analytics", "services",
		"--period-start", "2026-01-01T00:00:00Z", "--period-end", "2026-11-08T00:00:00Z")
	require.Error(t, err)
	assert.Contains(t, stderr, "period must not be wider than 90 days")
}
