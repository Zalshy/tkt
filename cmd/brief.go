package cmd

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	internalctx "github.com/zalshy/tkt/internal/context"
	"github.com/zalshy/tkt/internal/db"
	ilog "github.com/zalshy/tkt/internal/log"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/ticket"
)

var briefCmd = &cobra.Command{
	Use:   "brief <id>",
	Short: "Print all an agent has to read for a ticket",
	Args:  cobra.ExactArgs(1),
	RunE:  runBrief,
}

func init() {
	rootCmd.AddCommand(briefCmd)
}

func runBrief(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("brief: open db: %w", err)
	}
	defer database.Close()

	t, err := ticket.GetByID(args[0], database)
	if err != nil {
		if errors.Is(err, ticket.ErrNotFound) {
			return fmt.Errorf("ticket %s not found", args[0])
		}
		return fmt.Errorf("brief: get ticket: %w", err)
	}
	entries, err := ilog.GetAll(context.Background(), strconv.FormatInt(t.ID, 10), database)
	if err != nil {
		return fmt.Errorf("brief: get log: %w", err)
	}
	rules, err := internalctx.ReadAll(database)
	if err != nil {
		return fmt.Errorf("brief: %w", err)
	}

	fmt.Fprint(cmd.OutOrStdout(), brief(t, entries, rules))
	return nil
}

func brief(t *models.Ticket, entries []models.LogEntry, rules []models.Context) string {
	var plan, approved, approval string
	var comments []string
	for _, e := range entries {
		switch {
		case e.Kind == "plan":
			plan = e.Body
		case e.Kind == "message":
			// What "tkt edit" logs is not a comment.
			switch e.Body {
			case "edited: title", "edited: description", "edited: title, description":
			default:
				comments = append(comments, e.SessionName+": "+e.Body)
			}
		case e.Kind == "transition" && *e.FromState == models.StatusPlanning && *e.ToState == models.StatusInProgress:
			approved = plan
			approval = e.SessionName + ", approved: " + e.Body
		case e.Kind == "transition" && *e.FromState == models.StatusDone && *e.ToState == models.StatusInProgress:
			comments = append(comments, e.SessionName+", sent back: "+e.Body)
		}
	}

	parts := []string{fmt.Sprintf("# Ticket #%d: %s", t.ID, t.Title)}
	add := func(heading, text string) {
		if text != "" {
			parts = append(parts, heading, text)
		}
	}
	if t.Description != "" {
		parts = append(parts, t.Description)
	}
	if t.Status == models.StatusPlanning {
		add("## Plan, not approved yet", plan)
	} else {
		if approved != "" {
			add("## Plan", approved+"\n\n"+approval)
		}
	}
	add("## Comments", strings.Join(comments, "\n\n"))

	var texts []string
	for _, c := range rules {
		if c.Audience != models.AudienceArchitect {
			texts = append(texts, "## "+c.Title+"\n\n"+c.Body)
		}
	}
	add("# Project rules", strings.Join(texts, "\n\n"))
	return strings.Join(parts, "\n\n") + "\n"
}
