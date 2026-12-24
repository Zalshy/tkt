package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/session"
	"github.com/zalshy/tkt/internal/ticket"
)

var editCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Correct the title or description of a TODO ticket",
	Args:  cobra.ExactArgs(1),
	RunE:  runEdit,
}

func init() {
	editCmd.Flags().String("title", "", "new title")
	editCmd.Flags().String("description", "", "new description")
	editCmd.Flags().String("description-file", "", "read new description from file")
	editCmd.Flags().Bool("description-stdin", false, "read new description from stdin")
	rootCmd.AddCommand(editCmd)
}

func runEdit(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("edit: open db: %w", err)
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
		return fmt.Errorf("edit: load session: %w", err)
	}
	if err := requireArchitect(sess, "edit"); err != nil {
		return err
	}

	flags := cmd.Flags()
	inline, _ := flags.GetString("description")
	useStdin, _ := flags.GetBool("description-stdin")
	file, _ := flags.GetString("description-file")
	text, provided, err := readTextInput(cmd, textInputOptions{
		Prefix:         "edit",
		FieldName:      "description",
		InlineFlagName: "description",
		InlineValue:    inline,
		StdinFlagName:  "description-stdin",
		UseStdin:       useStdin,
		FileFlagName:   "description-file",
		FilePath:       file,
	})
	if err != nil {
		return err
	}

	var title, description *string
	if flags.Changed("title") {
		v, _ := flags.GetString("title")
		if v = strings.TrimSpace(v); v == "" {
			return errors.New("edit: title is empty")
		}
		title = &v
	}
	// An empty --description is not a source for readTextInput, but clears the field.
	if provided || flags.Changed("description") {
		description = &text
	}
	if title == nil && description == nil {
		return errors.New("edit: provide at least one of --title, --description, --description-file or --description-stdin")
	}

	t, changed, err := ticket.Edit(args[0], title, description, sess, database)
	if err != nil {
		return fmt.Errorf("edit: %w", err)
	}
	if len(changed) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "#%d unchanged\n", t.ID)
		return nil
	}
	fmt.Fprintf(cmd.OutOrStdout(), "#%d edited: %s\n", t.ID, strings.Join(changed, ", "))
	return nil
}
