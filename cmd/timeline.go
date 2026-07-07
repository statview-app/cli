package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/statview/cli/internal/config"
	"github.com/statview/cli/internal/statview"
)

var timelineCmd = &cobra.Command{
	Use:   "timeline",
	Short: "Work with the project timeline",
}

var (
	postTitle string
	postBody  string
	postType  string
	postIcon  string
)

var timelinePostCmd = &cobra.Command{
	Use:   "post",
	Short: "Post an event to the project timeline",
	Long: "Post an event to your Statview project timeline.\n\n" +
		"Credentials are read from a .env file in the current directory (or the\n" +
		"environment). See `statview --help` for the expected variables.",
	Example: `  statview timeline post --title "Deploy" --body "v1.2 is live" --type success`,
	RunE: func(cmd *cobra.Command, args []string) error {
		postType = strings.TrimSpace(postType)
		ptype, ok := statview.ParsePostType(postType)
		if !ok {
			return fmt.Errorf("invalid --type %q: must be one of %s",
				postType, strings.Join(statview.AllTypes(), ", "))
		}

		icon := strings.TrimSpace(postIcon)
		if icon == "" {
			icon = ptype.Icon()
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}

		client := statview.NewClient(cfg)
		if err := client.PostTimeline(statview.TimelinePayload{
			Title: postTitle,
			Body:  postBody,
			Type:  ptype,
			Icon:  icon,
		}); err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), "✅ Timeline event posted")
		return nil
	},
}

func init() {
	timelinePostCmd.Flags().StringVar(&postTitle, "title", "", "event title (required)")
	timelinePostCmd.Flags().StringVar(&postBody, "body", "", "event body / description (required)")
	timelinePostCmd.Flags().StringVar(&postType, "type", string(statview.PostTypeDefault),
		"event type: "+strings.Join(statview.AllTypes(), ", "))
	timelinePostCmd.Flags().StringVar(&postIcon, "icon", "", "override the emoji icon (defaults to the type's icon)")

	_ = timelinePostCmd.MarkFlagRequired("title")
	_ = timelinePostCmd.MarkFlagRequired("body")

	timelineCmd.AddCommand(timelinePostCmd)
}
