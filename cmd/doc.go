package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/db"
	"github.com/zalshy/tkt/internal/docs"
	"github.com/zalshy/tkt/internal/session"
)

var docCmd = &cobra.Command{
	Use:   "doc",
	Short: "Manage documents",
}

var docListArchived bool

var docListCmd = &cobra.Command{
	Use:   "list",
	Short: "List documents",
	Args:  cobra.NoArgs,
	RunE:  runDocList,
}

var docAddCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "Create a document from a title and a body",
	Example: `  tkt doc add "Login design" --body "Sessions expire after a day."
  tkt doc add "Login design"  # opens $EDITOR`,
	Args: cobra.ExactArgs(1),
	RunE: runDocAdd,
}

var docUpdateCmd = &cobra.Command{
	Use:   "update <id|name>",
	Short: "Replace the body or the title of a document",
	Example: `  tkt doc update 1 --file ./notes.md
  tkt doc update 1 --title "Login and sessions"`,
	Args: cobra.ExactArgs(1),
	RunE: runDocUpdate,
}

var docReadCmd = &cobra.Command{
	Use:   "read <id|name>",
	Short: "Print a document to stdout",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocRead,
}

var docArchiveCmd = &cobra.Command{
	Use:   "archive <id|name>",
	Short: "Move a document to archived/",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocArchive,
}

func init() {
	docListCmd.Flags().BoolVar(&docListArchived, "archived", false, "list archived documents")
	docAddCmd.Flags().String("body", "", "document body (skips $EDITOR)")
	docAddCmd.Flags().Bool("stdin", false, "read the body from stdin")
	docAddCmd.Flags().String("file", "", "read the body from the file at this path")
	docAddCmd.MarkFlagsMutuallyExclusive("body", "stdin")
	docAddCmd.MarkFlagsMutuallyExclusive("body", "file")
	docAddCmd.MarkFlagsMutuallyExclusive("stdin", "file")
	docUpdateCmd.Flags().String("body", "", "new body")
	docUpdateCmd.Flags().Bool("stdin", false, "read the body from stdin")
	docUpdateCmd.Flags().String("file", "", "read the body from the file at this path")
	docUpdateCmd.Flags().String("title", "", "new title")
	docUpdateCmd.MarkFlagsMutuallyExclusive("body", "stdin", "file")
	docCmd.AddCommand(docListCmd, docAddCmd, docUpdateCmd, docReadCmd, docArchiveCmd)
	rootCmd.AddCommand(docCmd)
}

func runDocList(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	var dir string
	if docListArchived {
		dir = docs.DocsArchivedDir(root)
	} else {
		dir = docs.DocsDir(root)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("doc list: mkdir: %w", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("doc list: read dir: %w", err)
	}

	empty := true
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".md" {
			continue
		}
		if err := printDoc(cmd, "", filepath.Join(dir, e.Name())); err != nil {
			return fmt.Errorf("doc list: %w", err)
		}
		empty = false
	}
	if empty {
		msg := `No documents: add one with tkt doc add "<title>".`
		if docListArchived {
			msg = "No archived documents: archive one with tkt doc archive <id>."
		}
		fmt.Fprintln(cmd.OutOrStdout(), msg)
	}
	return nil
}

// printDoc prints the line for one document, as a list entry or after a verb.
func printDoc(cmd *cobra.Command, verb, path string) error {
	meta, err := docs.ParseDocMeta(path)
	if err != nil {
		return err
	}
	if verb == "" {
		fmt.Fprintf(cmd.OutOrStdout(), "#%d  %s\n", meta.ID, meta.Title)
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "%s #%d  \"%s\"\n", verb, meta.ID, meta.Title)
	}
	return nil
}

