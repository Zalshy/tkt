// Command leakcheck keeps private things out of this public repository.
//
//	leakcheck                 scan the tracked files
//	leakcheck -push <remote>  scan the commits a pre-push hook is given on stdin
//
// A hit names the place and the kind, never the value.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type rule struct {
	kind string
	re   *regexp.Regexp
}

// The general kinds, for contents, file names and messages.
var shapes = []rule{
	{"private key", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY( BLOCK)?-----`)},
	{"key or token", regexp.MustCompile(`\b(AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{40,}|sk-[A-Za-z0-9_-]{32,}|xox[abprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}|eyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,})`)},
	{"mail address", regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)},
	{"home folder path", regexp.MustCompile(`(/home/|/Users/|[A-Z]:\\Users\\)[A-Za-z0-9._-]+`)},
	{"private network address", regexp.MustCompile(`\b(10\.\d{1,3}|192\.168|172\.(1[6-9]|2\d|3[01]))\.\d{1,3}\.\d{1,3}\b`)},
}

var databaseFile = regexp.MustCompile(`(?i)\.(db|sqlite3?)(-wal|-shm|-journal)?$`)

// Matches of a general kind that may be published.
var allowed = []struct {
	re     *regexp.Regexp
	reason string
}{
	{regexp.MustCompile(`^noreply@anthropic\.com$`), "public co-author address in commit messages"},
	{regexp.MustCompile(`@users\.noreply\.github\.com$`), "address GitHub makes to be published"},
	{regexp.MustCompile(`@example\.(com|org|net|invalid)$`), "domains reserved for invented addresses"},
}

type scanner struct {
	words []rule
	hits  []string
}

// kinds returns the kinds found in s: the private words, and the general ones if general is set.
func (s *scanner) kinds(text string, general bool) []string {
	var found []string
	if general {
		for _, r := range shapes {
			if slices.ContainsFunc(r.re.FindAllString(text, -1), func(m string) bool { return !isAllowed(m) }) {
				found = append(found, r.kind)
			}
		}
	}
	for _, r := range s.words {
		if r.re.MatchString(text) {
			found = append(found, r.kind)
		}
	}
	return found
}

func isAllowed(match string) bool {
	for _, a := range allowed {
		if a.re.MatchString(match) {
			return true
		}
	}
	return false
}

func (s *scanner) line(where string, n int, text string, general bool) {
	for _, kind := range s.kinds(text, general) {
		s.hits = append(s.hits, fmt.Sprintf("%s:%d: %s", where, n, kind))
	}
}

// name checks a file name and returns how the file may be shown.
func (s *scanner) name(commit, path string) string {
	found := s.kinds(path, true)
	shown := path
	// The name itself must not print the value.
	if len(found) > 0 {
		shown = "(name withheld)"
	}
	if databaseFile.MatchString(path) {
		found = append(found, "database file")
	}
	for _, kind := range found {
		s.hits = append(s.hits, fmt.Sprintf("%s %s: file name: %s", commit, shown, kind))
	}
	return commit + " " + shown
}

// content checks a whole file; a binary one only for the private words.
func (s *scanner) content(where string, data []byte) {
	general := bytes.IndexByte(data, 0) < 0
	for i, line := range strings.Split(string(data), "\n") {
		s.line(where, i+1, line, general)
	}
}

func git(args ...string) ([]byte, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(exit.Stderr))
		}
		// Only the subcommand: the arguments may hold a private file name.
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return out, nil
}

func (s *scanner) tracked() error {
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	root := strings.TrimSuffix(string(top), "\n")
	list, err := git("-C", root, "ls-files", "-z")
	if err != nil {
		return err
	}
	for path := range strings.SplitSeq(strings.TrimSuffix(string(list), "\x00"), "\x00") {
		where := s.name("tracked", path)
		full := filepath.Join(root, path)
		info, err := os.Lstat(full)
		if errors.Is(err, os.ErrNotExist) {
			continue // deleted but not yet staged
		} else if err != nil {
			return err
		}
		var data []byte
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(full)
			if err != nil {
				return err
			}
			data = []byte(target)
		case info.Mode().IsRegular():
			if data, err = os.ReadFile(full); err != nil {
				return err
			}
		}
		s.content(where, data)
	}
	return nil
}

func (s *scanner) loadWords() error {
	dir, err := git("rev-parse", "--git-common-dir")
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(strings.TrimSuffix(string(dir), "\n"), "private-words"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return errors.New("cannot read the private words file")
	}
	for word := range strings.Lines(string(data)) {
		if word = strings.TrimSpace(word); word != "" {
			// Not \b, which knows only ASCII letters.
			re := regexp.MustCompile(`(?i)(^|[^\p{L}\p{N}_])` + regexp.QuoteMeta(word) + `($|[^\p{L}\p{N}_])`)
			s.words = append(s.words, rule{"private word", re})
		}
	}
	return nil
}

// push scans what the lines of a pre-push hook are about to send to remote.
func (s *scanner) push(remote string, stdin io.Reader) error {
	if err := s.loadWords(); err != nil {
		return err
	}
	seen := map[string]bool{}
	lines := bufio.NewScanner(stdin)
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) != 4 {
			return errors.New("unexpected pre-push input")
		}
		local, ref, old := f[1], f[2], f[3]
		if strings.Trim(local, "0") == "" {
			continue // deletion
		}
		// Before rev-list: a new name is published even without a new commit.
		for _, kind := range s.kinds(ref, true) {
			s.hits = append(s.hits, "ref name: "+kind)
		}
		if err := s.tags(local); err != nil {
			return err
		}
		args := []string{"rev-list", local, "--not", "--remotes=" + remote}
		if strings.Trim(old, "0") != "" {
			args = append(args, old)
		}
		out, err := git(args...)
		if err != nil {
			return err
		}
		for sha := range strings.FieldsSeq(string(out)) {
			if seen[sha] {
				continue
			}
			seen[sha] = true
			if err := s.commit(sha); err != nil {
				return err
			}
		}
	}
	return lines.Err()
}

// tags scans the annotated tags that lead from sha to its commit.
func (s *scanner) tags(sha string) error {
	for {
		kind, err := git("cat-file", "-t", sha)
		if err != nil || string(kind) != "tag\n" {
			return err
		}
		data, err := git("cat-file", "tag", sha)
		if err != nil {
			return err
		}
		s.object("tag "+sha[:10], string(data))
		sha = strings.Fields(string(data))[1]
	}
}

// object checks the identity lines and the message of a raw commit or tag.
func (s *scanner) object(id, data string) {
	header, message, _ := strings.Cut(data, "\n\n")
	for line := range strings.SplitSeq(header, "\n") {
		key, value, _ := strings.Cut(line, " ")
		if key == "author" || key == "committer" || key == "tagger" {
			// The public address belongs here: private words only.
			s.line(id+" "+key, 1, value, false)
		}
	}
	for i, line := range strings.Split(message, "\n") {
		s.line(id+" message", i+1, line, true)
	}
}

var hunk = regexp.MustCompile(`^@@ -\S+ \+(\d+)`)

func (s *scanner) commit(sha string) error {
	data, err := git("cat-file", "commit", sha)
	if err != nil {
		return err
	}
	id := sha[:10]
	s.object(id, string(data))

	diff := []string{"--literal-pathspecs", "diff-tree", "-r", "--root", "--no-commit-id", "--no-renames", "--diff-merges=first-parent", "--diff-filter=d"}
	stat, err := git(append(diff, "--numstat", "-z", sha)...)
	if err != nil {
		return err
	}
	for entry := range strings.SplitSeq(string(stat), "\x00") {
		f := strings.SplitN(entry, "\t", 3)
		if len(f) != 3 {
			continue
		}
		path := f[2]
		where := s.name(id, path)
		if f[0] == "-" {
			blob, err := git("cat-file", "blob", sha+":"+path)
			if err != nil {
				return err
			}
			s.content(where, blob)
			continue
		}
		patch, err := git(append(diff, "-p", "-U0", sha, "--", path)...)
		if err != nil {
			return err
		}
		n := 0 // line number in the new file; 0 outside a hunk
		for line := range strings.SplitSeq(string(patch), "\n") {
			if m := hunk.FindStringSubmatch(line); m != nil {
				n, _ = strconv.Atoi(m[1])
			} else if strings.HasPrefix(line, "diff ") {
				n = 0
			} else if n > 0 && strings.HasPrefix(line, "+") {
				s.line(where, n, line[1:], true)
				n++
			}
		}
	}
	return nil
}

func main() {
	var s scanner
	var err error
	switch args := os.Args[1:]; {
	case len(args) == 0:
		err = s.tracked()
	case len(args) == 2 && args[0] == "-push":
		err = s.push(args[1], os.Stdin)
	default:
		err = errors.New("usage: leakcheck [-push <remote>]")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "leakcheck:", err)
		os.Exit(1)
	}
	if len(s.hits) > 0 {
		fmt.Fprintln(os.Stderr, strings.Join(s.hits, "\n"))
		fmt.Fprintf(os.Stderr, "leakcheck: %d hits\n", len(s.hits))
		os.Exit(1)
	}
}
