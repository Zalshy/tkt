package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProject_OldFiles(t *testing.T) {
	for name, content := range map[string]string{
		"archive_keep": `{"name": "garden", "monitor_interval": 5, "archive_keep": 20}`,
		"current":      `{"name": "garden", "monitor_interval": 5}`,
	} {
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, ".tkt"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(projectConfigPath(root), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadProject(root)
		if err != nil || cfg.Name != "garden" || cfg.MonitorInterval != 5 {
			t.Errorf("%s: %+v, %v", name, cfg, err)
		}
	}
}
