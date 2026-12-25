package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/zalshy/tkt/internal/output"
	"github.com/zalshy/tkt/internal/project"
)

const version = "0.8.0"

// rootDir is set by the persistent --dir flag and used by all subcommands to
// locate the project root. Empty string means "use cwd / walk upward".
var rootDir string

// sessionOverride is set by the persistent --session flag. When non-empty, resolveSession
// resolves the actor directly from the DB by id-or-name instead of reading the .tkt/session
// file pointer. Empty string means "use the file pointer" (existing LoadActive behavior).
var sessionOverride string

// accepted is set once cobra has taken the command line, so a later error is not a usage error.
var accepted bool

var rootCmd = &cobra.Command{
	Use:     "tkt",
	Short:   "Project-local ticket CLI",
	Long:    "Project-local ticket CLI. Use `tkt man` for built-in reference pages and `tkt man minimal` for a compact human/LLM operating guide.",
	Version: version,
	// Execute prints the error itself, without help text or suggestions.
	SilenceErrors:      true,
	SilenceUsage:       true,
	DisableSuggestions: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Cobra checks these after this hook; check here so they count as usage errors.
		if err := cmd.ValidateRequiredFlags(); err != nil {
			return err
		}
		if err := cmd.ValidateFlagGroups(); err != nil {
			return err
		}
		accepted = true
		return nil
	},
}

// Execute runs the root command and exits on error.
func Execute() {
	if os.Getenv("NO_COLOR") != "" || !isatty.IsTerminal(os.Stdout.Fd()) {
		output.DisableColors()
	}

	cmd, err := rootCmd.ExecuteC()
	if err == nil {
		return
	}
	// An empty message means the command has already printed its reason.
	if reason := err.Error(); reason != "" {
		msg := withManualHint(reason)
		if !accepted && msg == reason {
			msg += fmt.Sprintf("\nRun: %s --help", cmd.CommandPath())
		}
		fmt.Fprintln(os.Stderr, msg)
	}
	os.Exit(1)
}

func init() {
	// Persistent flag available to every subcommand.
	rootCmd.PersistentFlags().StringVar(&rootDir, "dir", "", "override project root directory (default: cwd or nearest .tkt/ parent)")
	rootCmd.PersistentFlags().StringVar(&sessionOverride, "session", "", "resolve actor session by ID or name, bypassing the .tkt/session file for this invocation")

	// Register implemented commands.
	rootCmd.AddCommand(initCmd)

}

// requireRoot returns the project root, preferring --dir if set.
// Returns a user-facing error on failure — never calls os.Exit.
// Callers must return this error from RunE; cobra handles the exit.
func requireRoot() (string, error) {
	if rootDir != "" {
		if info, err := os.Stat(filepath.Join(rootDir, ".tkt")); err != nil || !info.IsDir() {
			return "", fmt.Errorf("no tkt project in %s. Run: tkt init --dir %s", rootDir, rootDir)
		}
		return rootDir, nil
	}
	root, err := project.FindRoot()
	if err != nil {
		return "", fmt.Errorf("not a tkt project. Run: tkt init")
	}
	return root, nil
}
