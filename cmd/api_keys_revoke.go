package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/ollygarden/ollygarden-cli/internal/client"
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
		printAPIError(f, err)
		return err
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
		return fmt.Errorf("revoking API key: %w", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		if _, err := client.ParseResponse(resp); err != nil {
			printAPIError(f, err)
			return err
		}
		return fmt.Errorf("revoking API key: unexpected HTTP status %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	if !f.IsQuiet() && !f.IsJSON() {
		fmt.Fprintf(cmd.ErrOrStderr(), "Revoked API key (id: %s).\n", id)
	}
	return nil
}

func findActiveAPIKey(ctx context.Context, c *client.Client, id string) (apiKeyMetadata, error) {
	query := url.Values{"limit": {"100"}}
	for offset := 0; ; {
		query.Set("offset", strconv.Itoa(offset))
		resp, err := c.Get(ctx, "/api-keys", query)
		if err != nil {
			return apiKeyMetadata{}, fmt.Errorf("requesting API keys: %w", err)
		}
		page, err := client.ParseResponse(resp)
		if err != nil {
			return apiKeyMetadata{}, err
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
		// The list sets total and may omit has_more. An empty page can result
		// from concurrent revocations and cannot advance the offset.
		if len(keys) == 0 || len(keys) >= page.Meta.Total-offset {
			return apiKeyMetadata{}, &client.APIError{
				StatusCode: http.StatusNotFound,
				ErrorResponse: &client.ErrorResponse{
					Error: client.ErrorDetail{Code: "API_KEY_NOT_FOUND", Message: "API key not found"},
					Meta:  client.ResponseMeta{TraceID: page.Meta.TraceID},
				},
			}
		}
		offset += len(keys)
	}
}
