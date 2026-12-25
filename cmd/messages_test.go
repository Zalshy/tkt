package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func resetFlags(c *cobra.Command) {
	c.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Changed {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		}
	})
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

// execute runs one command line on a clean set of flags and returns all it says.
func execute(args ...string) string {
	resetFlags(rootCmd)
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(args)
	if err := rootCmd.Execute(); err != nil {
		out.WriteString(err.Error())
	}
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
	rootCmd.SetArgs(nil)
	return out.String()
}

func TestMessages(t *testing.T) {
	dir, empty := t.TempDir(), t.TempDir()
	t.Cleanup(func() {
		resetFlags(rootCmd)
		rootDir, sessionOverride = "", ""
	})
	run := func(args ...string) string { return execute(append([]string{"--dir", dir}, args...)...) }
	run("init")
	run("session", "--role", "architect")
	run("new", "Water the plants", "--description", "Every Monday")

	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"role", "list"}, "implementer"},
		{[]string{"session", "--role", "monitor"}, `the role "monitor" is reserved and cannot be used`},
		{[]string{"session", "--role", "architect", "--name", "A B"}, `session name "A B" is invalid: use lowercase`},
		{[]string{"session", "--role", "nobody"}, `role "nobody" does not exist. See: tkt role list`},
		{[]string{"plan", "1", "--body", "x"}, "ticket #1 is in TODO: a plan is written in PLANNING. Run: tkt advance 1 --to PLANNING"},
		{[]string{"board"}, "tkt board needs a terminal"},
		{[]string{"lanes"}, "tkt lanes needs a terminal"},
		{[]string{"timeline"}, "tkt timeline needs a terminal"},
		{[]string{"--dir", empty, "list"}, "no tkt project in " + empty},
		{[]string{"show", "2"}, "ticket #2 not found"},
		{[]string{"brief", "2"}, "ticket #2 not found"},
		{[]string{"tier", "2", "low"}, "tier: ticket #2 not found"},
		{[]string{"comment", "2", "--body", "x"}, "1 error:\n  ticket #2 not found"},
		{[]string{"log", "2,3", "--tokens", "1"}, "log: 2 errors:\n  ticket #2 not found\n  ticket #3 not found"},
		{[]string{"advance", "2", "--note", "x"}, "ticket #2 not found"},
		{[]string{"archive", "2"}, "archive: ticket #2 not found"},
		{[]string{"log", "1", "--tokens", "1", "--tools", "1"}, "logged 1 token, 1 tool"},
		{[]string{"show", "1"}, "Total: 1 token across 1 entry"},
		{[]string{"search", "plants"}, `1 ticket matched "plants".`},
		{[]string{"list", "--status", "TODO"}, "1 ticket in TODO."},
		{[]string{"batch"}, "1 phase remaining · 1 ticket ·"},
		{[]string{"context", "add", "", "x"}, "context add: title must not be empty"},
		{[]string{"context", "add", "t", ""}, "context add: body must not be empty"},
		{[]string{"context", "add", "t", "x", "--for", "bob"}, `context add: --for must be "all" or "architect"`},
		{[]string{"role", "create", "A", "--like", "architect"}, "role create: name must be 2–64 characters"},
		{[]string{"role", "create", "ab", "--like", "x"}, `role create: --like must be "architect" or "implementer"`},
		{[]string{"role", "create", "architect", "--like", "architect"}, "role create: cannot modify a built-in role"},
		{[]string{"new", "a", "--description", "b", "--tier", "x"}, `new: invalid tier "x"`},
		{[]string{"update", "1", "--attention", "200"}, "update: attention level must be from 0 to 99"},
	} {
		got := run(tc.args...)
		if !strings.Contains(got, tc.want) {
			t.Errorf("%q: got %q, want %q", tc.args, got, tc.want)
		}
		if tc.args[0] == "role" && strings.Contains(got, "monitor") {
			t.Errorf("%q: shows the reserved role: %q", tc.args, got)
		}
	}
}
