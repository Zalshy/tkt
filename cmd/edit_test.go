package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// runFresh runs a command with freshly parsed flags and returns its stdout.
func runFresh(t *testing.T, dir string, c *cobra.Command, args []string, flags ...string) (string, error) {
	t.Helper()
	saved := rootDir
	var buf bytes.Buffer
	c.SetOut(&buf)
	reset := func() {
		c.Flags().VisitAll(func(f *pflag.Flag) {
			f.Value.Set(f.DefValue) //nolint:errcheck
			f.Changed = false
		})
	}
	// --dir is bound to rootDir, so set it after resetting the flags.
	reset()
	rootDir = dir
	defer func() {
		reset()
		rootDir = saved
		c.SetOut(nil)
	}()
	if err := c.ParseFlags(flags); err != nil {
		t.Fatalf("parse flags: %v", err)
	}
	err := c.RunE(c, args)
	return buf.String(), err
}

func TestEdit(t *testing.T) {
	tests := []struct {
		name    string
		role    string
		status  string
		flags   []string
		want    string
		wantErr string
	}{
		{name: "title", flags: []string{"--title", "New"}, want: "edited: title\n"},
		{name: "description", flags: []string{"--description", "text"}, want: "edited: description\n"},
		{name: "both", flags: []string{"--title", "New", "--description", "text"}, want: "edited: title, description\n"},
		{name: "unchanged", flags: []string{"--title", "Old", "--description", ""}, want: "unchanged\n"},
		{name: "none", wantErr: "at least one"},
		{name: "empty title", flags: []string{"--title", " "}, wantErr: "title is empty"},
		{name: "implementer", role: "implementer", flags: []string{"--title", "New"}, wantErr: "needs an architect session, s1 is implementer"},
		{name: "orchestrator", role: "orchestrator", flags: []string{"--title", "New"}, wantErr: "needs an architect session"},
		{name: "started", status: "PLANNING", flags: []string{"--title", "New"}, wantErr: "is PLANNING; only TODO"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.role == "" {
				tc.role = "architect"
			}
			if tc.status == "" {
				tc.status = "TODO"
			}
			dir := t.TempDir()
			if err := runInitInDir(t, dir); err != nil {
				t.Fatalf("init: %v", err)
			}
			seedSessionWithRole(t, dir, "s1", tc.role)
			id := seedTicketWithStatus(t, dir, "Old", tc.status)

			out, err := runFresh(t, dir, editCmd, []string{id}, tc.flags...)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("edit: %v", err)
			}
			if want := "#" + id + " " + tc.want; out != want {
				t.Fatalf("output = %q, want %q", out, want)
			}
			shown, err := runFresh(t, dir, showCmd, []string{id})
			if err != nil {
				t.Fatalf("show: %v", err)
			}
			if logged := strings.Contains(shown, strings.TrimSpace(tc.want)); logged != (tc.name != "unchanged") {
				t.Fatalf("log entry present = %v:\n%s", logged, shown)
			}
		})
	}
}

func TestDocUpdate(t *testing.T) {
	const header = "# 001 — Plan\n\n**Type:** plan\n**Date:** 2026-01-02\n**By:** architect\n\n---\n"
	const own = "# 001 — Other\n\nbody"
	tests := []struct {
		name     string
		role     string
		old      string
		archived bool
		body     string
		want     string
		wantErr  string
	}{
		{name: "keeps header", old: header + "\nbefore", body: "after", want: header + "\nafter"},
		{name: "own title replaces header", old: header + "\nbefore", body: own, want: own},
		{name: "no header", old: "before", body: "after", want: "after"},
		{name: "empty", old: "before", wantErr: "non-empty"},
		{name: "implementer", role: "implementer", old: "before", body: "after", wantErr: "needs an architect session"},
		{name: "archived", old: "before", archived: true, body: "after", wantErr: "is archived"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.role == "" {
				tc.role = "architect"
			}
			dir := t.TempDir()
			if err := runInitInDir(t, dir); err != nil {
				t.Fatalf("init: %v", err)
			}
			seedSessionWithRole(t, dir, "s1", tc.role)
			docDir := filepath.Join(dir, ".tkt", "docs")
			if tc.archived {
				docDir = filepath.Join(docDir, "archived")
			}
			path := filepath.Join(docDir, "001-plan.md")
			if err := os.MkdirAll(docDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.old), 0o644); err != nil {
				t.Fatal(err)
			}

			_, err := runFresh(t, dir, docUpdateCmd, []string{"1"}, "--body", tc.body)
			want := tc.want
			if tc.wantErr != "" {
				want = tc.old
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error = %v, want %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatalf("doc update: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Fatalf("content = %q, want %q", got, want)
			}
		})
	}
}
