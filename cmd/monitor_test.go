package cmd

import (
	"bytes"
	"testing"
)

func TestMonitorIsGone(t *testing.T) {
	const want = "tkt monitor is gone, use tkt board, tkt lanes or tkt timeline"
	dir := t.TempDir() // not a project
	for _, args := range [][]string{
		{"monitor"},
		{"monitor", "side"},
		{"monitor", "minimal", "extra"},
		{"monitor", "--help"},
		{"monitor", "--unknown"},
		{"--dir", dir, "monitor"},
	} {
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetErr(&out)
		rootCmd.SetArgs(args)
		err := rootCmd.Execute()
		if err == nil || err.Error() != want || out.Len() != 0 {
			t.Errorf("%q: error %v, output %q; want error %q and no output", args, err, out.String(), want)
		}
	}
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
	rootCmd.SetArgs(nil)
	rootDir = ""
}
