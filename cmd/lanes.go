package cmd

import (
	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/tui/board"
)

var lanesCmd = &cobra.Command{
	Use:   "lanes",
	Short: "Show who works on which ticket, live (read-only)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runApp("lanes", board.NewLanes)
	},
}

func init() {
	rootCmd.AddCommand(lanesCmd)
}
