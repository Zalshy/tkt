package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/config"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/tui/board"
)

var boardCmd = &cobra.Command{
	Use:   "board",
	Short: "Show the live board of architects and tickets (read-only)",
	Args:  cobra.NoArgs,
	RunE:  runBoard,
}

func init() {
	rootCmd.AddCommand(boardCmd)
}

func runBoard(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}
	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("board: open db: %w", err)
	}
	defer database.Close()
	cfg, err := config.LoadProject(root)
	if err != nil {
		return fmt.Errorf("board: load config: %w", err)
	}
	if _, err := tea.NewProgram(board.New(database, cfg), tea.WithAltScreen()).Run(); err != nil {
		return fmt.Errorf("board: tui: %w", err)
	}
	return nil
}
