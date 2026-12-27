package cmd

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/ollygarden/ollygarden-cli/internal/exitcode"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Bad input must exit 2 and must never reach the API.
func TestBadFlagInputExitsWithUsageCode(t *testing.T) {
	const id = "00000000-0000-0000-0000-000000000001"

	tests := []struct {
		name string
		args []string
		want string
	}{
		// Rejected by the flag parser.
		{"limit is not a number", []string{"insights", "list", "--limit", "abc"}, "invalid argument"},
		{"unknown flag", []string{"insights", "list", "--nope"}, "unknown flag: --nope"},
		{"unknown flag on a command group", []string{"services", "--nope"}, "unknown flag: --nope"},

		// Rejected by the command before the request.
		{"insights list limit", []string{"insights", "list", "--limit", "0"}, "--limit must be between 1 and 100"},
		{"insights list offset", []string{"insights", "list", "--offset", "-1"}, "--offset must be >= 0"},
		{"insights list status", []string{"insights", "list", "--status", "nope"}, "--status must contain only"},
		{"insights list date", []string{"insights", "list", "--date-from", "yesterday"}, "--date-from must be RFC3339"},
		{"insights counts missing group-by", []string{"insights", "counts"}, "--group-by is required"},
		{"insights counts invalid group-by", []string{"insights", "counts", "--group-by", "service"}, "--group-by is required"},
		{"insights counts service ID", []string{"insights", "counts", "--group-by", "insight_type", "--service-id", "svc-123"}, "--service-id must be a UUID"},
		{"insights counts date field", []string{"insights", "counts", "--group-by", "insight_type", "--date-field", "updated_at"}, "--date-field must be one of"},
		{"insights counts empty date field", []string{"insights", "counts", "--group-by", "insight_type", "--date-field", ""}, "--date-field must be one of"},
		{"insights counts status", []string{"insights", "counts", "--group-by", "insight_type", "--status", "nope"}, "--status must contain only"},
		{"services list limit", []string{"services", "list", "--limit", "101"}, "--limit must be between 1 and 100"},
		{"services grouped order", []string{"services", "grouped", "--view", "service", "--order", "up"}, "--order must be one of"},
		{"services search without a query", []string{"services", "search"}, "query is required"},
		{"services versions limit", []string{"services", "versions", id, "--limit", "51"}, "--limit must be between 1 and 50"},
		{"services insights offset", []string{"services", "insights", id, "--offset", "-1"}, "--offset must be >= 0"},
		{"analytics services limit", []string{"analytics", "services", "--limit", "0"}, "--limit must be between 1 and 100"},
		{"analytics log-volume period", []string{"analytics", "log-volume", "--period", "2h"}, "--period must be one of"},
		{"webhooks list limit", []string{"webhooks", "list", "--limit", "0"}, "--limit must be between 1 and 100"},
		{"webhooks create severity", []string{"webhooks", "create", "--name", "n", "--url", "https://example.com", "--min-severity", "Huge"}, "--min-severity must be one of"},
		{"webhooks update without a flag", []string{"webhooks", "update", id}, "at least one flag is required"},
		{"webhooks deliveries list limit", []string{"webhooks", "deliveries", "list", id, "--limit", "0"}, "--limit must be between 1 and 100"},
		{"snapshot pagination", []string{"services", "grouped", "--view", "service", "--max-pages", "2"}, "--max-pages requires --all"},
		{"api url without a scheme", []string{"organization", "--api-url", "api.example.com"}, "--api-url must include scheme"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupAPIServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("bad input reached the API: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			})

			_, _, err := executeCommand(tt.args...)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
			var stderr strings.Builder
			assert.Equal(t, exitcode.Usage, handleRootErr(err, &stderr))
			assert.Equal(t, err.Error()+"\n", stderr.String(), "the message is printed once, unchanged")
		})
	}
}

// Cobra's own checks on arguments and required flags must carry the usage code too.
func TestBadArgumentsExitWithUsageCode(t *testing.T) {

	tests := []struct {
		name string
		args []string
		want string
	}{
		{"missing argument", []string{"insights", "get"}, "accepts 1 arg(s), received 0"},
		{"extra argument", []string{"insights", "list", "extra"}, "unknown command"},
		{"missing required flags", []string{"webhooks", "create"}, "required flag(s)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupAPIServer(t, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("bad input reached the API: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			})

			_, _, err := executeCommand(tt.args...)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
			assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))
		})
	}
}

// The caller's mistake is reported before a missing credential: fixing the command comes first.
func TestMissingRequiredFlagWinsOverMissingCredentials(t *testing.T) {
	t.Setenv("OLLYGARDEN_API_KEY", "")
	t.Setenv("OLLYGARDEN_CONTEXT", "")
	t.Setenv("OLLYGARDEN_CONFIG", t.TempDir()+"/config.yaml")

	_, _, err := executeCommand("webhooks", "create")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag(s)")
	assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))

	_, _, err = executeCommand("webhooks", "create", "--name", "n", "--url", "https://example.com")

	require.Error(t, err)
	assert.Equal(t, exitcode.Auth, handleRootErr(err, io.Discard), "with the flags present the missing credential is the error")
}

// Cobra adds the completion commands itself, at run time; their argument checks must be covered too.
func TestCompletionArgumentsExitWithUsageCode(t *testing.T) {
	t.Setenv("OLLYGARDEN_API_KEY", "og_sk_test_key")
	t.Setenv("OLLYGARDEN_CONFIG", t.TempDir()+"/config.yaml")

	_, _, err := executeCommand("completion", "bash", "extra")

	require.Error(t, err)
	assert.Equal(t, exitcode.Usage, handleRootErr(err, io.Discard))

	_, _, err = executeCommand("completion", "bash")

	require.NoError(t, err, "without the extra argument the script is still generated")
}

// A failure that is not bad input keeps the general code.
func TestNonUsageFailureKeepsGeneralCode(t *testing.T) {
	setupAPIServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": "not an object", "meta": {}}`))
	})

	_, _, err := executeCommand("organization")

	require.Error(t, err)
	assert.Equal(t, exitcode.General, handleRootErr(err, io.Discard))
}
