package cmd

import (
	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/tui/board"
)

var timelineCmd = &cobra.Command{
	Use:   "timeline",
	Short: "Show when each ticket was planned, worked on and reviewed, live (read-only)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runApp("timeline", board.NewTimeline)
	},
}

func init() {
	rootCmd.AddCommand(timelineCmd)
}
