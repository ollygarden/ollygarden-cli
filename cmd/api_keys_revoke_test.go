package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ollygarden/ollygarden-cli/internal/auth"
	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	revokeKeyID       = "d4e5f6a7-8901-2345-6789-abcdef012345"
	revokeCredential  = "og_sk_abc123_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	revokeDescription = "CI \"temporary\"\nkey"
)

func setupAPIKeysRevokeServer(t *testing.T, terminal bool, input string, handler http.HandlerFunc) {
	t.Helper()
	setupAPIServer(t, handler)
	t.Setenv(config.ConfigFileEnvVar, t.TempDir()+"/config.yaml")
	t.Setenv(config.ContextEnvVar, "")
	t.Setenv("OLLYGARDEN_API_KEY", revokeCredential)
	oldTerminal, oldReader := stdinIsTerminal, stdinReader
	stdinIsTerminal = func() bool { return terminal }
	stdinReader = strings.NewReader(input)
	t.Cleanup(func() { stdinIsTerminal, stdinReader = oldTerminal, oldReader })
}

func apiKeyRevokeMetadata(id, preview string) string {
	return fmt.Sprintf(`{"id":%q,"description":%q,"key_preview":%q,"is_active":true}`, id, revokeDescription, preview)
}

func TestAPIKeysRevokeConfirmationAndOutput(t *testing.T) {
	for _, tc := range []struct {
		name     string
		terminal bool
		input    string
		flags    []string
		delete   bool
		stderr   string
	}{
		{name: "human confirmed", flags: []string{"--confirm"}, delete: true, stderr: "Revoking API key"},
		{name: "quiet confirmed", flags: []string{"--confirm", "--quiet"}, delete: true},
		{name: "json confirmed", flags: []string{"--confirm", "--json"}, delete: true},
		{name: "quiet accepts", terminal: true, input: " Y\n", flags: []string{"--quiet"}, delete: true, stderr: "? [y/N]:"},
		{name: "default no", terminal: true, input: "\n", stderr: "Aborted."},
		{name: "end of input", terminal: true, stderr: "Aborted."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deletes atomic.Int32
			setupAPIKeysRevokeServer(t, tc.terminal, tc.input, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "Bearer "+revokeCredential, r.Header.Get("Authorization"))
				switch r.Method {
				case http.MethodGet:
					assert.Equal(t, "/api/v1/api-keys", r.URL.Path)
					assert.Equal(t, "100", r.URL.Query().Get("limit"))
					assert.Equal(t, "0", r.URL.Query().Get("offset"))
					_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":1}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
				case http.MethodDelete:
					assert.Equal(t, "/api/v1/api-keys/"+revokeKeyID, r.URL.Path)
					deletes.Add(1)
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected request method %s", r.Method)
				}
			})

			out, stderr, err := executeCommand(append([]string{"api-keys", "revoke", strings.ToUpper(revokeKeyID)}, tc.flags...)...)
			require.NoError(t, err)
			assert.Empty(t, out)
			assert.Equal(t, tc.delete, deletes.Load() == 1)
			if tc.stderr == "" {
				assert.Empty(t, stderr)
			} else {
				assert.Contains(t, stderr, tc.stderr)
				assert.Contains(t, stderr, `"CI \"temporary\"\nkey" (preview: og_sk_***bbb, id: `+revokeKeyID+")")
			}
			if tc.name == "human confirmed" {
				assert.Contains(t, stderr, "Revoked API key (id: "+revokeKeyID+").")
			}
			assert.NotContains(t, stderr, revokeCredential)
		})
	}
}

func TestAPIKeysRevokeRedactsDescriptionCredentials(t *testing.T) {
	const legacyCredential = "og_live_0123456789abcdefghijklmnopqrstuv"
	const unknownCredential = "malformed-effective-credential"
	for _, tc := range []struct {
		name     string
		terminal bool
		flags    []string
	}{
		{name: "prompt", terminal: true},
		{name: "confirmed notice", flags: []string{"--confirm"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupAPIKeysRevokeServer(t, tc.terminal, "y\n", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				description := strings.Join([]string{revokeCredential, legacyCredential, unknownCredential}, " ")
				_, _ = fmt.Fprintf(w, `{"data":[{"id":%q,"description":%q,"key_preview":"og_sk_***bbb","is_active":true}],"meta":{"total":1}}`, revokeKeyID, description)
			})
			t.Setenv("OLLYGARDEN_API_KEY", unknownCredential)
			out, stderr, err := executeCommand(append([]string{"api-keys", "revoke", revokeKeyID, "--force"}, tc.flags...)...)
			require.NoError(t, err)
			assert.Empty(t, out)
			assert.Contains(t, stderr, `"[redacted] [redacted] [redacted]"`)
			for _, credential := range []string{revokeCredential, legacyCredential, unknownCredential} {
				assert.NotContains(t, stderr, credential)
			}
		})
	}
}

