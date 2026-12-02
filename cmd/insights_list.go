package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	insightsListLimit       int
	insightsListOffset      int
	insightsListServiceID   string
	insightsListStatus      string
	insightsListInsightType string
	insightsListSignalType  string
	insightsListImpact      string
	insightsListDateFrom    string
	insightsListDateTo      string
	insightsListSort        string
	insightsListSnapshot    snapshotFlags
)

type insightsListItem struct {
	ID          string              `json:"id"`
	Status      string              `json:"status"`
	ServiceName string              `json:"service_name"`
	InsightType *insightTypeCompact `json:"insight_type"`
	CreatedAt   string              `json:"created_at"`
	DetectedTS  string              `json:"detected_ts"`
}

var insightsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List insights",
	Args:  cobra.NoArgs,
	RunE:  runInsightsList,
}

func init() {
	insightsCmd.AddCommand(insightsListCmd)
	insightsListCmd.Flags().IntVar(&insightsListLimit, "limit", 20, "Maximum number of results (1-100)")
	insightsListCmd.Flags().IntVar(&insightsListOffset, "offset", 0, "Number of results to skip (≥0)")
	insightsListCmd.Flags().StringVar(&insightsListServiceID, "service-id", "", "Filter by service ID")
	insightsListCmd.Flags().StringVar(&insightsListStatus, "status", "", "Filter by status (comma-separated: active, archived, muted)")
	insightsListCmd.Flags().StringVar(&insightsListInsightType, "insight-type", "", "Filter by exact insight type names (comma-separated, 1-100 values, each 1-128 characters)")
	insightsListCmd.Flags().StringVar(&insightsListSignalType, "signal-type", "", "Filter by signal type (trace, metric, log, resource). Each names where the finding lives in the OTLP model, not which signal carried the evidence: a resource-attribute finding is always \"resource\", even if what it describes is a metric.")
	insightsListCmd.Flags().StringVar(&insightsListImpact, "impact", "", "Filter by impact (comma-separated: Critical, Important, Normal, Low)")
	insightsListCmd.Flags().StringVar(&insightsListDateFrom, "date-from", "", "Filter created_at >= this date (RFC3339)")
	insightsListCmd.Flags().StringVar(&insightsListDateTo, "date-to", "", "Filter created_at <= this date (RFC3339)")
	insightsListCmd.Flags().StringVar(&insightsListSort, "sort", "-created_at", "Sort field (prefix +/- for asc/desc: detected_ts, created_at, updated_at, impact, signal_type)")
	insightsListCmd.Flags().BoolVar(&insightsListSnapshot.enabled, "snapshot", false, "Start a mutation-stable snapshot")
	insightsListCmd.Flags().StringVar(&insightsListSnapshot.cursor, "cursor", "", "Continue with an opaque snapshot cursor")
	insightsListCmd.Flags().BoolVar(&insightsListSnapshot.all, "all", false, "Read all pages from one mutation-stable snapshot")
	insightsListCmd.Flags().IntVar(&insightsListSnapshot.maxPages, "max-pages", 0, "Stop --all after this many pages and release the snapshot (0 means unlimited)")
}

