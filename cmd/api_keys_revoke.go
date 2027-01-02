package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	apiKeysRevokeConfirm bool
	apiKeysRevokeForce   bool
	apiKeyIDPattern      = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	mintedAPIKeyPattern  = regexp.MustCompile(`^og_sk_[123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz]{6}_[a-f0-9]{32}$`)
	mintedPreviewPattern = regexp.MustCompile(`^og_sk_\*{3}[a-f0-9]{3}$`)
	legacyPreviewPattern = regexp.MustCompile(`^og_live_\*{3}[A-Za-z0-9]{3}$`)
	apiKeyLiteralPattern = regexp.MustCompile(`og_sk_[A-Za-z0-9]{6}_[a-fA-F0-9]{32}|og_live_[A-Za-z0-9]{32}`)
)

var apiKeysRevokeCmd = &cobra.Command{
	Use:   "revoke <api-key-id>",
	Short: "Revoke an API key",
	Args:  validateAPIKeyRevokeArgs,
	RunE:  runAPIKeysRevoke,
}

func init() {
	apiKeysCmd.AddCommand(apiKeysRevokeCmd)
	apiKeysRevokeCmd.Flags().BoolVar(&apiKeysRevokeConfirm, "confirm", false, "Skip interactive confirmation")
	apiKeysRevokeCmd.Flags().BoolVar(&apiKeysRevokeForce, "force", false, "Allow revoking a key that may be the current credential")
}

func validateAPIKeyRevokeArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.ExactArgs(1)(cmd, args); err != nil {
		return err
	}
	if !apiKeyIDPattern.MatchString(args[0]) {
		return usageErrorf("Error: api-key-id must be a UUID")
	}
	if !apiKeysRevokeConfirm && !stdinIsTerminal() {
		return usageErrorf("Error: --confirm required for non-interactive API key revocation")
	}
	return nil
}

func runAPIKeysRevoke(cmd *cobra.Command, args []string) error {
	f := newFormatter(cmd)
	c := NewClient()
	id := strings.ToLower(args[0])
	key, err := findActiveAPIKey(cmd.Context(), c, id)
	if err != nil {
		return reportAPIKeyRevokeError(f, err)
	}

	// Olive exposes only the final three characters of a minted key. A match
	// may be the current key or a collision. Unrecognised formats are ambiguous.
	credential := resolvedCreds.APIKey
	preview := key.KeyPreview
	mintedPreview := mintedPreviewPattern.MatchString(preview)
	if !apiKeysRevokeForce {
		if !mintedPreview || !mintedAPIKeyPattern.MatchString(credential) {
			return apiKeysInvalidParameters(f, "cannot determine whether this is the current API key; use --force to continue")
		}
		if strings.HasSuffix(preview, credential[len(credential)-3:]) {
			return apiKeysInvalidParameters(f, "API key preview matches the current credential; use --force to continue")
		}
	}
	if !mintedPreview && !legacyPreviewPattern.MatchString(preview) {
		preview = "unavailable"
	}
	// Descriptions are user-supplied and may contain pasted credentials.
	description := key.Description
	if credential != "" {
		description = strings.ReplaceAll(description, credential, "[redacted]")
	}
	description = apiKeyLiteralPattern.ReplaceAllString(description, "[redacted]")
	target := fmt.Sprintf("API key %q (preview: %s, id: %s)", description, preview, id)
	if !apiKeysRevokeConfirm {
		fmt.Fprintf(cmd.ErrOrStderr(), "Revoke %s? [y/N]: ", target)
		line, _ := bufio.NewReader(stdinReader).ReadString('\n')
		if !strings.EqualFold(strings.TrimSpace(line), "y") {
			fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
			return nil
		}
	} else if !f.IsQuiet() && !f.IsJSON() {
		fmt.Fprintf(cmd.ErrOrStderr(), "Revoking %s.\n", target)
	}

	resp, err := c.Delete(cmd.Context(), "/api-keys/"+id)
	if err != nil {
		return reportAPIKeyRevokeError(f, fmt.Errorf("revoking API key: %w", err))
	}
	if resp.StatusCode != http.StatusNoContent {
		if resp.StatusCode >= http.StatusBadRequest {
			_, err := parseAPIKeyRevokeResponse(resp)
			return reportAPIKeyRevokeError(f, err)
		}
		defer resp.Body.Close()
		return reportAPIKeyRevokeError(f, fmt.Errorf("revoking API key: unexpected HTTP status %d", resp.StatusCode))
	}
	defer resp.Body.Close()
	if !f.IsQuiet() && !f.IsJSON() {
		fmt.Fprintf(cmd.ErrOrStderr(), "Revoked API key (id: %s).\n", id)
	}
	return nil
}