func runDocAdd(cmd *cobra.Command, args []string) error {
	title, err := docs.CleanTitle(args[0])
	if err != nil {
		return fmt.Errorf("doc add: %w", err)
	}

	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("doc add: open db: %w", err)
	}
	defer database.Close()

	if _, err := resolveSession(root, database); err != nil {
		if errors.Is(err, session.ErrNoSession) {
			return errors.New(msgNoSession)
		}
		if errors.Is(err, session.ErrExpiredSession) {
			return errors.New(msgExpiredSession)
		}
		return fmt.Errorf("doc add: load session: %w", err)
	}

	// Hoist — both paths need these before writing.
	if err := os.MkdirAll(docs.DocsDir(root), 0o755); err != nil {
		return fmt.Errorf("doc add: mkdir: %w", err)
	}
	id, err := docs.NextDocID(root)
	if err != nil {
		return fmt.Errorf("doc add: next id: %w", err)
	}

	// Non-interactive path.
	body, err := rawBodyFlags(cmd, "doc add")
	if err != nil {
		return err
	}
	if body != "" {
		return createDoc(cmd, id, title, docs.Compose(title, body))
	}
	if cmd.Flags().Changed("body") {
		return errors.New("doc add: body is empty")
	}

	// Interactive path.
	template := "# " + title + "\n\n"

	tmp, err := os.CreateTemp("", "tkt-doc-*.md")
	if err != nil {
		return fmt.Errorf("doc add: create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.WriteString(template); err != nil {
		tmp.Close()
		return fmt.Errorf("doc add: write template: %w", err)
	}
	tmp.Close()

	bin, extraArgs, err := resolveEditor(os.Getenv("EDITOR"))
	if err != nil {
		return fmt.Errorf("doc add: %w", err)
	}

	extraArgs = append(extraArgs, tmpPath)
	editorCmd := exec.Command(bin, extraArgs...)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr
	if err := editorCmd.Run(); err != nil {
		return fmt.Errorf("doc add: editor: %w", err)
	}

	fileContent, err := os.ReadFile(tmpPath)
	if err != nil {
		return fmt.Errorf("doc add: read temp file: %w", err)
	}

	if string(fileContent) == template {
		fmt.Fprintln(cmd.OutOrStdout(), "No changes made.")
		return nil
	}

	// A heading the user edited in the editor is the title.
	content, rest := string(fileContent), string(fileContent)
	if edited, _, end, ok := docs.Heading(content); ok && edited != "" {
		title, rest = edited, content[end:]
	} else {
		content = docs.Compose(title, content)
	}
	if strings.TrimSpace(rest) == "" {
		return errors.New("doc add: body is empty")
	}
	return createDoc(cmd, id, title, content)
}

func createDoc(cmd *cobra.Command, id, title, content string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}
	dest := filepath.Join(docs.DocsDir(root), docs.FileName(id, title))
	if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
		return fmt.Errorf("doc add: write: %w", err)
	}
	return printDoc(cmd, "created", dest)
}

func runDocUpdate(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("doc update: open db: %w", err)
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
		return fmt.Errorf("doc update: load session: %w", err)
	}
	if err := requireArchitect(sess, "doc update"); err != nil {
		return err
	}

	body, err := rawBodyFlags(cmd, "doc update")
	if err != nil {
		return err
	}
	title, err := cmd.Flags().GetString("title")
	if err != nil {
		return fmt.Errorf("doc update: %w", err)
	}
	if cmd.Flags().Changed("title") {
		if title, err = docs.CleanTitle(title); err != nil {
			return fmt.Errorf("doc update: %w", err)
		}
	}
	if body == "" && (title == "" || cmd.Flags().Changed("body")) {
		return errors.New("doc update: provide --title, or non-empty text with --body, --stdin or --file")
	}

	path, err := docs.ResolveDoc(root, args[0])
	if err != nil {
		return fmt.Errorf("doc update: %w", err)
	}
	name := filepath.Base(path)
	if filepath.Dir(path) == docs.DocsArchivedDir(root) {
		return fmt.Errorf("doc update: %s is archived", name)
	}
	if err := docs.Update(path, title, body); err != nil {
		return fmt.Errorf("doc update: %w", err)
	}
	return printDoc(cmd, "updated", path)
}

func runDocRead(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	path, err := docs.ResolveDoc(root, args[0])
	if err != nil {
		return fmt.Errorf("doc read: %w", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("doc read: %w", err)
	}

	_, err = cmd.OutOrStdout().Write(data)
	return err
}

func runDocArchive(cmd *cobra.Command, args []string) error {
	root, err := requireRoot()
	if err != nil {
		return err
	}

	database, err := db.Open(root)
	if err != nil {
		return fmt.Errorf("doc archive: open db: %w", err)
	}
	defer database.Close()

	_, err = resolveSession(root, database)
	if err != nil {
		if errors.Is(err, session.ErrNoSession) {
			return errors.New(msgNoSession)
		}
		if errors.Is(err, session.ErrExpiredSession) {
			return errors.New(msgExpiredSession)
		}
		return fmt.Errorf("doc archive: load session: %w", err)
	}

	src, err := docs.ResolveDoc(root, args[0])
	if err != nil {
		return fmt.Errorf("doc archive: %w", err)
	}

	archivedDir := docs.DocsArchivedDir(root)
	if err := os.MkdirAll(archivedDir, 0o755); err != nil {
		return fmt.Errorf("doc archive: mkdir: %w", err)
	}

	dest := filepath.Join(archivedDir, filepath.Base(src))
	if err := os.Rename(src, dest); err != nil {
		return fmt.Errorf("doc archive: rename: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "archived: docs/archived/%s\n", filepath.Base(src))
	return nil
}