func runInsightsList(cmd *cobra.Command, args []string) error {
	if insightsListLimit < 1 || insightsListLimit > 100 {
		return usageErrorf("--limit must be between 1 and 100")
	}
	if insightsListOffset < 0 {
		return usageErrorf("--offset must be >= 0")
	}
	if err := validateInsightsListFilters(); err != nil {
		return err
	}
	if err := insightsListSnapshot.validate(insightsListOffset, jsonMode); err != nil {
		return err
	}

	c := NewClient()
	f := output.New(cmd.OutOrStdout(), cmd.ErrOrStderr(), jsonMode, quiet)

	query := url.Values{}
	query.Set("limit", strconv.Itoa(insightsListLimit))
	query.Set("offset", strconv.Itoa(insightsListOffset))
	query.Set("sort", insightsListSort)
	if insightsListServiceID != "" {
		query.Set("service_id", insightsListServiceID)
	}
	if insightsListStatus != "" {
		query.Set("status", insightsListStatus)
	}
	if insightsListInsightType != "" {
		query.Set("insight_type", insightsListInsightType)
	}
	if insightsListSignalType != "" {
		query.Set("signal_type", insightsListSignalType)
	}
	if insightsListImpact != "" {
		query.Set("impact", insightsListImpact)
	}
	if insightsListDateFrom != "" {
		query.Set("date_from", insightsListDateFrom)
	}
	if insightsListDateTo != "" {
		query.Set("date_to", insightsListDateTo)
	}
	insightsListSnapshot.apply(query)

	var insights []insightsListItem
	var apiResp *client.APIResponse
	openCursor := ""
	if insightsListSnapshot.all {
		defer func() {
			if openCursor != "" {
				if err := releaseSnapshot(c, "/insights/snapshot", openCursor, query); err != nil && !quiet {
					fmt.Fprintf(cmd.ErrOrStderr(), "Warning: could not release unfinished insights snapshot: %v\n", err)
				}
			}
		}()
	}
	for page := 1; ; page++ {
		resp, err := c.Get(cmd.Context(), "/insights", query)
		if err != nil {
			return fmt.Errorf("requesting insights: %w", err)
		}
		apiResp, err = client.ParseResponse(resp)
		if err != nil {
			printAPIError(f, err)
			return err
		}
		if !insightsListSnapshot.all {
			break
		}
		openCursor = apiResp.Meta.NextCursor
		var pageItems []insightsListItem
		if err := json.Unmarshal(apiResp.Data, &pageItems); err != nil {
			return fmt.Errorf("parsing insights data: %w", err)
		}
		insights = append(insights, pageItems...)
		if openCursor == "" {
			break
		}
		if insightsListSnapshot.maxPages > 0 && page >= insightsListSnapshot.maxPages {
			break
		}
		query.Set("cursor", openCursor)
	}

	if f.IsJSON() {
		raw, _ := json.Marshal(apiResp)
		f.PrintJSON(raw)
		return nil
	}

	if f.IsQuiet() {
		return nil
	}

	if !insightsListSnapshot.all {
		if err := json.Unmarshal(apiResp.Data, &insights); err != nil {
			return fmt.Errorf("parsing insights data: %w", err)
		}
	}

	// CREATED is what --date-from/--date-to and the default sort act on, so it must be visible.
	headers := []string{"ID", "TYPE", "IMPACT", "SIGNAL", "SERVICE", "CREATED"}
	rows := make([][]string, len(insights))
	for i, ins := range insights {
		displayName := "\u2014"
		impact := "\u2014"
		signalType := "\u2014"
		if ins.InsightType != nil {
			displayName = ins.InsightType.DisplayName
			impact = ins.InsightType.Impact
			signalType = ins.InsightType.SignalType
		}
		rows[i] = []string{ins.ID, displayName, impact, signalType, ins.ServiceName, ins.CreatedAt}
	}

	f.PrintTable(headers, rows)

	if apiResp.Meta.NextCursor != "" && !insightsListSnapshot.all {
		fmt.Fprintf(cmd.ErrOrStderr(), "# More results. Continue with --cursor %q and the same filters and sort.\n", apiResp.Meta.NextCursor)
	} else if apiResp.Meta.HasMore && !insightsListSnapshot.all {
		f.PrintPaginationHint(apiResp.Meta.Total, insightsListOffset, insightsListLimit)
	}

	return nil
}

var (
	insightStatuses    = []string{"active", "archived", "muted"}
	insightImpacts     = []string{"Critical", "Important", "Normal", "Low"}
	insightSignalTypes = []string{"trace", "metric", "log", "resource"}
	insightSortFields  = []string{"created_at", "detected_ts", "updated_at", "impact", "signal_type"}
)

func validateInsightsListFilters() error {
	if !csvValuesAllowed(insightsListStatus, insightStatuses...) {
		return usageErrorf("--status must contain only: active, archived, muted")
	}
	if insightsListInsightType != "" {
		types := strings.Split(insightsListInsightType, ",")
		if len(types) > 100 {
			return usageErrorf("--insight-type must contain between 1 and 100 values")
		}
		for _, insightType := range types {
			length := utf8.RuneCountInString(insightType)
			if length < 1 || length > 128 {
				return usageErrorf("each --insight-type value must be between 1 and 128 characters")
			}
		}
	}
	if !csvValuesAllowed(insightsListImpact, insightImpacts...) {
		return usageErrorf("--impact must contain only: Critical, Important, Normal, Low")
	}
	if insightsListSignalType != "" && !slices.Contains(insightSignalTypes, insightsListSignalType) {
		return usageErrorf("--signal-type must be one of: trace, metric, log, resource")
	}
	for flag, value := range map[string]string{"--date-from": insightsListDateFrom, "--date-to": insightsListDateTo} {
		if value != "" {
			if _, err := time.Parse(time.RFC3339, value); err != nil {
				return usageErrorf("%s must be RFC3339", flag)
			}
		}
	}
	if insightsListDateFrom != "" && insightsListDateTo != "" {
		from, _ := time.Parse(time.RFC3339, insightsListDateFrom)
		to, _ := time.Parse(time.RFC3339, insightsListDateTo)
		if from.After(to) {
			return usageErrorf("--date-from must not be after --date-to")
		}
	}
	sortField := insightsListSort
	if strings.HasPrefix(sortField, "+") || strings.HasPrefix(sortField, "-") {
		sortField = sortField[1:]
	}
	if insightsListSort == "" || !csvValuesAllowed(sortField, insightSortFields...) {
		return usageErrorf("--sort must use an optional +/- prefix and one of: created_at, detected_ts, updated_at, impact, signal_type")
	}
	return nil
}

func csvValuesAllowed(value string, allowed ...string) bool {
	if value == "" {
		return true
	}
	for _, item := range strings.Split(value, ",") {
		found := false
		for _, candidate := range allowed {
			if item == candidate {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
