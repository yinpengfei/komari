package admin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupIncludesPluginData(t *testing.T) {
	dataDir, backupDir := t.TempDir(), t.TempDir()
	rel := filepath.Join("plugin-data", "dns-bind", "state.json")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dataDir, rel)), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, rel), []byte("plugin state"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := copyWhitelistedFilesFrom(dataDir, backupDir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(backupDir, rel))
	if err != nil || string(got) != "plugin state" {
		t.Fatalf("plugin state missing from backup: %q, %v", got, err)
	}
}
