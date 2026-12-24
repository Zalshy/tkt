package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// cleanGitEnv keeps git inside the folder it is run in: a hook sets variables
// that point it at the real repository.
func cleanGitEnv(t *testing.T) {
	for _, name := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE"} {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}
}

func TestTrackedFiles(t *testing.T) {
	cleanGitEnv(t)
	if _, err := git("rev-parse", "--git-dir"); err != nil {
		t.Skip("no git repository")
	}
	var s scanner
	if err := s.tracked(); err != nil {
		t.Fatal(err)
	}
	for _, hit := range s.hits {
		t.Error(hit)
	}
}

func TestPush(t *testing.T) {
	cleanGitEnv(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	bin := filepath.Join(t.TempDir(), "leakcheck")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	// Built from parts so that the scanner does not hit its own test.
	key := "AKIA" + strings.Repeat("Q", 16)
	const word = "zorblat"

	run := func(t *testing.T, dir string, args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	must := func(t *testing.T, dir string, args ...string) {
		if out, err := run(t, dir, args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(t *testing.T, dir, file, data, message string, extra ...string) {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		must(t, dir, "add", "-A")
		must(t, dir, append([]string{"commit", "-qm", message}, extra...)...)
	}

	tests := []struct {
		name   string
		change func(t *testing.T, dir string)
		want   string // the hit; empty means the push passes
		refs   []string
	}{
		{"clean", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "one\nzorblatt is another word\n", "add a")
		}, "", nil},
		{"key removed by a later commit", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "one\n"+key+"\n", "add a")
			commit(t, dir, "a.txt", "one\n", "drop it")
		}, "a.txt:2: key or token", nil},
		{"private word in contents", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "see ZorBlat.\n", "add a")
		}, "a.txt:1: private word", nil},
		{"private word in message", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "one\n", "add a\n\nfor "+word)
		}, "message:3: private word", nil},
		{"private word in author", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "one\n", "add a", "--author=Zorblat <z@example.invalid>")
		}, "author:1: private word", nil},
		{"private word in file name", func(t *testing.T, dir string) {
			commit(t, dir, word+".txt", "one\n", "add a")
		}, "(name withheld): file name: private word", nil},
		{"private word in binary file", func(t *testing.T, dir string) {
			commit(t, dir, "a.bin", "\x00 "+word+" \x00", "add a")
		}, "a.bin:1: private word", nil},
		{"private word in tag message", func(t *testing.T, dir string) {
			commit(t, dir, "a.txt", "one\n", "add a")
			must(t, dir, "tag", "-am", "for "+word, "v1")
		}, "message:1: private word", nil},
		{"database file", func(t *testing.T, dir string) {
			commit(t, dir, "a.sqlite", "", "add a")
		}, "file name: database file", nil},
		{"private word in branch name without a new commit", func(*testing.T, string) {},
			"ref name: private word", []string{"main:refs/heads/" + word}},
		{"private word in tag name", func(t *testing.T, dir string) {
			must(t, dir, "tag", word)
		}, "ref name: private word", []string{word}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, remote := t.TempDir(), t.TempDir()
			must(t, remote, "init", "-q", "--bare")
			must(t, dir, "init", "-q", "-b", "main")
			must(t, dir, "config", "user.name", "Tester")
			must(t, dir, "config", "user.email", "tester@example.invalid")
			must(t, dir, "remote", "add", "origin", remote)
			hook := "#!/bin/sh\nexec '" + bin + "' -push \"$1\"\n"
			if err := os.WriteFile(filepath.Join(dir, ".git", "hooks", "pre-push"), []byte(hook), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".git", "private-words"), []byte(word+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			commit(t, dir, "base.txt", "base\n", "base")
			must(t, dir, "push", "-q", "origin", "main")

			tt.change(t, dir)
			out, err := run(t, dir, append([]string{"push", "--follow-tags", "origin", "main"}, tt.refs...)...)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("push refused:\n%s", out)
				}
				return
			}
			if err == nil || !strings.Contains(out, tt.want) {
				t.Fatalf("want refusal with %q, got %v:\n%s", tt.want, err, out)
			}
			if strings.Contains(out, key) || strings.Contains(strings.ToLower(out), word) {
				t.Errorf("output prints the value:\n%s", out)
			}
		})
	}
}