func TestAPIKeysRevokeCurrentCredentialGuard(t *testing.T) {
	for _, tc := range []struct {
		name       string
		preview    string
		credential string
		flags      []string
		want       string
		delete     bool
	}{
		{name: "same preview", preview: "og_sk_***aaa", want: "preview matches the current credential"},
		{name: "forced self", preview: "og_sk_***aaa", flags: []string{"--force"}, want: "og_sk_***aaa", delete: true},
		{name: "absent preview", want: "cannot determine"},
		{name: "unrecognised preview", preview: revokeCredential, want: "cannot determine"},
		{name: "forced unrecognised preview", preview: revokeCredential, flags: []string{"--force"}, want: "preview: unavailable", delete: true},
		{name: "legacy preview", preview: "og_live_***B12", want: "cannot determine"},
		{name: "forced legacy preview", preview: "og_live_***B12", flags: []string{"--force"}, want: "og_live_***B12", delete: true},
		{name: "unknown caller", preview: "og_sk_***bbb", credential: "unknown-credential", want: "cannot determine"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deletes atomic.Int32
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					deletes.Add(1)
					w.WriteHeader(http.StatusNoContent)
					return
				}
				_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":1}}`, apiKeyRevokeMetadata(revokeKeyID, tc.preview))
			})
			if tc.credential != "" {
				t.Setenv("OLLYGARDEN_API_KEY", tc.credential)
			}
			_, stderr, err := executeCommand(append([]string{"api-keys", "revoke", revokeKeyID, "--confirm"}, tc.flags...)...)
			if tc.delete {
				require.NoError(t, err)
				assert.EqualValues(t, 1, deletes.Load())
			} else {
				require.Error(t, err)
				assert.Equal(t, 2, handleRootErr(err, nil))
				assert.Zero(t, deletes.Load())
				assert.Contains(t, stderr, "--force")
			}
			assert.Contains(t, stderr, tc.want)
			assert.NotContains(t, stderr, revokeCredential)
		})
	}
}

func TestAPIKeysRevokeUsesResolvedCredential(t *testing.T) {
	const savedCredential = "og_sk_def456_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	var deletes atomic.Int32
	setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			assert.Equal(t, "Bearer "+revokeCredential, r.Header.Get("Authorization"))
			deletes.Add(1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":1}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
	})
	cfg := config.New()
	cfg.CurrentContext = "saved"
	cfg.Contexts["saved"] = &config.Context{APIURL: apiURL, APIKey: savedCredential}
	require.NoError(t, config.Write(cfg))
	t.Setenv("OLLYGARDEN_API_KEY", "")

	_, stderr, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm")
	require.Error(t, err)
	assert.Contains(t, stderr, "preview matches the current credential")
	assert.NotContains(t, stderr, savedCredential)
	assert.Zero(t, deletes.Load())

	t.Setenv("OLLYGARDEN_API_KEY", revokeCredential)
	_, stderr, err = executeCommand("api-keys", "revoke", revokeKeyID, "--confirm")
	require.NoError(t, err)
	assert.EqualValues(t, 1, deletes.Load())
	assert.NotContains(t, stderr, revokeCredential)
}

func TestAPIKeysRevokeFindsTargetOnLaterPage(t *testing.T) {
	var deletes atomic.Int32
	setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			assert.Equal(t, "/api/v1/api-keys/"+revokeKeyID, r.URL.Path)
			deletes.Add(1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		switch offset := r.URL.Query().Get("offset"); offset {
		case "0":
			_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":2}}`, apiKeyRevokeMetadata("550e8400-e29b-41d4-a716-446655440000", "og_sk_***aaa"))
		case "1":
			_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":2}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
		default:
			t.Errorf("unexpected offset %s", offset)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	_, _, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm")
	require.NoError(t, err)
	assert.EqualValues(t, 1, deletes.Load())
}

func TestAPIKeysRevokeMissingTarget(t *testing.T) {
	for _, data := range []string{`[]`, `[{"id":"` + revokeKeyID + `","is_active":false}]`} {
		t.Run(data, func(t *testing.T) {
			var requests atomic.Int32
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				if requests.Add(1) > 1 {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = fmt.Fprintf(w, `{"data":%s,"meta":{"total":1,"trace_id":"trace-list"}}`, data)
			})
			out, stderr, err := executeCommand("api-keys", "revoke", revokeKeyID, "--force", "--confirm", "--json")
			require.Error(t, err)
			assert.Equal(t, 4, handleRootErr(err, nil))
			assert.EqualValues(t, 1, requests.Load())
			assert.Empty(t, out)
			assert.JSONEq(t, `{"error":{"code":"API_KEY_NOT_FOUND","message":"API key not found"},"meta":{"trace_id":"trace-list"}}`, stderr)
		})
	}
}

func TestAPIKeysRevokeValidationBeforeRequest(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{name: "missing id", want: "accepts 1 arg"},
		{name: "bad id", args: []string{"wrong/id", "--confirm"}, want: "api-key-id must be a UUID"},
		{name: "confirmation required", args: []string{revokeKeyID}, want: "--confirm required"},
		{name: "force does not confirm", args: []string{revokeKeyID, "--force"}, want: "--confirm required"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			})
			t.Setenv("OLLYGARDEN_API_KEY", "")
			_, _, err := executeCommand(append([]string{"api-keys", "revoke"}, tc.args...)...)
			require.ErrorContains(t, err, tc.want)
			assert.Equal(t, 2, handleRootErr(err, &strings.Builder{}))
		})
	}
}

