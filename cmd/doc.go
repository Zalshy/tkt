package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"text/tabwriter"
	"time"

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
	Use:   "add <slug>",
	Short: "Create a new document",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocAdd,
}

var docUpdateCmd = &cobra.Command{
	Use:   "update <id|slug>",
	Short: "Replace the content of a document",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocUpdate,
}

var docReadCmd = &cobra.Command{
	Use:   "read <id|slug>",
	Short: "Print a document to stdout",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocRead,
}

var docArchiveCmd = &cobra.Command{
	Use:   "archive <id|slug>",
	Short: "Move a document to archived/",
	Args:  cobra.ExactArgs(1),
	RunE:  runDocArchive,
}

func init() {
	docListCmd.Flags().BoolVar(&docListArchived, "archived", false, "list archived documents")
	docAddCmd.Flags().String("body", "", "document content for non-interactive use (skips $EDITOR when set)")
	docAddCmd.Flags().Bool("stdin", false, "read document content from stdin")
	docAddCmd.Flags().String("file", "", "read document content from file at path")
	docAddCmd.MarkFlagsMutuallyExclusive("body", "stdin")
	docAddCmd.MarkFlagsMutuallyExclusive("body", "file")
	docAddCmd.MarkFlagsMutuallyExclusive("stdin", "file")
	docUpdateCmd.Flags().String("body", "", "new document content")
	docUpdateCmd.Flags().Bool("stdin", false, "read document content from stdin")
	docUpdateCmd.Flags().String("file", "", "read document content from file at path")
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

	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tTITLE\tTYPE\tDATE\tBY")

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if filepath.Ext(name) != ".md" {
			continue
		}
		meta, err := docs.ParseDocMeta(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("doc list: parse %s: %w", name, err)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", meta.ID, meta.Title, meta.Type, meta.Date, meta.By)
	}

	return w.Flush()
}

func runDocAdd(cmd *cobra.Command, args []string) error {
	slug := args[0]

	if err := docs.ValidateSlug(slug); err != nil {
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

	sess, err := resolveSession(root, database)
	if err != nil {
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
	content, err := readBodyFlags(cmd, "doc add")
	if err != nil {
		return err
	}
	if content != "" {
		filename := id + "-" + slug + ".md"
		dest := filepath.Join(docs.DocsDir(root), filename)
		if err := os.WriteFile(dest, []byte(content), 0o644); err != nil {
			return fmt.Errorf("doc add: write: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "created docs/%s\n", filename)
		return nil
	}

	// Interactive path.
	template := fmt.Sprintf("# %s — \n\n**Type:** analysis | plan | post-mortem | summary | design\n**Date:** %s\n**By:** %s\n\n---\n\n(body)\n", id, time.Now().Format("2006-01-02"), string(sess.Role))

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

	filename := id + "-" + slug + ".md"
	dest := filepath.Join(docs.DocsDir(root), filename)
	if err := os.WriteFile(dest, fileContent, 0o644); err != nil {
		return fmt.Errorf("doc add: write file: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "created docs/%s\n", filename)
	return nil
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

	content, err := readBodyFlags(cmd, "doc update")
	if err != nil {
		return err
	}
	if content == "" {
		return errors.New("doc update: provide non-empty text with --body, --stdin or --file")
	}

	path, err := docs.ResolveDoc(root, args[0])
	if err != nil {
		return fmt.Errorf("doc update: %w", err)
	}
	name := filepath.Base(path)
	if filepath.Dir(path) == docs.DocsArchivedDir(root) {
		return fmt.Errorf("doc update: %s is archived", name)
	}
	if err := docs.Replace(path, content); err != nil {
		return fmt.Errorf("doc update: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "updated docs/%s\n", name)
	return nil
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
