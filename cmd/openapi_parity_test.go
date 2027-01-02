package cmd

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Compared with the document production serves, so a change in Olive fails here and not in front of a user.
const liveOpenAPIDocument = "https://api.ollygarden.cloud/openapi.json"

// knownDifferences lists "command --flag" pairs whose CLI values differ from
// the document on purpose. Each entry needs a one-line reason.
var knownDifferences = map[string]string{}

type openAPIOperation struct {
	Parameters []struct {
		Name   string `json:"name"`
		In     string `json:"in"`
		Schema struct {
			Enum  []string `json:"enum"`
			Items struct {
				Enum []string `json:"enum"`
			} `json:"items"`
		} `json:"schema"`
	} `json:"parameters"`
}

type openAPIDocument struct {
	Paths map[string]struct {
		Get *openAPIOperation `json:"get"`
	} `json:"paths"`
	Components struct {
		Schemas map[string]struct {
			Properties map[string]struct {
				Enum []string `json:"enum"`
			} `json:"properties"`
		} `json:"schemas"`
	} `json:"components"`
}

func (d openAPIDocument) queryEnum(path, param string) []string {
	item, ok := d.Paths[path]
	if !ok || item.Get == nil {
		return nil
	}
	for _, p := range item.Get.Parameters {
		if p.In == "query" && p.Name == param {
			// A parameter that takes several values declares its enum on the items.
			return append(p.Schema.Enum, p.Schema.Items.Enum...)
		}
	}
	return nil
}

func (d openAPIDocument) bodyEnum(schema, property string) []string {
	return d.Components.Schemas[schema].Properties[property].Enum
}

// TestFlagValuesMatchOpenAPI fails when a flag's allowed values differ from
// the enum Olive declares for the same parameter. Parameters the document
// describes only in prose have no enum and are not checked.
func TestFlagValuesMatchOpenAPI(t *testing.T) {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Get(liveOpenAPIDocument)
	require.NoError(t, err, "could not download %s; this is the API being unreachable, not a flag difference", liveOpenAPIDocument)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "%s did not answer 200; this is the API being unhealthy, not a flag difference", liveOpenAPIDocument)
	var doc openAPIDocument
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&doc))

	// --sort takes a field with an optional +/- prefix; Olive lists each prefixed form.
	var insightSorts []string
	for _, field := range insightSortFields {
		insightSorts = append(insightSorts, "+"+field, "-"+field)
	}

	tests := []struct {
		command string
		flag    string
		cli     []string
		olive   []string
	}{
		{"insights list", "--status", insightStatuses, doc.queryEnum("/v1/insights", "status")},
		{"insights list", "--impact", insightImpacts, doc.queryEnum("/v1/insights", "impact")},
		{"insights list", "--signal-type", insightSignalTypes, doc.queryEnum("/v1/insights", "signal_type")},
		{"insights list", "--sort", insightSorts, doc.queryEnum("/v1/insights", "sort")},
		{"insights counts", "--group-by", insightCountGroupBys, doc.queryEnum("/v1/insights/counts", "group_by")},
		{"insights counts", "--status", insightStatuses, doc.queryEnum("/v1/insights/counts", "status")},
		{"insights counts", "--impact", insightImpacts, doc.queryEnum("/v1/insights/counts", "impact")},
		{"insights counts", "--signal-type", insightSignalTypes, doc.queryEnum("/v1/insights/counts", "signal_type")},
		{"insights counts", "--date-field", insightCountsDateFields, doc.queryEnum("/v1/insights/counts", "date_field")},
		{"analytics log-volume", "--period", slices.Collect(maps.Keys(validLogVolumePeriods)), doc.queryEnum("/v1/analytics/log-volume", "period")},
		{"services grouped", "--sort", slices.Collect(maps.Keys(allowedSorts)), doc.queryEnum("/v1/services/grouped", "sort")},
		{"services grouped", "--order", servicesGroupedOrders, doc.queryEnum("/v1/services/grouped", "order")},
		{"rose executions findings", "--status", roseFindingStatuses, doc.queryEnum("/v1/rose/codebase/findings", "status")},
		{"rose executions findings", "--dismissed", roseDismissedFilters, doc.queryEnum("/v1/rose/codebase/findings", "dismissed")},
		{"rose findings list", "--dismissed", roseDismissedFilters, doc.queryEnum("/v1/rose/findings", "dismissed")},
		{"rose executions instrument", "--type", roseInstrumentationTypes, doc.bodyEnum("models.RoseInstrumentationExecutionRequest", "type")},
		{"webhooks create", "--min-severity", slices.Collect(maps.Keys(validSeverities)), doc.bodyEnum("models.CreateWebhookRequest", "min_severity")},
		{"webhooks update", "--min-severity", slices.Collect(maps.Keys(validSeverities)), doc.bodyEnum("models.UpdateWebhookRequest", "min_severity")},
	}

	for _, tt := range tests {
		name := tt.command + " " + tt.flag
		t.Run(name, func(t *testing.T) {
			require.NotEmpty(t, tt.olive, "%s: the document declares no enum for this parameter; remove it from this test", name)

			onlyCLI, onlyOlive := difference(tt.cli, tt.olive), difference(tt.olive, tt.cli)
			differs := len(onlyCLI) > 0 || len(onlyOlive) > 0

			reason, excluded := knownDifferences[name]
			if excluded {
				require.True(t, differs, "%s is in knownDifferences (%s) but now matches; remove the entry", name, reason)
				return
			}
			require.False(t, differs, "%s: CLI accepts values olive does not: %v; olive accepts values the CLI does not: %v", name, onlyCLI, onlyOlive)
		})
	}
}

// difference returns the values in a that are not in b.
func difference(a, b []string) []string {
	var out []string
	for _, v := range a {
		if !slices.Contains(b, v) {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return out
}
