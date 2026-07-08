package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/statview/cli/internal/config"
	"github.com/statview/cli/internal/statview"
)

var incidentsCmd = &cobra.Command{
	Use:   "incidents",
	Short: "Raise and assign incidents",
}

var (
	incidentTitle    string
	incidentBody     string
	incidentSeverity string
	incidentAssignee string
)

var incidentsOpenCmd = &cobra.Command{
	Use:   "open",
	Short: "Open a manual incident on the project",
	Long: "Open a manual incident on your Statview project, optionally assigning\n" +
		"it to a team member in the same call.\n\n" +
		"Authenticated with your personal API token (STATVIEW_API_TOKEN). See\n" +
		"`statview --help` for the expected variables.",
	Example: `  statview incidents open --title "Queue backed up" --severity high --assign oncall@example.com`,
	RunE: func(cmd *cobra.Command, args []string) error {
		severity := strings.TrimSpace(incidentSeverity)
		if !statview.ValidSeverity(severity) {
			return fmt.Errorf("invalid --severity %q: must be one of %s",
				severity, strings.Join(statview.AllSeverities(), ", "))
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		client := statview.NewClient(cfg)
		result, err := client.OpenIncident(statview.IncidentPayload{
			Title:    incidentTitle,
			Body:     incidentBody,
			Severity: severity,
			Assignee: strings.TrimSpace(incidentAssignee),
		})
		if err != nil {
			return err
		}

		msg := fmt.Sprintf("🚨 Incident #%d opened (%s)", result.ID, result.Severity)
		if result.AssignedTo != "" {
			msg += fmt.Sprintf(", assigned to %s", result.AssignedTo)
		}
		fmt.Fprintln(cmd.OutOrStdout(), msg)
		return nil
	},
}

var incidentUnassign bool

var incidentsAssignCmd = &cobra.Command{
	Use:   "assign <incident-id>",
	Short: "Assign an incident to a team member (or clear its assignment)",
	Long: "Assign an existing incident to a team member by email or exact name,\n" +
		"or pass --unassign to clear the assignment.\n\n" +
		"Authenticated with your personal API token (STATVIEW_API_TOKEN).",
	Example: "  statview incidents assign 42 --to oncall@example.com\n" +
		"  statview incidents assign 42 --unassign",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var incidentID int
		if _, err := fmt.Sscanf(args[0], "%d", &incidentID); err != nil || incidentID <= 0 {
			return fmt.Errorf("invalid incident id %q: expected a positive number", args[0])
		}

		assignee := strings.TrimSpace(incidentAssignee)
		if !incidentUnassign && assignee == "" {
			return fmt.Errorf("provide --to <email-or-name> or --unassign")
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		client := statview.NewClient(cfg)
		result, err := client.AssignIncident(incidentID, assignee, incidentUnassign)
		if err != nil {
			return err
		}

		if incidentUnassign {
			fmt.Fprintf(cmd.OutOrStdout(), "✅ Incident #%d unassigned\n", result.ID)
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "✅ Incident #%d assigned to %s\n", result.ID, result.AssignedTo)
		}
		return nil
	},
}

func init() {
	incidentsOpenCmd.Flags().StringVar(&incidentTitle, "title", "", "incident title (required)")
	incidentsOpenCmd.Flags().StringVar(&incidentBody, "body", "", "incident body / description")
	incidentsOpenCmd.Flags().StringVar(&incidentSeverity, "severity", "medium",
		"severity: "+strings.Join(statview.AllSeverities(), ", "))
	incidentsOpenCmd.Flags().StringVar(&incidentAssignee, "assign", "", "assign to a team member by email or exact name")

	_ = incidentsOpenCmd.MarkFlagRequired("title")

	incidentsAssignCmd.Flags().StringVar(&incidentAssignee, "to", "", "team member to assign to, by email or exact name")
	incidentsAssignCmd.Flags().BoolVar(&incidentUnassign, "unassign", false, "clear the incident assignment")

	incidentsCmd.AddCommand(incidentsOpenCmd)
	incidentsCmd.AddCommand(incidentsAssignCmd)
}
