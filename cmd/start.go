package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/session"
	"github.com/zalshy/tkt/internal/state"
	"github.com/zalshy/tkt/internal/ticket"
)

var startCmd = &cobra.Command{
	Use:   "start <id>",
	Short: "Open a ticket for an agent and print its prompt",
	Args:  cobra.ExactArgs(1),
	RunE:  runStart,
}

func init() {
	rootCmd.AddCommand(startCmd)
}

func runStart(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}
	// The agent may run in another folder.
	root, err = filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("start: open db: %w", err)
	}
	defer database.Close()

	sess, err := resolveSession(root, database)
	if err != nil {
		if errors.Is(err, session.ErrNoSession) {
			return errors.New(msgNoSession)
		}
		if errors.Is(err, session.ErrExpiredSession) {
			return errors.New(msgExpiredSession)
		}
		return fmt.Errorf("start: load session: %w", err)
	}
	if err := requireArchitect(sess, "start"); err != nil {
		return err
	}

	t, err := ticket.GetByID(args[0], database)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	status, err := state.Start(t.ID, sess, database)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}

	warnUnresolved(cmd.ErrOrStderr(), t.ID, database)
	overlaps, err := ticket.FileOverlaps(t, database)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	if len(overlaps) > 0 {
		fmt.Fprintf(cmd.ErrOrStderr(), "Warning: #%d shares files with %s\n", t.ID, strings.Join(overlaps, ", "))
	}

	fmt.Fprint(cmd.OutOrStdout(), prompt(root, t.ID, status))
	return nil
}

// prompt is the three lines an agent needs to work on the ticket.
func prompt(root string, id int64, status models.Status) string {
	// Single quotes keep any path one shell word.
	tkt := fmt.Sprintf("tkt --dir '%s' --session impl-%d", strings.ReplaceAll(root, "'", `'\''`), id)
	verb := "implement"
	last := fmt.Sprintf(`The ticket is the plan; if it does not match the code, stop and ask. At milestones run: %[1]s comment %[2]d "<one line>". When done: %[1]s advance %[2]d --note "<what you did>"`, tkt, id)
	if status == models.StatusPlanning {
		verb = "plan"
		last = fmt.Sprintf("Write no code. Submit your plan with: %s plan %d --file <plan file>, then stop.", tkt, id)
	}
	return fmt.Sprintf("You %s ticket #%d of a tkt project. Read it once, with the project's rules:\n%s brief %d\n%s\n",
		verb, id, tkt, id, last)
}