func TestAPIKeysRevokeMissingCredentials(t *testing.T) {
	setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusInternalServerError)
	})
	t.Setenv("OLLYGARDEN_API_KEY", "")
	_, _, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm")
	var authErr *auth.Error
	require.ErrorAs(t, err, &authErr)
	assert.Equal(t, "NO_CREDENTIALS", authErr.Code)
	assert.Equal(t, 3, authErr.ExitCode)
}

func TestAPIKeysRevokeAPIErrors(t *testing.T) {
	for _, tc := range []struct {
		method string
		status int
		code   string
		exit   int
	}{
		{http.MethodGet, http.StatusUnauthorized, "INVALID_API_KEY", 3},
		{http.MethodGet, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", 5},
		{http.MethodDelete, http.StatusNotFound, "API_KEY_NOT_FOUND", 4},
		{http.MethodDelete, http.StatusForbidden, "FORBIDDEN", 1},
		{http.MethodDelete, http.StatusInternalServerError, "INTERNAL_ERROR", 6},
		{http.MethodDelete, http.StatusServiceUnavailable, "MUTATIONS_PAUSED", 6},
	} {
		t.Run(tc.code, func(t *testing.T) {
			body := `{"error":{"code":"` + tc.code + `","message":"request failed"},"meta":{"trace_id":"trace-error"}}`
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == tc.method {
					w.WriteHeader(tc.status)
					_, _ = fmt.Fprint(w, body)
					return
				}
				assert.Equal(t, http.MethodGet, r.Method)
				_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":1}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
			})
			out, stderr, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm", "--json")
			require.Error(t, err)
			assert.Equal(t, tc.exit, handleRootErr(err, nil))
			assert.Empty(t, out)
			assert.JSONEq(t, body, stderr)
		})
	}
}

func TestAPIKeysRevokeHelp(t *testing.T) {
	out, _, err := executeCommand("api-keys", "revoke", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "revoke <api-key-id>")
	assert.Contains(t, out, "--confirm")
	assert.Contains(t, out, "--force")
}

func TestAPIKeysRevokeListCanOmitTotal(t *testing.T) {
	for _, targetExists := range []bool{true, false} {
		t.Run(fmt.Sprintf("target exists=%t", targetExists), func(t *testing.T) {
			var deletes atomic.Int32
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					deletes.Add(1)
					w.WriteHeader(http.StatusNoContent)
					return
				}
				switch r.URL.Query().Get("offset") {
				case "0":
					_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{}}`, apiKeyRevokeMetadata("550e8400-e29b-41d4-a716-446655440000", "og_sk_***aaa"))
				case "1":
					if targetExists {
						_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
					} else {
						_, _ = fmt.Fprint(w, `{"data":[],"meta":{"trace_id":"second-page"}}`)
					}
				default:
					t.Errorf("unexpected offset %s", r.URL.Query().Get("offset"))
					w.WriteHeader(http.StatusBadRequest)
				}
			})
			_, stderr, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm", "--json")
			if targetExists {
				require.NoError(t, err)
				assert.EqualValues(t, 1, deletes.Load())
			} else {
				require.Error(t, err)
				assert.Equal(t, 4, handleRootErr(err, nil))
				assert.Contains(t, stderr, "second-page")
				assert.Zero(t, deletes.Load())
			}
		})
	}
}

func TestAPIKeysRevokeRetriesUnstableLookupOnce(t *testing.T) {
	for _, tc := range []struct {
		name   string
		second string
		exit   int
	}{
		{name: "target moves into first page", second: "found"},
		{name: "stable miss", second: "missing", exit: 4},
		{name: "unstable miss", second: "changed", exit: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var starts, deletes atomic.Int32
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					deletes.Add(1)
					w.WriteHeader(http.StatusNoContent)
					return
				}
				var id = "550e8400-e29b-41d4-a716-446655440000"
				var total int
				switch r.URL.Query().Get("offset") {
				case "0":
					total = 2
					switch starts.Add(1) {
					case 1:
					case 2:
						switch tc.second {
						case "found":
							id = revokeKeyID
						case "missing":
							total = 1
						}
					default:
						t.Error("unexpected third scan")
						w.WriteHeader(http.StatusBadRequest)
						return
					}
				case "1":
					total = 1
				default:
					t.Errorf("unexpected offset %s", r.URL.Query().Get("offset"))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":%d}}`, apiKeyRevokeMetadata(id, "og_sk_***bbb"), total)
			})
			_, stderr, err := executeCommand("api-keys", "revoke", revokeKeyID, "--confirm", "--json")
			assert.EqualValues(t, 2, starts.Load())
			if tc.exit == 0 {
				require.NoError(t, err)
				assert.EqualValues(t, 1, deletes.Load())
				return
			}
			require.Error(t, err)
			var rootStderr strings.Builder
			assert.Equal(t, tc.exit, handleRootErr(err, &rootStderr))
			assert.Empty(t, rootStderr.String())
			assert.Zero(t, deletes.Load())
			if tc.exit == 1 {
				assert.Contains(t, stderr, "API_KEY_REVOKE_FAILED")
				assert.Contains(t, stderr, "run api-keys list and try again")
			} else {
				assert.Contains(t, stderr, "API_KEY_NOT_FOUND")
			}
		})
	}
}

