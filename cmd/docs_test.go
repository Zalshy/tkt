package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// commandPages maps each page name to its command; the root's flags are on "global-flags".
func commandPages() map[string]*cobra.Command {
	pages := map[string]*cobra.Command{"global-flags": rootCmd}
	for _, c := range rootCmd.Commands() {
		if c.Name() != "help" && c.Name() != "completion" && !c.Hidden {
			pages[c.Name()] = c
		}
	}
	return pages
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
	}
	return string(data)
}

func TestDocsMatchManPages(t *testing.T) {
	const docs, pages = "../docs", "../internal/man/pages"
	for name := range commandPages() {
		readFile(t, filepath.Join(docs, name+".md"))
		readFile(t, filepath.Join(pages, name+".md"))
	}
	files, err := filepath.Glob(filepath.Join(docs, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		page := filepath.Join(pages, filepath.Base(file))
		if _, err := os.Stat(page); err == nil && readFile(t, file) != readFile(t, page) {
			t.Errorf("%s and %s differ", file, page)
		}
	}
}

// tableFlag finds the flag in the first cell of a flag table row.
var tableFlag = regexp.MustCompile("(?m)^\\| `--([a-z-]+)")

func TestPagesMatchFlags(t *testing.T) {
	for name, command := range commandPages() {
		page := readFile(t, "../internal/man/pages/"+name+".md")
		cmds := []*cobra.Command{command}
		if command != rootCmd {
			cmds = append(cmds, command.Commands()...)
		}
		flags := map[string]bool{}
		for _, c := range cmds {
			c.LocalFlags().VisitAll(func(f *pflag.Flag) {
				if !f.Hidden && f.Name != "help" && f.Name != "version" {
					flags[f.Name] = true
				}
			})
		}
		for flag := range flags {
			if !regexp.MustCompile("--" + flag + `([^a-z-]|$)`).MatchString(page) {
				t.Errorf("%s.md does not name --%s", name, flag)
			}
		}
		for _, row := range tableFlag.FindAllStringSubmatch(page, -1) {
			if !flags[row[1]] {
				t.Errorf("%s.md has --%s in its table, but the command does not", name, row[1])
			}
		}
	}
}
