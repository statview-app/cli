package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/statview/cli/internal/config"
	"github.com/statview/cli/internal/statview"
)

var metricsCmd = &cobra.Command{
	Use:   "metrics",
	Short: "Push custom metrics to a project",
}

var (
	metricCode  string
	metricValue float64
	metricType  string
	metricLabel string
	metricUnit  string
	metricAt    string
	metricsJSON string
)

var metricsPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push one or more numeric metrics to your project",
	Long: "Push custom numeric metrics into your Statview project. They flow into\n" +
		"the same dashboards, history and alert rules as scraped metrics.\n\n" +
		"Authentication uses a personal API token (STATVIEW_API_TOKEN), generated\n" +
		"from Profile → API tokens in Statview — not the project setup key.\n\n" +
		"Push a single metric with flags, or many at once from a JSON file (or\n" +
		"stdin) shaped like {\"metrics\": [{\"code\": ..., \"value\": ...}]}.",
	Example: "  statview metrics push --code orders.today --value 1280 --type gauge --label \"Orders today\"\n" +
		"  statview metrics push --code queue.depth --value 42 --unit ms\n" +
		"  statview metrics push --json metrics.json\n" +
		"  cat metrics.json | statview metrics push --json -",
	RunE: func(cmd *cobra.Command, args []string) error {
		metrics, err := collectMetrics(cmd)
		if err != nil {
			return err
		}
		if len(metrics) == 0 {
			return fmt.Errorf("no metrics to push: provide --code and --value, or --json")
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		recorded, err := statview.NewClient(cfg).PushMetrics(metrics)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "✅ Pushed %d metric(s)\n", recorded)
		return nil
	},
}

// collectMetrics builds the metric list from either the JSON source or the
// single-metric flags, validating as it goes.
func collectMetrics(cmd *cobra.Command) ([]statview.Metric, error) {
	if metricsJSON != "" {
		return readMetricsJSON(cmd, metricsJSON)
	}

	if metricCode == "" {
		return nil, nil
	}

	metricType = strings.TrimSpace(metricType)
	if err := validateType(metricType); err != nil {
		return nil, err
	}

	return []statview.Metric{{
		Code:       metricCode,
		Value:      metricValue,
		Type:       metricType,
		Label:      metricLabel,
		Unit:       metricUnit,
		RecordedAt: strings.TrimSpace(metricAt),
	}}, nil
}

// readMetricsJSON reads a {"metrics": [...]} document from a file, or from
// stdin when source is "-".
func readMetricsJSON(cmd *cobra.Command, source string) ([]statview.Metric, error) {
	var raw []byte
	var err error

	if source == "-" {
		raw, err = io.ReadAll(cmd.InOrStdin())
	} else {
		raw, err = os.ReadFile(source)
	}
	if err != nil {
		return nil, fmt.Errorf("reading metrics JSON: %w", err)
	}

	var payload struct {
		Metrics []statview.Metric `json:"metrics"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("parsing metrics JSON: %w", err)
	}

	for i, m := range payload.Metrics {
		if m.Code == "" {
			return nil, fmt.Errorf("metric #%d is missing a code", i+1)
		}
		if err := validateType(strings.TrimSpace(m.Type)); err != nil {
			return nil, fmt.Errorf("metric %q: %w", m.Code, err)
		}
	}

	return payload.Metrics, nil
}

// validateType allows an empty type (the server defaults it to "stat") or one
// of the accepted values.
func validateType(t string) error {
	switch t {
	case "", "stat", "gauge":
		return nil
	default:
		return fmt.Errorf("invalid type %q: must be \"stat\" or \"gauge\"", t)
	}
}

func init() {
	f := metricsPushCmd.Flags()
	f.StringVar(&metricCode, "code", "", "metric code, e.g. orders.today")
	f.Float64Var(&metricValue, "value", 0, "numeric value")
	f.StringVar(&metricType, "type", "", "metric type: stat or gauge (default stat)")
	f.StringVar(&metricLabel, "label", "", "human-readable label")
	f.StringVar(&metricUnit, "unit", "", "unit suffix, e.g. ms or %")
	f.StringVar(&metricAt, "at", "", "recorded-at timestamp (RFC3339); defaults to now")
	f.StringVar(&metricsJSON, "json", "", "read a {\"metrics\": [...]} document from a file, or - for stdin")

	// --json is a distinct mode; the single-metric flags cannot be mixed with it.
	metricsPushCmd.MarkFlagsMutuallyExclusive("json", "code")
	// A single metric needs both a code and a value.
	metricsPushCmd.MarkFlagsRequiredTogether("code", "value")

	metricsCmd.AddCommand(metricsPushCmd)
	rootCmd.AddCommand(metricsCmd)
}
