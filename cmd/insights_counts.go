package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"github.com/ollygarden/ollygarden-cli/internal/client"
	"github.com/ollygarden/ollygarden-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	insightsCountsGroupBy     string
	insightsCountsServiceID   string
	insightsCountsStatus      string
	insightsCountsInsightType string
	insightsCountsSignalType  string
	insightsCountsImpact      string
	insightsCountsDateFrom    string
	insightsCountsDateTo      string
	insightsCountsDateField   string
)

type insightsCountGroup struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

var insightCountGroupBys = []string{"insight_type", "impact", "signal_type"}
var insightCountsDateFields = []string{"created_at", "detected_ts"}

var countsGroupByHeader = map[string]string{
	"insight_type": "TYPE",
	"impact":       "IMPACT",
	"signal_type":  "SIGNAL",
}

var insightsCountsCmd = &cobra.Command{
	Use:   "counts",
	Short: "Count insights grouped by type, impact, or signal type",
	Args:  cobra.NoArgs,
	RunE:  runInsightsCounts,
}

func init() {
	insightsCmd.AddCommand(insightsCountsCmd)
	insightsCountsCmd.Flags().StringVar(&insightsCountsGroupBy, "group-by", "", "Group counts by this field (required: insight_type, impact, signal_type)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsServiceID, "service-id", "", "Filter by service ID (UUID)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsStatus, "status", "", "Filter by status (comma-separated: active, archived, muted; defaults to active only when omitted)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsInsightType, "insight-type", "", "Filter by exact insight type names (comma-separated, 1-100 values, each 1-128 characters)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsSignalType, "signal-type", "", "Filter by signal type (trace, metric, log, resource). Each names where the finding lives in the OTLP model, not which signal carried the evidence: a resource-attribute finding is always \"resource\", even if what it describes is a metric.")
	insightsCountsCmd.Flags().StringVar(&insightsCountsImpact, "impact", "", "Filter by impact (comma-separated: Critical, Important, Normal, Low)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsDateFrom, "date-from", "", "Filter on or after this date (RFC3339)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsDateTo, "date-to", "", "Filter on or before this date (RFC3339)")
	insightsCountsCmd.Flags().StringVar(&insightsCountsDateField, "date-field", "", "Apply date bounds to created_at (default) or detected_ts")
}

func insightsCountsFilters() insightsFilterFlags {
	return insightsFilterFlags{
		serviceID:   insightsCountsServiceID,
		status:      insightsCountsStatus,
		insightType: insightsCountsInsightType,
		signalType:  insightsCountsSignalType,
		impact:      insightsCountsImpact,
		dateFrom:    insightsCountsDateFrom,
		dateTo:      insightsCountsDateTo,
	}
}

func runInsightsCounts(cmd *cobra.Command, args []string) error {
	header, ok := countsGroupByHeader[insightsCountsGroupBy]
	if !ok {
		return usageErrorf("--group-by is required and must be one of: insight_type, impact, signal_type")
	}
	filters := insightsCountsFilters()
	if filters.serviceID != "" && !roseUUIDPattern.MatchString(filters.serviceID) {
		return usageErrorf("--service-id must be a UUID")
	}
	if err := filters.validate(); err != nil {
		return err
	}

	query := url.Values{}
	query.Set("group_by", insightsCountsGroupBy)
	filters.applyQuery(query)
	if cmd.Flags().Changed("date-field") {
		if !slices.Contains(insightCountsDateFields, insightsCountsDateField) {
			return usageErrorf("--date-field must be one of: created_at, detected_ts")
		}
		query.Set("date_field", insightsCountsDateField)
	}

	c := NewClient()
	f := output.New(cmd.OutOrStdout(), cmd.ErrOrStderr(), jsonMode, quiet)

	resp, err := c.Get(cmd.Context(), "/insights/counts", query)
	if err != nil {
		return fmt.Errorf("requesting insight counts: %w", err)
	}

	apiResp, err := client.ParseResponse(resp)
	if err != nil {
		printAPIError(f, err)
		return err
	}

	if f.IsJSON() {
		f.PrintJSON(apiResp.Raw)
		return nil
	}

	if f.IsQuiet() {
		return nil
	}

	var groups []insightsCountGroup
	if err := json.Unmarshal(apiResp.Data, &groups); err != nil {
		return fmt.Errorf("parsing insight counts data: %w", err)
	}

	rows := make([][]string, len(groups))
	for i, g := range groups {
		rows[i] = []string{g.Key, strconv.Itoa(g.Count)}
	}
	f.PrintTable([]string{header, "COUNT"}, rows)

	if apiResp.Meta.Capped {
		fmt.Fprintln(cmd.ErrOrStderr(), "# Warning: group cap reached. Additional groups were omitted.")
	}

	return nil
}
