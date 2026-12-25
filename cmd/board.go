package cmd

import (
	"database/sql"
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
	return runApp("board", board.New)
}

// runApp opens the project and runs the app that newModel makes of it.
func runApp(name string, newModel func(*sql.DB, *config.ProjectConfig) board.Model) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}
	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("%s: open db: %w", name, err)
	}
	defer database.Close()
	cfg, err := config.LoadProject(root)
	if err != nil {
		return fmt.Errorf("%s: load config: %w", name, err)
	}
	if _, err := tea.NewProgram(newModel(database, cfg), tea.WithAltScreen()).Run(); err != nil {
		return fmt.Errorf("%s: tui: %w", name, err)
	}
	return nil
}
