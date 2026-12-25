package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/log"
	"github.com/zalshy/tkt/internal/models"
	"github.com/zalshy/tkt/internal/session"
	"github.com/zalshy/tkt/internal/ticket"
)

var planCmd = &cobra.Command{
	Use:   "plan <ticket-id>",
	Short: "Write or revise the plan for a ticket",
	Args:  cobra.ExactArgs(1),
	RunE:  runPlan,
}

func init() {
	rootCmd.AddCommand(planCmd)
	planCmd.Flags().String("body", "", "plan body for non-interactive use (skips $EDITOR when set)")
	planCmd.Flags().Bool("stdin", false, "read plan body from stdin")
	planCmd.Flags().String("file", "", "read plan body from file at path")
	planCmd.MarkFlagsMutuallyExclusive("body", "stdin")
	planCmd.MarkFlagsMutuallyExclusive("body", "file")
	planCmd.MarkFlagsMutuallyExclusive("stdin", "file")
}

func runPlan(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("plan: open db: %w", err)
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
		return fmt.Errorf("plan: load session: %w", err)
	}

	t, err := ticket.GetByID(args[0], database)
	if err != nil {
		return err
	}

	if t.Status != models.StatusPlanning {
		if t.Status == models.StatusTodo {
			return fmt.Errorf("ticket #%d is in TODO: a plan is written in PLANNING. Run: tkt advance %d --to PLANNING --note \"<why>\"", t.ID, t.ID)
		}
		return fmt.Errorf("cannot edit plan — ticket #%d is in %s state (plan is frozen once approved)", t.ID, t.Status)
	}

	planBody, err := readBodyFlags(cmd, "plan")
	if err != nil {
		return err
	}

	// Non-empty planBody means a flag was supplied — save and return.
	// ("", nil) means no flag set; fall through to $EDITOR path below.
	if planBody != "" {
		if err := log.Append(context.Background(), t.ID, "plan", planBody, nil, nil, sess, false, database); err != nil {
			return fmt.Errorf("plan: save: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Plan updated for #%d\n", t.ID)
		return nil
	}

	entry, err := log.LatestPlan(context.Background(), strconv.FormatInt(t.ID, 10), database)
	if err != nil {
		return fmt.Errorf("plan: load existing plan: %w", err)
	}
	existingContent := ""
	if entry != nil {
		existingContent = entry.Body
	}

	tmpFile, err := os.CreateTemp("", "tkt-plan-*.md")
	if err != nil {
		return fmt.Errorf("plan: create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(existingContent); err != nil {
		tmpFile.Close()
		return fmt.Errorf("plan: write temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("plan: close temp file: %w", err)
	}

	bin, extraArgs, err := resolveEditor(os.Getenv("EDITOR"))
	if err != nil {
		return err
	}

	extraArgs = append(extraArgs, tmpFile.Name())
	editorCmd := exec.Command(bin, extraArgs...)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr
	if err := editorCmd.Run(); err != nil {
		return fmt.Errorf("plan: editor exited with error: %w", err)
	}

	newContent, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return fmt.Errorf("plan: read temp file: %w", err)
	}

	if bytes.Equal([]byte(existingContent), newContent) {
		fmt.Fprintln(cmd.OutOrStdout(), "No changes made.")
		return nil
	}

	if err := log.Append(context.Background(), t.ID, "plan", string(newContent), nil, nil, sess, false, database); err != nil {
		return fmt.Errorf("plan: save: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Plan updated for #%d\n", t.ID)
	return nil
}

// readBodyFlags is rawBodyFlags without the surrounding white space.
func readBodyFlags(cmd *cobra.Command, prefix string) (string, error) {
	body, err := rawBodyFlags(cmd, prefix)
	return strings.TrimSpace(body), err
}

// rawBodyFlags reads content from whichever of --body, --stdin, or --file was supplied.
// prefix is used in error messages (e.g. "plan", "doc add").
// Returns ("", nil) when no flag is set — caller should fall through to $EDITOR.
func rawBodyFlags(cmd *cobra.Command, prefix string) (string, error) {
	body, err := cmd.Flags().GetString("body")
	if err != nil {
		return "", fmt.Errorf("%s: get --body flag: %w", prefix, err)
	}
	if strings.TrimSpace(body) != "" {
		return body, nil
	}

	useStdin, err := cmd.Flags().GetBool("stdin")
	if err != nil {
		return "", fmt.Errorf("%s: get --stdin flag: %w", prefix, err)
	}
	if useStdin {
		raw, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return "", fmt.Errorf("%s: read stdin: %w", prefix, err)
		}
		body = string(raw)
		if strings.TrimSpace(body) == "" {
			return "", fmt.Errorf("%s: body is empty", prefix)
		}
		return body, nil
	}

	filePath, err := cmd.Flags().GetString("file")
	if err != nil {
		return "", fmt.Errorf("%s: get --file flag: %w", prefix, err)
	}
	if filePath != "" {
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("%s: read file: %w", prefix, err)
		}
		body = string(raw)
		if strings.TrimSpace(body) == "" {
			return "", fmt.Errorf("%s: body is empty", prefix)
		}
		return body, nil
	}

	// No flag set — signal caller to fall through to $EDITOR.
	return "", nil
}

// resolveEditor picks an editor binary and any extra args from the $EDITOR env value.
// It tries the $EDITOR value first, then falls back to nano and vi in order.
// Returns an error if no usable editor is found.
func resolveEditor(envValue string) (bin string, extraArgs []string, err error) {
	type candidate struct {
		bin  string
		args []string
	}

	var candidates []candidate

	fields := strings.Fields(envValue)
	if len(fields) > 0 {
		candidates = append(candidates, candidate{fields[0], fields[1:]})
	}
	candidates = append(candidates,
		candidate{"nano", nil},
		candidate{"vi", nil},
	)

	for _, c := range candidates {
		if path, lookErr := exec.LookPath(c.bin); lookErr == nil {
			return path, c.args, nil
		}
	}

	return "", nil, fmt.Errorf("no editor found — set $EDITOR or install nano or vi")
}
