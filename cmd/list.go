package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/output"
	"github.com/zalshy/tkt/internal/ticket"
)

var (
	listStatus   string
	listLimit    int
	listAll      bool
	listVerified bool
	listArchived bool
	listSort     string
	listReady    bool
	listJSON     bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tickets",
	Args:  cobra.NoArgs,
	RunE:  runList,
}

func init() {
	listCmd.Flags().StringVar(&listStatus, "status", "", "filter by status (TODO, PLANNING, IN_PROGRESS, DONE, VERIFIED, CANCELED, ARCHIVED)")
	listCmd.Flags().IntVar(&listLimit, "limit", 10, "maximum number of tickets to show")
	listCmd.Flags().BoolVar(&listAll, "all", false, "show every ticket, including VERIFIED, ARCHIVED, CANCELED and soft-deleted")
	listCmd.Flags().BoolVar(&listVerified, "verified", false, "include VERIFIED tickets")
	listCmd.Flags().BoolVar(&listArchived, "archived", false, "include ARCHIVED tickets")
	listCmd.Flags().StringVar(&listSort, "sort", "updated", "sort order: updated or id")
	listCmd.Flags().BoolVar(&listReady, "ready", false, "show only tickets with no unresolved dependencies")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output machine-readable JSON")
	rootCmd.AddCommand(listCmd)
}

var validStatuses = map[string]bool{
	"TODO": true, "PLANNING": true, "IN_PROGRESS": true,
	"DONE": true, "VERIFIED": true, "CANCELED": true, "ARCHIVED": true,
}

func runList(cmd *cobra.Command, args []string) error {
	// Validate flags before touching the DB.
	if listStatus != "" && !validStatuses[listStatus] {
		return fmt.Errorf("invalid --status %q: must be one of TODO, PLANNING, IN_PROGRESS, DONE, VERIFIED, CANCELED, ARCHIVED", listStatus)
	}
	if listSort != "updated" && listSort != "id" {
		return fmt.Errorf("invalid --sort %q: must be 'updated' or 'id'", listSort)
	}

	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("list: open db: %w", err)
	}
	defer database.Close()

	opts := ticket.ListOptions{
		Limit:           listLimit,
		All:             listAll,
		IncludeVerified: listAll || listVerified,
		IncludeArchived: listAll || listArchived,
		ExcludeCanceled: !listAll && listStatus == "",
		Sort:            listSort,
		Ready:           listReady,
	}
	if listStatus != "" {
		s := models.Status(listStatus)
		opts.Status = &s
		opts.IncludeVerified = s == models.StatusVerified
		opts.IncludeArchived = s == models.StatusArchived
	}

	result, err := ticket.List(opts, database)
	if err != nil {
		return fmt.Errorf("list: %w", err)
	}

	if listJSON {
		payload := map[string]any{
			"tickets": output.TicketsJSON(result.Tickets),
			"pagination": map[string]any{
				"limit":    listLimit,
				"all":      listAll,
				"has_more": result.HasMore,
			},
			"filters": map[string]any{
				"status":   listStatus,
				"verified": opts.IncludeVerified,
				"archived": opts.IncludeArchived,
				"ready":    listReady,
				"sort":     listSort,
			},
		}
		return output.WriteJSON(cmd.OutOrStdout(), payload)
	}

	if len(result.Tickets) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "(no tickets) — Run: tkt new \"<title>\" to create one.")
		return nil
	}

	out := cmd.OutOrStdout()
	fmt.Fprint(out, output.RenderList(result.Tickets, result.HasMore, 0))
	fmt.Fprintln(out)

	if listStatus != "" && !result.HasMore {
		fmt.Fprintf(out, "\n%d %s in %s.\n", len(result.Tickets), output.Plural(len(result.Tickets), "ticket", "tickets"), listStatus)
	}

	return nil
}
