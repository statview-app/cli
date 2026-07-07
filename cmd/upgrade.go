package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/statview/cli/internal/selfupdate"
)

var (
	upgradeCheck bool
	upgradeForce bool
)

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Update the CLI to the latest release",
	Long: "Download the latest released binary for your platform and replace the\n" +
		"currently running executable in place.\n\n" +
		"If statview lives in a directory owned by root (e.g. /usr/local/bin),\n" +
		"re-run this command with sudo.",
	Example: "  statview upgrade\n  statview upgrade --check",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		ctx := cmd.Context()

		rel, err := selfupdate.LatestRelease(ctx)
		if err != nil {
			return err
		}

		upToDate := rel.TagName == version

		fmt.Fprintf(out, "Current version: %s\n", version)
		fmt.Fprintf(out, "Latest version:  %s\n", rel.TagName)

		if upgradeCheck {
			if upToDate {
				fmt.Fprintln(out, "✅ Already up to date")
			} else {
				fmt.Fprintln(out, "A new version is available. Run `statview upgrade` to install it.")
			}
			return nil
		}

		if upToDate && !upgradeForce {
			fmt.Fprintln(out, "✅ Already up to date")
			return nil
		}

		fmt.Fprintf(out, "Downloading %s (%s)...\n", selfupdate.AssetName(), rel.TagName)
		if err := selfupdate.Apply(ctx, selfupdate.DownloadURL(rel.TagName)); err != nil {
			return err
		}

		fmt.Fprintf(out, "✅ Upgraded to %s\n", rel.TagName)
		return nil
	},
}

func init() {
	upgradeCmd.Flags().BoolVar(&upgradeCheck, "check", false, "only check whether a newer version is available")
	upgradeCmd.Flags().BoolVar(&upgradeForce, "force", false, "re-install even if already on the latest version")

	rootCmd.AddCommand(upgradeCmd)
}
