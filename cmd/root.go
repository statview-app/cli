// Package cmd wires up the statview CLI commands.
package cmd

import (
	"github.com/spf13/cobra"
)

// version is the CLI version, injected at build time via ldflags
// (see the Makefile). It defaults to "dev" for local builds.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "statview",
	Short: "Statview CLI — interact with your Statview project from the terminal",
	Long: "statview is a small command line tool to interact with the Statview API.\n\n" +
		"It reads credentials from a .env file in the current directory (or the\n" +
		"environment): set STATVIEW_DSN, or STATVIEW_PROJECT_ID and STATVIEW_API_KEY.",
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command and returns any error to main.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(timelineCmd)
	rootCmd.AddCommand(incidentsCmd)
}
