package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

var monitorCmd = &cobra.Command{
	Use:    "monitor",
	Hidden: true,
	// Old arguments and flags must reach RunE, not fail as usage errors.
	DisableFlagParsing: true,
	RunE: func(*cobra.Command, []string) error {
		return errors.New("tkt monitor is gone, use tkt board, tkt lanes or tkt timeline")
	},
}

func init() {
	rootCmd.AddCommand(monitorCmd)
}