func parseAPIKeyRevokeResponse(resp *http.Response) (*client.APIResponse, error) {
	page, err := client.ParseResponse(resp)
	if err != nil && resp.StatusCode >= http.StatusBadRequest {
		if _, ok := err.(*client.APIError); !ok {
			return nil, &client.APIError{StatusCode: resp.StatusCode}
		}
	}
	return page, err
}

func reportAPIKeyRevokeError(f *output.Formatter, err error) error {
	if apiErr, ok := err.(*client.APIError); ok {
		envelope := apiErr.ErrorResponse
		if f.IsJSON() && (envelope == nil || strings.TrimSpace(envelope.Error.Code) == "" || strings.TrimSpace(envelope.Error.Message) == "") {
			raw, _ := json.Marshal(client.ErrorResponse{
				Error: client.ErrorDetail{Code: "HTTP_ERROR", Message: fmt.Sprintf("HTTP %d", apiErr.StatusCode)},
			})
			f.PrintError(apiErr.Error(), raw)
		} else {
			printAPIError(f, err)
		}
		return err
	}
	if !f.IsJSON() {
		return err
	}
	raw, _ := json.Marshal(client.ErrorResponse{
		Error: client.ErrorDetail{Code: "API_KEY_REVOKE_FAILED", Message: err.Error()},
	})
	f.PrintError(err.Error(), raw)
	return &reportedError{err: err}
}

var errAPIKeyListChanged = errors.New("the active API key list changed during lookup; run api-keys list and try again")

func findActiveAPIKey(ctx context.Context, c *client.Client, id string) (apiKeyMetadata, error) {
	key, err := scanActiveAPIKeys(ctx, c, id)
	if err == errAPIKeyListChanged {
		return scanActiveAPIKeys(ctx, c, id)
	}
	return key, err
}

func scanActiveAPIKeys(ctx context.Context, c *client.Client, id string) (apiKeyMetadata, error) {
	var lastTotal int
	var changed bool
	query := url.Values{"limit": {"100"}}
	for offset := 0; ; {
		query.Set("offset", strconv.Itoa(offset))
		resp, err := c.Get(ctx, "/api-keys", query)
		if err != nil {
			return apiKeyMetadata{}, fmt.Errorf("requesting API keys: %w", err)
		}
		page, err := parseAPIKeyRevokeResponse(resp)
		if err != nil {
			return apiKeyMetadata{}, err
		}
		if resp.StatusCode != http.StatusOK {
			return apiKeyMetadata{}, fmt.Errorf("requesting API keys: unexpected HTTP status %d", resp.StatusCode)
		}
		var keys []apiKeyMetadata
		if err := json.Unmarshal(page.Data, &keys); err != nil {
			return apiKeyMetadata{}, fmt.Errorf("parsing API keys data: %w", err)
		}
		for _, key := range keys {
			if strings.EqualFold(key.ID, id) && (key.IsActive == nil || *key.IsActive) {
				return key, nil
			}
		}
		// Zero can also mean total was omitted. An unexpectedly empty page
		// is evidence of a change when an earlier total promised more rows.
		total := page.Meta.Total
		if total > 0 {
			changed = changed || (lastTotal > 0 && total != lastTotal)
			lastTotal = total
		}
		offset += len(keys)
		if len(keys) == 0 || (total > 0 && offset >= total) {
			if changed || (len(keys) == 0 && offset > 0 && offset < lastTotal) {
				return apiKeyMetadata{}, errAPIKeyListChanged
			}
			return apiKeyMetadata{}, &client.APIError{
				StatusCode: http.StatusNotFound,
				ErrorResponse: &client.ErrorResponse{
					Error: client.ErrorDetail{Code: "API_KEY_NOT_FOUND", Message: "API key not found"},
					Meta:  client.ResponseMeta{TraceID: page.Meta.TraceID},
				},
			}
		}
	}
}
