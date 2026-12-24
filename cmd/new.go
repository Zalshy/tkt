package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/session"
	"github.com/zalshy/tkt/internal/ticket"
)

var newDescription string
var newDescriptionFile string
var newDescriptionStdin bool
var newAfter string
var newTier string
var newMainType string
var newAttention int

var newCmd = &cobra.Command{
	Use:   "new \"<title>\"",
	Short: "Create a new ticket",
	Args:  cobra.ExactArgs(1),
	RunE:  runNew,
}

func init() {
	newCmd.Flags().StringVar(&newDescription, "description", "", "ticket description")
	newCmd.Flags().StringVar(&newDescriptionFile, "description-file", "", "read ticket description from file")
	newCmd.Flags().BoolVar(&newDescriptionStdin, "description-stdin", false, "read ticket description from stdin")
	newCmd.Flags().StringVar(&newAfter, "after", "", "comma-separated dependency ticket IDs (e.g. 5,7); all must exist")
	newCmd.Flags().StringVar(&newTier, "tier", "standard", "ticket tier (critical, standard, low)")
	newCmd.Flags().StringVar(&newMainType, "type", "", "ticket type label (e.g. feature, bugfix, refactor)")
	newCmd.Flags().IntVar(&newAttention, "attention", 0, "attention level 0-99 (0 = unset)")
	rootCmd.AddCommand(newCmd)
}

func runNew(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("new: open db: %w", err)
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
		return fmt.Errorf("new: load session: %w", err)
	}

	description, _, err := readTextInput(cmd, textInputOptions{
		Prefix:         "new",
		FieldName:      "description",
		InlineFlagName: "description",
		InlineValue:    newDescription,
		StdinFlagName:  "description-stdin",
		UseStdin:       newDescriptionStdin,
		FileFlagName:   "description-file",
		FilePath:       newDescriptionFile,
	})
	if err != nil {
		return err
	}

	var depIDs []int64
	if newAfter != "" {
		parts, err := parseIDs(newAfter)
		if err != nil {
			return fmt.Errorf("new: --after: %w", err)
		}
		for _, raw := range parts {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return fmt.Errorf("new: --after: %q is not a valid ticket ID. Use comma-separated integers (e.g. --after 5,7)", raw)
			}
			depIDs = append(depIDs, n)
		}
		// Looked up before the ticket exists, so a wrong number creates nothing.
		for _, raw := range parts {
			if _, err := ticket.GetByID(raw, database); err != nil {
				return fmt.Errorf("new: --after: %w", err)
			}
		}
	}

	t, err := ticket.Create(args[0], description, newTier, sess, database, newMainType, newAttention)
	if err != nil {
		return fmt.Errorf("new: create: %w", err)
	}

	if len(depIDs) > 0 {
		if err := ticket.AddDependencies(t.ID, depIDs, database); err != nil {
			return fmt.Errorf("new: --after: %w\nTicket #%d was created without its dependencies. Add them with: tkt depends %d --on <ids>", err, t.ID, t.ID)
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Created #%d  %q\n", t.ID, t.Title)
	if len(depIDs) > 0 {
		depStrs := make([]string, len(depIDs))
		for i, id := range depIDs {
			depStrs[i] = fmt.Sprintf("#%d", id)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Depends on: %s\n", strings.Join(depStrs, ", "))
	}
	return nil
}
