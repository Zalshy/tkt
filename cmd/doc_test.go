package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// runDoc runs a doc subcommand in dir with the given flags and stdin "from stdin".
func runDoc(t *testing.T, dir string, c *cobra.Command, flags map[string]string, args ...string) (string, error) {
	t.Helper()
	saved := rootDir
	rootDir = dir
	var buf bytes.Buffer
	c.SetOut(&buf)
	c.SetIn(strings.NewReader("from stdin\n"))
	defer func() {
		rootDir = saved
		c.SetOut(nil)
		c.SetIn(nil)
		for name := range flags {
			f := c.Flags().Lookup(name)
			f.Value.Set(f.DefValue) //nolint:errcheck
			f.Changed = false
		}
	}()
	for name, value := range flags {
		if err := c.Flags().Set(name, value); err != nil {
			t.Fatalf("set --%s: %v", name, err)
		}
	}
	err := c.RunE(c, args)
	return buf.String(), err
}

// resetDocAddFlags resets all three mutually-exclusive doc add flags to zero values.
func resetDocAddFlags(t *testing.T) {
	t.Helper()
	for _, name := range []string{"body", "stdin", "file"} {
		f := docAddCmd.Flags().Lookup(name)
		f.Value.Set(f.DefValue) //nolint:errcheck
		f.Changed = false
	}
}

// One project, step by step: every step builds on the documents before it.
func TestDocCommands(t *testing.T) {
	dir := t.TempDir()
	if err := runInitInDir(t, dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	seedSessionWithRole(t, dir, "arch-doc-001", "architect")
	file := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(file, []byte("from file\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		cmd   *cobra.Command
		flags map[string]string
		arg   string
		want  string // output, or a part of the error
	}{
		{docListCmd, nil, "", "No documents: add one with tkt doc add \"<title>\".\n"},
		{docAddCmd, map[string]string{"body": "from body"}, "  Login design ", "created #1  \"Login design\"\n"},
		{docAddCmd, map[string]string{"file": file}, `Größe: "A/B"`, "created #2  \"Größe: \"A/B\"\"\n"},
		{docAddCmd, map[string]string{"stdin": "true"}, "日本語", "created #3  \"日本語\"\n"},
		{docAddCmd, map[string]string{"body": "x"}, " ", "title must be one non-empty line"},
		{docAddCmd, map[string]string{"body": "x"}, "two\nlines", "title must be one non-empty line"},
		{docAddCmd, map[string]string{"body": ""}, "Empty", "body is empty"},
		{docUpdateCmd, map[string]string{"body": "newer"}, "1", "updated #1  \"Login design\"\n"},
		{docUpdateCmd, map[string]string{"title": "Sessions"}, "login", "updated #1  \"Sessions\"\n"},
		{docUpdateCmd, map[string]string{"title": "Both", "body": "newest"}, "2", "updated #2  \"Both\"\n"},
		{docUpdateCmd, map[string]string{"title": ""}, "1", "title must be one non-empty line"},
		{docUpdateCmd, map[string]string{"title": "x", "body": ""}, "1", "provide --title, or non-empty text"},
		{docUpdateCmd, nil, "1", "provide --title, or non-empty text"},
		{docListCmd, nil, "", "#1  Sessions\n#2  Both\n#3  日本語\n"},
		{docReadCmd, nil, "login-design", "# Sessions\n\nnewer\n"},
		{docListCmd, map[string]string{"archived": "true"}, "", "No archived documents: archive one with tkt doc archive <id>.\n"},
		// The highest number is archived: it must not be given out again.
		{docArchiveCmd, nil, "3", "archived: docs/archived/003-doc.md\n"},
		{docAddCmd, map[string]string{"body": "x"}, "After", "created #4  \"After\"\n"},
	}
	for i, step := range steps {
		var args []string
		if step.arg != "" {
			args = []string{step.arg}
		}
		got, err := runDoc(t, dir, step.cmd, step.flags, args...)
		if err != nil {
			if !strings.Contains(err.Error(), step.want) {
				t.Errorf("step %d: error %v, want %q", i, err, step.want)
			}
		} else if got != step.want {
			t.Errorf("step %d: got %q, want %q", i, got, step.want)
		}
	}
}

// TestDocAdd_MutualExclusion_BodyStdin verifies cobra rejects --body and --stdin together.
func TestDocAdd_MutualExclusion_BodyStdin(t *testing.T) {
	resetDocAddFlags(t)
	t.Cleanup(func() { resetDocAddFlags(t) })

	if err := docAddCmd.Flags().Set("body", "inline"); err != nil {
		t.Fatalf("set --body: %v", err)
	}
	if err := docAddCmd.Flags().Set("stdin", "true"); err != nil {
		t.Fatalf("set --stdin: %v", err)
	}

	err := docAddCmd.ValidateFlagGroups()
	if err == nil {
		t.Fatal("expected mutual exclusion error for --body + --stdin, got nil")
	}
	if !strings.Contains(err.Error(), "none of the others can be") {
		t.Errorf("expected mutex error text, got: %v", err)
	}
}

// TestDocAdd_NoFlags_NoEditor verifies that omitting all flags with no $EDITOR returns an error.
func TestDocAdd_NoFlags_NoEditor(t *testing.T) {
	dir := t.TempDir()
	if err := runInitInDir(t, dir); err != nil {
		t.Fatalf("init: %v", err)
	}
	seedSession(t, dir, "impl-docadd-noeditor-001")

	// Ensure no editor is found.
	emptyDir := t.TempDir()
	t.Setenv("PATH", emptyDir)
	t.Setenv("EDITOR", "")

	_, err := runDoc(t, dir, docAddCmd, nil, "No editor")
	if err == nil {
		t.Fatal("expected error when no editor available, got nil")
	}
	if !strings.Contains(err.Error(), "no editor found") {
		t.Errorf("expected 'no editor found' in error, got: %v", err)
	}
}