func TestAPIKeysRevokeJSONHandlesLocalAndMalformedErrors(t *testing.T) {
	for _, tc := range []struct {
		name, method, body, code, message string
		status, exit                      int
		truncated                         bool
	}{
		{name: "transport", code: "API_KEY_REVOKE_FAILED", message: "requesting API keys", exit: 1},
		{name: "bad list envelope", method: http.MethodGet, body: `broken`, code: "API_KEY_REVOKE_FAILED", message: "parsing response", status: 200, exit: 1},
		{name: "bad list data", method: http.MethodGet, body: `{"data":{}}`, code: "API_KEY_REVOKE_FAILED", message: "parsing API keys data", status: 200, exit: 1},
		{name: "unexpected DELETE success", method: http.MethodDelete, code: "API_KEY_REVOKE_FAILED", message: "unexpected HTTP status 200", status: 200, exit: 1},
		{name: "missing DELETE error envelope", method: http.MethodDelete, code: "HTTP_ERROR", message: "HTTP 429", status: 429, exit: 5},
		{name: "incomplete DELETE error envelope", method: http.MethodDelete, body: `{}`, code: "HTTP_ERROR", message: "HTTP 429", status: 429, exit: 5},
		{name: "null error envelope", method: http.MethodGet, body: `null`, code: "HTTP_ERROR", message: "HTTP 401", status: 401, exit: 3},
		{name: "truncated list error", method: http.MethodGet, body: `{"error":`, code: "HTTP_ERROR", message: "HTTP 503", status: 503, exit: 6, truncated: true},
		{name: "truncated DELETE error", method: http.MethodDelete, body: `{"error":`, code: "HTTP_ERROR", message: "HTTP 429", status: 429, exit: 5, truncated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var deletes atomic.Int32
			setupAPIKeysRevokeServer(t, false, "", func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodDelete {
					deletes.Add(1)
				}
				if r.Method == tc.method {
					if tc.truncated {
						w.Header().Set("Content-Length", "100")
					}
					w.WriteHeader(tc.status)
					_, _ = fmt.Fprint(w, tc.body)
					return
				}
				_, _ = fmt.Fprintf(w, `{"data":[%s],"meta":{"total":1}}`, apiKeyRevokeMetadata(revokeKeyID, "og_sk_***bbb"))
			})
			args := []string{"api-keys", "revoke", revokeKeyID, "--confirm", "--json"}
			if tc.method == "" {
				args = append(args, "--api-url=http://")
			}
			out, stderr, err := executeCommand(args...)
			require.Error(t, err)
			var rootStderr strings.Builder
			assert.Equal(t, tc.exit, handleRootErr(err, &rootStderr))
			assert.Empty(t, rootStderr.String())
			assert.Empty(t, out)
			var envelope client.ErrorResponse
			require.NoError(t, json.Unmarshal([]byte(stderr), &envelope))
			assert.Equal(t, tc.code, envelope.Error.Code)
			assert.Contains(t, envelope.Error.Message, tc.message)
			if tc.method == http.MethodDelete {
				assert.EqualValues(t, 1, deletes.Load())
			} else {
				assert.Zero(t, deletes.Load())
			}
		})
	}
}
