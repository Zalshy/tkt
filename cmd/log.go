package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/output"
	"github.com/zalshy/tkt/internal/session"
	"github.com/zalshy/tkt/internal/ticket"
	"github.com/zalshy/tkt/internal/usage"
)

var (
	logTokens   int
	logTools    int
	logDuration int
	logAgent    string
	logLabel    string
	logModel    string
	logTurns    int
	logInput    int
	logOutput   int
	logFor      string
)

var logCmd = &cobra.Command{
	Use:   "log <ticket-id[,id...]> [--tokens N] [--input N] [--output N] [--turns N] [--model name] [--for role] [--tools N] [--duration N] [--agent role] [--label text]",
	Short: "Record token/tool/duration usage against a ticket",
	Args:  cobra.ExactArgs(1),
	RunE:  runLog,
}

func init() {
	logCmd.Flags().IntVar(&logTokens, "tokens", 0, "total tokens used (required without --input or --output)")
	logCmd.Flags().IntVar(&logTools, "tools", 0, "number of tool calls (optional)")
	logCmd.Flags().IntVar(&logDuration, "duration", 0, "duration in seconds (optional)")
	logCmd.Flags().StringVar(&logAgent, "agent", "", "agent role (optional)")
	logCmd.Flags().StringVar(&logLabel, "label", "", "free annotation (optional)")
	logCmd.Flags().StringVar(&logModel, "model", "", "model that did the work (optional)")
	logCmd.Flags().IntVar(&logTurns, "turns", 0, "number of turns (optional)")
	logCmd.Flags().IntVar(&logInput, "input", 0, "input tokens of all turns, cached ones included (optional)")
	logCmd.Flags().IntVar(&logOutput, "output", 0, "output tokens of all turns (optional)")
	logCmd.Flags().StringVar(&logFor, "for", "implementer", "whose work it was: implementer or architect")
	rootCmd.AddCommand(logCmd)
}

func runLog(cmd *cobra.Command, args []string) error {
	entry, err := logEntry(cmd)
	if err != nil {
		return err
	}

	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("log: open db: %w", err)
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
		return fmt.Errorf("log: load session: %w", err)
	}

	// Split comma-separated IDs.
	rawIDs, err := parseIDs(args[0])
	if err != nil {
		return fmt.Errorf("log: %w", err)
	}
	var errs []string
	out := cmd.OutOrStdout()

	for _, rawID := range rawIDs {

		t, err := ticket.GetByID(rawID, database)
		if err != nil {
			errs = append(errs, idError(rawID, err))
			continue
		}

		entry.TicketID, entry.SessionName = t.ID, sess.Name
		if err := usage.Append(context.Background(), entry, database); err != nil {
			errs = append(errs, fmt.Sprintf("#%d: %v", t.ID, err))
			continue
		}

		// Build output line with thousands separators.
		parts := []string{output.FormatIntComma(entry.Tokens) + " " + output.Plural(int(entry.Tokens), "token", "tokens")}
		if logTools > 0 {
			parts = append(parts, output.FormatIntComma(logTools)+" "+output.Plural(int(logTools), "tool", "tools"))
		}
		if logDuration > 0 {
			parts = append(parts, fmt.Sprintf("%ds", logDuration))
		}
		detail := strings.Join(parts, ", ")

		line := fmt.Sprintf("#%d  logged %s", t.ID, detail)
		if logAgent != "" {
			line += " — " + logAgent
		}
		fmt.Fprintln(out, line)
	}

	if len(errs) > 0 {
		return fmt.Errorf("log: %d %s:\n  %s", len(errs), output.Plural(len(errs), "error", "errors"), strings.Join(errs, "\n  "))
	}
	return nil
}

// logEntry checks the flags and builds the entry they describe.
func logEntry(cmd *cobra.Command) (models.UsageEntry, error) {
	e := models.UsageEntry{
		Tokens: logTokens, Tools: logTools, DurationMs: logDuration * 1000,
		Agent: logAgent, Label: logLabel, Model: logModel, DoneFor: logFor,
	}
	for _, f := range []struct {
		name  string
		value int
		dest  **int
	}{{"turns", logTurns, &e.Turns}, {"input", logInput, &e.Input}, {"output", logOutput, &e.Output}} {
		if !cmd.Flags().Changed(f.name) {
			continue
		}
		if f.value < 0 {
			return e, fmt.Errorf("--%s must not be negative", f.name)
		}
		*f.dest = &f.value
	}
	if logFor != "implementer" && logFor != "architect" {
		return e, fmt.Errorf("invalid --for %q: must be implementer or architect", logFor)
	}
	switch {
	case !cmd.Flags().Changed("tokens"):
		e.Tokens = 0
		if e.Input != nil {
			e.Tokens = *e.Input
		}
		if e.Output != nil {
			e.Tokens += *e.Output
		}
	case e.Input != nil && e.Output != nil && logTokens != *e.Input+*e.Output:
		return e, fmt.Errorf("--tokens %d is not the sum of --input and --output (%d)", logTokens, *e.Input+*e.Output)
	}
	if e.Tokens <= 0 {
		return e, fmt.Errorf("the token total must be > 0: give --tokens, --input or --output")
	}
	return e, nil
}
